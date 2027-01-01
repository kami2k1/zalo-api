package client

import (
	"net"
	"testing"
)

// The sender has already dequeued a frame and sent the first fragment.
// Stop or replace the source before its second fragment reaches UDP.
func TestVideoSourceChangeRetiresInFlightFragments(t *testing.T) {
	for _, mode := range []string{"off-on", "replacement"} {
		t.Run(mode, func(t *testing.T) {
			receiver, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer receiver.Close()
			sender, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer sender.Close()
			peer := receiver.LocalAddr().(*net.UDPAddr)
			input := make(chan []byte, 1)
			s := &MediaCallSession{cfg: MediaCallConfig{IsVideo: true}}
			input <- []byte("old")
			frame, old, on := s.takeVideoFrame(input)
			if !on || string(frame) != "old" || !s.writeVideoDatagram(old, sender, peer, frame[:1]) {
				t.Fatal("sender did not take the first frame")
			}
			if mode == "off-on" {
				s.SetVideoEnabled(false)
				if _, _, enabled := s.takeVideoFrame(input); enabled {
					t.Fatal("disabled sender accepted video")
				}
				s.SetVideoEnabled(true)
			} else {
				s.InvalidateVideoSource()
			}
			if s.writeVideoDatagram(old, sender, peer, frame[1:]) {
				t.Fatal("old fragment crossed a video source boundary")
			}
			input <- []byte("new")
			next, epoch, on := s.takeVideoFrame(input)
			if !on || epoch == old || string(next) != "new" || !s.writeVideoDatagram(epoch, sender, peer, next) {
				t.Fatal("new video frame was blocked")
			}
			if got := s.videoTxPkts.Load(); got != 2 {
				t.Fatalf("sent %d video datagrams, expected 2", got)
			}
		})
	}
}
