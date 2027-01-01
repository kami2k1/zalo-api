package client

import (
	"net"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestCameraOffSerializesDatagramWrites(t *testing.T) {
	receiver, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer receiver.Close()
	sender, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer sender.Close()
	s := &MediaCallSession{}
	s.SetVideoEnabled(true)
	_, first, _ := s.takeVideoFrame(nil)
	if !s.writeVideoDatagram(first, sender, receiver.LocalAddr().(*net.UDPAddr), []byte("synthetic-frame")) {
		t.Fatal("enabled video was blocked")
	}
	var wg sync.WaitGroup
	stopped := make(chan struct{})
	for i := 0; i < 4; i++ {
		wg.Go(func() {
			for {
				select {
				case <-stopped:
					return
				default:
				}
				s.writeVideoDatagram(first, sender, receiver.LocalAddr().(*net.UDPAddr), []byte("synthetic-frame"))
				runtime.Gosched()
			}
		})
	}
	s.SetVideoEnabled(false)
	afterOff := s.videoTxPkts.Load()
	for i := 0; i < 1000; i++ {
		if s.writeVideoDatagram(first, sender, receiver.LocalAddr().(*net.UDPAddr), []byte("stale-frame")) {
			t.Error("sent a datagram after camera-off returned")
			break
		}
		runtime.Gosched()
	}
	close(stopped)
	wg.Wait()
	if got := s.videoTxPkts.Load(); got != afterOff {
		t.Fatalf("TX count advanced after camera OFF: %d -> %d", afterOff, got)
	}
	s.SetVideoEnabled(true)
	_, next, _ := s.takeVideoFrame(nil)
	if !s.writeVideoDatagram(next, sender, receiver.LocalAddr().(*net.UDPAddr), []byte("resumed-frame")) {
		t.Fatal("video did not resume")
	}
	beforeFailure := s.videoTxPkts.Load()
	if err := sender.Close(); err != nil {
		t.Fatal(err)
	}
	if s.writeVideoDatagram(next, sender, receiver.LocalAddr().(*net.UDPAddr), []byte("failed-write")) || s.videoTxPkts.Load() != beforeFailure {
		t.Fatal("failed UDP write was reported as transmitted video")
	}
}

func TestCameraOffStopsMediaLoopVideoAndKeepsAudio(t *testing.T) {
	relay, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer relay.Close()
	sender, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer sender.Close()
	input := make(chan []byte, 8)
	s := &MediaCallSession{
		cfg:       MediaCallConfig{IsVideo: true, H264Input: input},
		fromUID32: 1, partnerUID32: 2, rtpIP: relay.LocalAddr().String(), rtcpIP: relay.LocalAddr().String(),
		rtpConn: sender, serverTokens: make(map[string]uint32), audioCh: make(chan []byte, 8), videoCh: make(chan []byte, 8),
		doneCh: make(chan struct{}), pliNotify: make(chan struct{}, 1),
	}
	done := make(chan struct{})
	go func() { defer close(done); s.runMediaLoop() }()
	defer func() { s.markDone("test"); <-done }()
	wait := func(desc string, condition func() bool) {
		t.Helper()
		until := time.Now().Add(time.Second)
		for time.Now().Before(until) {
			if condition() {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal(desc)
	}
	frame := buildAnnexBAU(h264SPS, h264PPS, h264IDR)
	input <- frame
	wait("camera frame never reached UDP sender", func() bool { return s.videoTxPkts.Load() > 0 })
	s.SetVideoEnabled(false)
	video, audio := s.videoTxPkts.Load(), s.audioTxPkts.Load()
	for i := 0; i < cap(input); i++ {
		select {
		case input <- frame:
		default:
		}
	}
	time.Sleep(100 * time.Millisecond)
	if s.videoTxPkts.Load() != video {
		t.Fatal("disabled camera emitted more video packets")
	}
	if s.audioTxPkts.Load() <= audio {
		t.Fatal("camera OFF also stopped audio")
	}
	s.SetVideoEnabled(true)
	wait("camera did not resume in media loop", func() bool { return s.videoTxPkts.Load() > video })
}
