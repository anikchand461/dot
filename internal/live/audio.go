//go:build !android && (!windows || amd64)

package live

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/gen2brain/malgo"
	"github.com/hraban/opus"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

// Microphone audio for live rooms, entirely on the desktop: miniaudio
// captures and plays sound on macOS, Windows and Linux; libopus encodes and
// decodes; the audio rides the room's existing Pion (WebRTC) connection as
// an audio track next to the strokes data channel. No server involved.
//
// The microphone is off by default. An audio track is attached to every
// peer connection when it is created so SDP always negotiates audio;
// SetMic(true) opens capture and begins sending without needing SDP
// renegotiation. Playback and capture use separate audio devices so
// toggling the mic never disrupts playback or forces Bluetooth headsets
// into duplex mode while muted.

const (
	audioRate     = 48000
	audioChannels = 1
	frameSamples  = 960 // 20 ms at 48 kHz
	frameDuration = 20 * time.Millisecond
	maxPcm        = 2880 // biggest Opus frame: 60 ms at 48 kHz
)

type rxTrack struct {
	pc      *webrtc.PeerConnection
	q       chan []int16              // playback jitter queue
	relayQ  chan [frameSamples]int16  // host relay queue
	pending []int16                   // playback thread only: leftover samples from a partial frame
	primed  bool                      // playback thread only: jitter buffer pre-rolled
}

type audioSink struct {
	track *webrtc.TrackLocalStaticSample
	enc   *opus.Encoder
}

// mic is one session's audio: independent playback and capture devices,
// per-peer Opus encoders, and one decoder + jitter queue per incoming track.
type mic struct {
	devMu   sync.Mutex // serializes malgo context and device open/close
	ctx     *malgo.AllocatedContext
	playDev *malgo.Device
	capDev  *malgo.Device

	mu        sync.Mutex // protects sinks, tracks, on, relay, closed
	sinks     map[*webrtc.PeerConnection]*audioSink
	tracks    map[*webrtc.TrackRemote]*rxTrack
	trackSnap atomic.Pointer[[]*rxTrack]
	on        bool
	relay     bool
	closed    bool

	onFlag   atomic.Bool
	relayFlg atomic.Bool

	capBuf   []int16 // capture thread only: accumulates samples to frameSamples
	mixBuf   []int32 // playback thread only: avoids per-callback allocations
	capCh    chan [frameSamples]int16
	sendWake chan struct{}
	done     chan struct{}
	stopOnce sync.Once
}

func newMic() *mic {
	m := &mic{
		sinks:    map[*webrtc.PeerConnection]*audioSink{},
		tracks:   map[*webrtc.TrackRemote]*rxTrack{},
		capCh:    make(chan [frameSamples]int16, 16),
		sendWake: make(chan struct{}, 1),
		done:     make(chan struct{}),
	}
	go m.senderLoop()
	return m
}

func (m *mic) ensureContextLocked() (*malgo.AllocatedContext, error) {
	if m.ctx != nil {
		return m.ctx, nil
	}
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, func(string) {})
	if err != nil {
		return nil, err
	}
	m.ctx = ctx
	return ctx, nil
}

func (m *mic) openDeviceLocked(dt malgo.DeviceType, cb malgo.DataProc) (*malgo.Device, error) {
	ctx, err := m.ensureContextLocked()
	if err != nil {
		return nil, err
	}
	cfg := malgo.DefaultDeviceConfig(dt)
	cfg.SampleRate = audioRate
	cfg.PeriodSizeInFrames = frameSamples
	cfg.Alsa.NoMMap = 1
	if dt == malgo.Playback {
		cfg.Playback.Format = malgo.FormatS16
		cfg.Playback.Channels = audioChannels
	} else {
		cfg.Capture.Format = malgo.FormatS16
		cfg.Capture.Channels = audioChannels
	}
	dev, err := malgo.InitDevice(ctx.Context, cfg, malgo.DeviceCallbacks{Data: cb})
	if err != nil {
		return nil, err
	}
	if err := dev.Start(); err != nil {
		dev.Uninit()
		return nil, err
	}
	return dev, nil
}

func (m *mic) ensurePlayback() {
	m.devMu.Lock()
	defer m.devMu.Unlock()
	m.mu.Lock()
	closed := m.closed
	m.mu.Unlock()
	if closed || m.playDev != nil {
		return
	}
	dev, err := m.openDeviceLocked(malgo.Playback, m.onPlayback)
	if err == nil {
		m.playDev = dev
	}
}

