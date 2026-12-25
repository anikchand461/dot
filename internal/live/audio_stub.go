//go:build android || (windows && arm64)

package live

import "github.com/pion/webrtc/v4"

// Microphone audio needs C libraries (miniaudio, libopus). They are
// available on macOS, Linux and Windows/amd64 (audio.go); the Android NDK
// build and the Windows/ARM64 cross-compile don't carry them, so on those
// platforms the mic is unavailable: turning it on reports that, and
// incoming audio is ignored.

type mic struct{}

func newMic() *mic { return &mic{} }

func (m *mic) shutdown() {}

func (m *mic) setRelay(bool) {}

func (m *mic) setOn(bool, func(error)) {}

func (m *mic) addSend(*webrtc.PeerConnection) error { return errNoMic }

func (m *mic) removeSend(*webrtc.PeerConnection) {}

func (m *mic) receive(*webrtc.TrackRemote, *webrtc.PeerConnection) {}
