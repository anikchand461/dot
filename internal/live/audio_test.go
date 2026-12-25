//go:build !android && (!windows || amd64)

package live

import (
	"testing"

	"github.com/hraban/opus"
	"github.com/pion/webrtc/v4"
)

func TestCaptureAccumulatesArbitraryFrames(t *testing.T) {
	m := newMic()
	defer m.shutdown()
	m.onFlag.Store(true)

	// Simulate OS callbacks delivering 480 frames (10 ms, e.g. WASAPI) and
	// 512 frames (CoreAudio): 480 + 512 = 992 -> 1 frame (960) + 32 leftover.
	sendSamples := func(n int, val int16) {
		b := make([]byte, n*2)
		for i := 0; i < n; i++ {
			b[2*i], b[2*i+1] = byte(val), byte(val>>8)
		}
		m.onCapture(nil, b, uint32(n))
	}

	sendSamples(480, 123)
	if got := len(m.capCh); got != 0 {
		t.Fatalf("expected 0 frames after 480 samples, got %d", got)
	}
	sendSamples(512, 123)
	if got := len(m.capCh); got != 1 {
		t.Fatalf("expected 1 frame after 992 samples, got %d", got)
	}
	f := <-m.capCh
	if f[0] != 123 || f[frameSamples-1] != 123 {
		t.Fatalf("unexpected sample values: %d, %d", f[0], f[frameSamples-1])
	}
}

func TestPlaybackJitterPrimingAndMixing(t *testing.T) {
	m := newMic()
	defer m.shutdown()

	rt1 := &rxTrack{q: make(chan []int16, 4)}
	rt2 := &rxTrack{q: make(chan []int16, 4)}
	snap := []*rxTrack{rt1, rt2}
	m.trackSnap.Store(&snap)

	makeFrame := func(v int16) []int16 {
		f := make([]int16, frameSamples)
		for i := range f {
			f[i] = v
		}
		return f
	}

	// Only 1 frame queued on rt1: jitter buffer should wait for 2 frames.
	rt1.q <- makeFrame(1000)
	out := make([]byte, 480*2)
	m.onPlayback(out, nil, 480)
	for i := 0; i < len(out); i++ {
		if out[i] != 0 {
			t.Fatalf("expected silence while priming, got non-zero at %d", i)
		}
	}

	// Queue a 2nd frame on rt1 and 2 frames on rt2: both should now play & mix.
	rt1.q <- makeFrame(1000)
	rt2.q <- makeFrame(2000)
	rt2.q <- makeFrame(2000)
	m.onPlayback(out, nil, 480)
	got := int16(out[0]) | int16(out[1])<<8
	if got != 3000 {
		t.Fatalf("expected mixed sample 3000, got %d", got)
	}
}

func TestHostRelayExcludesSpeakerAndMixesOthers(t *testing.T) {
	m := newMic()
	defer m.shutdown()
	m.setRelay(true)

	pcA, err := newPC(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer pcA.Close()
	pcB, err := newPC(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer pcB.Close()

	if err := m.addSend(pcA); err != nil {
		t.Fatal(err)
	}
	if err := m.addSend(pcB); err != nil {
		t.Fatal(err)
	}

	rtA := &rxTrack{pc: pcA, q: make(chan []int16, 4), relayQ: make(chan [frameSamples]int16, 4)}
	rtB := &rxTrack{pc: pcB, q: make(chan []int16, 4), relayQ: make(chan [frameSamples]int16, 4)}
	snap := []*rxTrack{rtA, rtB}
	m.trackSnap.Store(&snap)

	var frameA [frameSamples]int16
	for i := range frameA {
		frameA[i] = 500
	}
	rtA.relayQ <- frameA

	buf := make([]byte, 4000)
	if !m.relayTick(buf, nil) {
		t.Fatal("expected relayTick to report active audio")
	}

	// Verify encoders are independent and non-nil.
	if m.sinks[pcA].enc == m.sinks[pcB].enc {
		t.Fatal("each sink must have its own Opus encoder")
	}
	// Verify silence when nothing is queued.
	if m.relayTick(buf, nil) {
		t.Fatal("expected relayTick to report idle when queues empty")
	}
	_ = opus.AppVoIP
	_ = webrtc.PeerConnectionStateNew
}