func (m *mic) syncCapture(onErr func(error)) {
	m.devMu.Lock()
	defer m.devMu.Unlock()
	m.mu.Lock()
	want := m.on && !m.closed
	m.mu.Unlock()

	if want {
		if m.capDev != nil {
			return
		}
		m.capBuf = m.capBuf[:0]
		dev, err := m.openDeviceLocked(malgo.Capture, m.onCapture)
		if err != nil {
			m.mu.Lock()
			m.on = false
			m.mu.Unlock()
			m.onFlag.Store(false)
			if onErr != nil {
				onErr(err)
			}
			return
		}
		// Re-check in case the user muted while the device was opening.
		m.mu.Lock()
		stillWant := m.on && !m.closed
		m.mu.Unlock()
		if !stillWant {
			_ = dev.Stop()
			dev.Uninit()
			return
		}
		m.capDev = dev
		return
	}

	if m.capDev != nil {
		_ = m.capDev.Stop()
		m.capDev.Uninit()
		m.capDev = nil
		m.capBuf = m.capBuf[:0]
	}
}

// shutdown stops all audio devices, releases the context, and ends the sender.
func (m *mic) shutdown() {
	m.mu.Lock()
	m.closed = true
	m.on = false
	m.mu.Unlock()
	m.onFlag.Store(false)
	m.stopOnce.Do(func() { close(m.done) })

	m.devMu.Lock()
	defer m.devMu.Unlock()
	if m.capDev != nil {
		_ = m.capDev.Stop()
		m.capDev.Uninit()
		m.capDev = nil
	}
	if m.playDev != nil {
		_ = m.playDev.Stop()
		m.playDev.Uninit()
		m.playDev = nil
	}
	if m.ctx != nil {
		_ = m.ctx.Uninit()
		m.ctx.Free()
		m.ctx = nil
	}
}

// setRelay enables or disables host audio relaying between peers.
func (m *mic) setRelay(relay bool) {
	m.mu.Lock()
	changed := m.relay != relay
	m.relay = relay
	m.mu.Unlock()
	m.relayFlg.Store(relay)
	if changed {
		m.wakeSender()
	}
}

// setOn unmutes (opens capture and sends) or mutes (closes capture) off the UI thread.
func (m *mic) setOn(on bool, onErr func(error)) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.on = on
	m.mu.Unlock()
	m.onFlag.Store(on)
	m.wakeSender()
	go m.syncCapture(onErr)
}

func (m *mic) wakeSender() {
	select {
	case m.sendWake <- struct{}{}:
	default:
	}
}

// addSend adds an audio track to a link's peer connection. Call before the
// offer or answer is created, so the SDP always negotiates audio.
func (m *mic) addSend(pc *webrtc.PeerConnection) error {
	track, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{
			MimeType:  webrtc.MimeTypeOpus,
			ClockRate: audioRate,
			// Opus SDP uses two channels even though the PCM is mono.
			Channels:    2,
			SDPFmtpLine: "minptime=10;useinbandfec=1",
		},
		"audio", "dot! microphone")
	if err != nil {
		return err
	}
	enc, err := opus.NewEncoder(audioRate, audioChannels, opus.AppVoIP)
	if err != nil {
		return err
	}
	if _, err := pc.AddTrack(track); err != nil {
		return err
	}
	m.mu.Lock()
	m.sinks[pc] = &audioSink{track: track, enc: enc}
	m.mu.Unlock()
	return nil
}

// removeSend drops a peer connection's audio sink when the link closes.
func (m *mic) removeSend(pc *webrtc.PeerConnection) {
	m.mu.Lock()
	delete(m.sinks, pc)
	m.mu.Unlock()
}

func (m *mic) updateTrackSnapLocked() {
	snap := make([]*rxTrack, 0, len(m.tracks))
	for _, rt := range m.tracks {
		snap = append(snap, rt)
	}
	m.trackSnap.Store(&snap)
}

// receive plays one incoming audio track: Opus decode into the speakers
// (and into the host relay queue when hosting).
func (m *mic) receive(track *webrtc.TrackRemote, pc *webrtc.PeerConnection) {
	dec, err := opus.NewDecoder(audioRate, audioChannels)
	if err != nil {
		return
	}
	rt := &rxTrack{
		pc:     pc,
		q:      make(chan []int16, 24),
		relayQ: make(chan [frameSamples]int16, 8),
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.tracks[track] = rt
	m.updateTrackSnapLocked()
	m.mu.Unlock()

	go m.ensurePlayback()

	go func() {
		defer func() {
			m.mu.Lock()
			delete(m.tracks, track)
			m.updateTrackSnapLocked()
			m.mu.Unlock()
		}()
		pcm := make([]int16, maxPcm)
		var lastSeq uint16
		var haveSeq bool
		var relayBuf []int16

		pushFrame := func(samples []int16) {
			frame := make([]int16, len(samples))
			copy(frame, samples)
			select {
			case rt.q <- frame:
			default: // speakers lagging: drop oldest frame rather than piling up
				select {
				case <-rt.q:
				default:
				}
				select {
				case rt.q <- frame:
				default:
				}
			}
			if m.relayFlg.Load() {
				relayBuf = append(relayBuf, samples...)
				for len(relayBuf) >= frameSamples {
					var rf [frameSamples]int16
					copy(rf[:], relayBuf[:frameSamples])
					copy(relayBuf, relayBuf[frameSamples:])
					relayBuf = relayBuf[:len(relayBuf)-frameSamples]
					select {
					case rt.relayQ <- rf:
					default:
						select {
						case <-rt.relayQ:
						default:
						}
						select {
						case rt.relayQ <- rf:
						default:
						}
					}
					m.wakeSender()
				}
			} else if len(relayBuf) > 0 {
				relayBuf = relayBuf[:0]
			}
		}

		for {
			pkt, _, err := track.ReadRTP()
			if err != nil {
				return
			}
			if haveSeq {
				gap := pkt.SequenceNumber - lastSeq
				if gap > 1 && gap <= 6 {
					// Opus Packet Loss Concealment for short gaps.
					for i := uint16(1); i < gap; i++ {
						if n, err := dec.Decode(nil, pcm); err == nil && n > 0 {
							pushFrame(pcm[:n])
						}
					}
				}
			}
			lastSeq = pkt.SequenceNumber
			haveSeq = true

			n, err := dec.Decode(pkt.Payload, pcm)
			if err != nil || n == 0 {
				continue
			}
			pushFrame(pcm[:n])
		}
	}()
}

// onCapture is miniaudio's capture callback on the OS audio thread:
// accumulate PCM to frameSamples and hand off to senderLoop without locking.
func (m *mic) onCapture(_, in []byte, _ uint32) {
	if !m.onFlag.Load() || len(in) == 0 {
		m.capBuf = m.capBuf[:0]
		return
	}
	m.capBuf = appendBytesToPcm(m.capBuf, in)
	for len(m.capBuf) >= frameSamples {
		var frame [frameSamples]int16
		copy(frame[:], m.capBuf[:frameSamples])
		copy(m.capBuf, m.capBuf[frameSamples:])
		m.capBuf = m.capBuf[:len(m.capBuf)-frameSamples]
		select {
		case m.capCh <- frame:
		default:
			select {
			case <-m.capCh:
			default:
			}
			select {
			case m.capCh <- frame:
			default:
			}
		}
	}
}

type sinkEntry struct {
	pc   *webrtc.PeerConnection
	sink *audioSink
}

func (m *mic) snapshotSinks() []sinkEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.sinks) == 0 {
		return nil
	}
	out := make([]sinkEntry, 0, len(m.sinks))
	for pc, s := range m.sinks {
		out = append(out, sinkEntry{pc: pc, sink: s})
	}
	return out
}

func (m *mic) hasRelayData() bool {
	snap := m.trackSnap.Load()
	if snap == nil {
		return false
	}
	for _, rt := range *snap {
		if len(rt.relayQ) > 0 {
			return true
		}
	}
	return false
}

// senderLoop runs in its own goroutine, encoding captured audio (and mixing
// remote tracks when hosting) and writing Opus samples to WebRTC.
func (m *mic) senderLoop() {
	buf := make([]byte, 4000)
	for {
		if m.relayFlg.Load() {
			if !m.onFlag.Load() && !m.hasRelayData() {
				select {
				case <-m.done:
					return
				case frame := <-m.capCh:
					m.relayTick(buf, &frame)
				case <-m.sendWake:
				}
				continue
			}
			m.runRelayTicker(buf)
			continue
		}

		// Guest / non-relay mode: encode and send local mic frames directly.
		select {
		case <-m.done:
			return
		case frame := <-m.capCh:
			if !m.onFlag.Load() {
				continue
			}
			for _, se := range m.snapshotSinks() {
				n, err := se.sink.enc.Encode(frame[:], buf)
				if err != nil || n == 0 {
					continue
				}
				data := append([]byte(nil), buf[:n]...)
				_ = se.sink.track.WriteSample(media.Sample{Data: data, Duration: frameDuration})
			}
		case <-m.sendWake:
		}
	}
}

func (m *mic) runRelayTicker(buf []byte) {
	ticker := time.NewTicker(frameDuration)
	defer ticker.Stop()
	idle := 0
	for {
		select {
		case <-m.done:
			return
		case <-ticker.C:
			if !m.relayFlg.Load() {
				return
			}
			if m.relayTick(buf, nil) {
				idle = 0
			} else {
				idle++
				if idle >= 25 && !m.onFlag.Load() {
					return
				}
			}
		}
	}
}

func (m *mic) relayTick(buf []byte, preRead *[frameSamples]int16) bool {
	var localFrame [frameSamples]int16
	hasLocal := false
	if preRead != nil {
		localFrame = *preRead
		hasLocal = true
	} else if m.onFlag.Load() {
		select {
		case localFrame = <-m.capCh:
			hasLocal = true
		default:
		}
	}

	var total [frameSamples]int32
	active := 0
	if hasLocal {
		for i, v := range localFrame {
			total[i] += int32(v)
		}
		active++
	}

	type peerContrib struct {
		pc    *webrtc.PeerConnection
		frame [frameSamples]int16
	}
	var contribs []peerContrib
	if snap := m.trackSnap.Load(); snap != nil {
		for _, rt := range *snap {
			select {
			case rf := <-rt.relayQ:
				for i, v := range rf {
					total[i] += int32(v)
				}
				active++
				if rt.pc != nil {
					contribs = append(contribs, peerContrib{pc: rt.pc, frame: rf})
				}
			default:
			}
		}
	}

	if active == 0 {
		return false
	}

	var mix [frameSamples]int16
	for _, se := range m.snapshotSinks() {
		var peerFrame *[frameSamples]int16
		for i := range contribs {
			if contribs[i].pc == se.pc {
				peerFrame = &contribs[i].frame
				break
			}
		}
		// Don't echo a guest's own voice back when nobody else is speaking.
		if peerFrame != nil && active == 1 {
			continue
		}
		for i := 0; i < frameSamples; i++ {
			v := total[i]
			if peerFrame != nil {
				v -= int32(peerFrame[i])
			}
			if v > 32767 {
				v = 32767
			} else if v < -32768 {
				v = -32768
			}
			mix[i] = int16(v)
		}
		n, err := se.sink.enc.Encode(mix[:], buf)
		if err != nil || n == 0 {
			continue
		}
		data := append([]byte(nil), buf[:n]...)
		_ = se.sink.track.WriteSample(media.Sample{Data: data, Duration: frameDuration})
	}
	return true
}

// onPlayback is miniaudio's playback callback on the OS audio thread:
// mixes all active incoming audio tracks into out, or outputs silence when idle.
func (m *mic) onPlayback(out, _ []byte, frames uint32) {
	if len(out) == 0 {
		return
	}
	need := int(frames)
	if max := len(out) / 2; need > max {
		need = max
	}
	if need == 0 {
		return
	}

	snap := m.trackSnap.Load()
	if snap == nil || len(*snap) == 0 {
		clear(out[:need*2])
		return
	}

	if cap(m.mixBuf) < need {
		m.mixBuf = make([]int32, need)
	} else {
		m.mixBuf = m.mixBuf[:need]
		clear(m.mixBuf)
	}

	for _, rt := range *snap {
		if !rt.primed && len(rt.pending) == 0 {
			if len(rt.q) < 2 {
				continue
			}
			rt.primed = true
		}
		for pos := 0; pos < need; {
			if len(rt.pending) == 0 {
				select {
				case b := <-rt.q:
					rt.pending = b
				default:
					rt.primed = false
					pos = need
					continue
				}
			}
			n := need - pos
			if n > len(rt.pending) {
				n = len(rt.pending)
			}
			for i := 0; i < n; i++ {
				m.mixBuf[pos+i] += int32(rt.pending[i])
			}
			pos += n
			rt.pending = rt.pending[n:]
		}
	}

	for i, v := range m.mixBuf {
		if v > 32767 {
			v = 32767
		} else if v < -32768 {
			v = -32768
		}
		s := int16(v)
		out[2*i], out[2*i+1] = byte(s), byte(s>>8)
	}
}

func appendBytesToPcm(dst []int16, b []byte) []int16 {
	n := len(b) / 2
	for i := 0; i < n; i++ {
		dst = append(dst, int16(b[2*i])|int16(b[2*i+1])<<8)
	}
	return dst
}
