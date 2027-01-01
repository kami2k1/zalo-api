package client

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCapturedStreamsRoundTrip(t *testing.T) {
	captured := []byte{0x48, 1, 2, 3, 4}
	pkt := buildAudioRTPPacket(audioPT, 0, 10, 100, 1, captured)
	var got []byte
	deliverMedia(pkt, nil, nil, func(b []byte) { got = b })
	clear(pkt)
	if !bytes.Equal(got, captured) {
		t.Fatal("audio buffer reused")
	}
	frame := buildAnnexBAU([]byte{0x65, 2, 3, 4}, bytes.Repeat([]byte{42}, 3300))
	var recv accessUnitReceiver
	fragments := packetizeZaloAU(frame, 500)
	for _, drop := range []bool{true, false} {
		got = nil
		for j, f := range fragments {
			if drop && j == 1 {
				continue
			}
			p := buildRTPPacket(f.pt, j == len(fragments)-1, uint16(65534+j), 123, 456, f.payload)
			deliverMedia(p, nil, &recv, func(b []byte) { got = b })
			clear(p)
		}
		if drop && got != nil || !drop && !bytes.Equal(got, frame) {
			t.Fatalf("video drop=%v len=%d", drop, len(got))
		}
	}
	stream := bytes.Repeat(append([]byte{0, 0, 0, 1, 9, 0x10}, frame...), 4)
	count := 0
	err := ReadVideoStream(bytes.NewReader(stream), func(b []byte) bool {
		count++
		if !bytes.Equal(b, frame) {
			t.Fatalf("unexpected frame %d", len(b))
		}
		return true
	})
	if err != nil || count != 4 {
		t.Fatalf("stream %d %v", count, err)
	}
}

func TestMediaInvalidPadding(t *testing.T) {
	pkt := buildRTPPacket(112, false, 1, 1, 1, []byte{0, 0, 9})
	pkt[0] |= 0x20
	for _, p := range [][]byte{nil, pkt, pkt[:5], pkt[:12]} {
		deliverMedia(p, nil, nil, func(b []byte) { t.Fatal("invalid RTP delivered") })
	}
}

func TestBuildPLIAndInviteDisablesHEVC(t *testing.T) {
	pli := buildPLI(0x11223344, 0xAABBCCDD)
	wantPLI := []byte{
		0x81, 206, 0x00, 0x02,
		0x11, 0x22, 0x33, 0x44,
		0xAA, 0xBB, 0xCC, 0xDD,
	}
	if !bytes.Equal(pli, wantPLI) {
		t.Fatalf("buildPLI = %x, want %x", pli, wantPLI)
	}
	rr := buildReceiverReport(0x11223344, nil)
	wantRR := []byte{0x80, 201, 0x00, 0x01, 0x11, 0x22, 0x33, 0x44}
	if !bytes.Equal(rr, wantRR) {
		t.Fatalf("buildReceiverReport = %x, want %x", rr, wantRR)
	}
	if !rtcpRequestsKeyframe(append(append([]byte(nil), rr...), pli...)) {
		t.Fatal("expected compound RR+PLI to be recognized as keyframe request")
	}

	_, _, _, _, extendStr := buildPureGoInviteFields(map[string]any{
		"servers": []any{map[string]any{"rtp": "127.0.0.1:4200", "rtcp": "127.0.0.1:4200"}},
		"session": "sess-test",
	}, true, nil)
	var ext map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(extendStr)), &ext); err != nil {
		t.Fatalf("unmarshal extendData: %v", err)
	}
	if v, ok := ext["supportHevcDecode"].(float64); !ok || v != 0 {
		t.Fatalf("supportHevcDecode = %#v, want 0", ext["supportHevcDecode"])
	}
}

func TestAccessUnitReceiverZaloNRI_Dedup_RFC6184_GroupPlaintextSRTP(t *testing.T) {
	// 1. Zalo 0x1C fragmentation with non-zero NRI (0x7C) + mid-frame duplicate packet.
	idr := buildAnnexBAU(h264SPS, h264PPS, h264IDR)
	frags := packetizeZaloAU(idr, 120)
	if len(frags) < 3 {
		t.Fatalf("expected >=3 fragments, got %d", len(frags))
	}
	var recv accessUnitReceiver
	var delivered [][]byte
	for i, f := range frags {
		payload := append([]byte(nil), f.payload...)
		payload[0] = 0x7C // non-zero NRI (3) + FU type 28
		pkt := buildRTPPacket(f.pt, i == len(frags)-1, uint16(100+i), 9000, 0x42, payload)
		deliverMedia(pkt, nil, &recv, func(u []byte) { delivered = append(delivered, u) })
		if i == 1 {
			// Replay duplicate fragment #1 mid-IDR: must NOT abort reassembly.
			dup := buildRTPPacket(f.pt, false, uint16(100+i), 9000, 0x42, payload)
			deliverMedia(dup, nil, &recv, func(u []byte) { delivered = append(delivered, u) })
		}
	}
	if len(delivered) != 1 || !bytes.Equal(delivered[0], idr) {
		t.Fatalf("Zalo NRI + mid-frame dedup delivered=%d len=%v", len(delivered), func() int {
			if len(delivered) == 0 {
				return 0
			}
			return len(delivered[0])
		}())
	}
	// Replay duplicate final fragment after delivery: must be ignored.
	last := append([]byte(nil), frags[len(frags)-1].payload...)
	last[0] = 0x7C
	deliverMedia(buildRTPPacket(videoPTFrag, true, uint16(100+len(frags)-1), 9000, 0x42, last), nil, &recv, func(u []byte) {
		t.Fatalf("duplicate completed fragment unexpectedly delivered %d bytes", len(u))
	})

	// 2. RFC 6184 Single NAL (SPS).
	var singleGot []byte
	deliverMedia(buildRTPPacket(96, true, 200, 18000, 0x42, h264SPS), nil, &recv, func(u []byte) {
		singleGot = u
	})
	if !bytes.Equal(singleGot, buildAnnexBAU(h264SPS)) {
		t.Fatalf("RFC 6184 single NAL mismatch: got %x", singleGot)
	}
	// Duplicate single NAL ignored.
	deliverMedia(buildRTPPacket(96, true, 200, 18000, 0x42, h264SPS), nil, &recv, func(u []byte) {
		t.Fatal("duplicate RFC 6184 single NAL was delivered twice")
	})

	// 3. RFC 6184 STAP-A (SPS + PPS).
	stap := []byte{0x78}
	var lenBuf [2]byte
	binary.BigEndian.PutUint16(lenBuf[:], uint16(len(h264SPS)))
	stap = append(stap, lenBuf[:]...)
	stap = append(stap, h264SPS...)
	binary.BigEndian.PutUint16(lenBuf[:], uint16(len(h264PPS)))
	stap = append(stap, lenBuf[:]...)
	stap = append(stap, h264PPS...)
	var stapGot []byte
	deliverMedia(buildRTPPacket(96, true, 201, 21000, 0x42, stap), nil, &recv, func(u []byte) {
		stapGot = u
	})
	if !bytes.Equal(stapGot, buildAnnexBAU(h264SPS, h264PPS)) {
		t.Fatalf("RFC 6184 STAP-A mismatch: got %x", stapGot)
	}

	// 4. RFC 6184 FU-A (IDR fragmented into 2 packets, nalHeader = 0x65).
	fua1 := append([]byte{0x7C, 0x85}, h264IDR[1:40]...) // S=1, E=0, type=5
	fua2 := append([]byte{0x7C, 0x45}, h264IDR[40:]...)  // S=0, E=1, type=5
	var fuaGot []byte
	deliverMedia(buildRTPPacket(96, false, 202, 24000, 0x42, fua1), nil, &recv, func(u []byte) { fuaGot = u })
	if fuaGot != nil {
		t.Fatal("FU-A delivered prematurely on start packet")
	}
	// Duplicate start packet mid-FU-A ignored.
	deliverMedia(buildRTPPacket(96, false, 202, 24000, 0x42, fua1), nil, &recv, func(u []byte) { fuaGot = u })
	deliverMedia(buildRTPPacket(96, true, 203, 24000, 0x42, fua2), nil, &recv, func(u []byte) { fuaGot = u })
	if !bytes.Equal(fuaGot, buildAnnexBAU(h264IDR)) {
		t.Fatalf("RFC 6184 FU-A mismatch: got len=%d want len=%d", len(fuaGot), len(buildAnnexBAU(h264IDR)))
	}

	// 5. Group SRTP plaintext guard: plaintext Annex-B single & fragmented AUs are NOT SRTP-corrupted,
	// while SRTP-encrypted packets still decrypt properly.
	srtp := newSrtpContext("0123456789abcdef0123456789abcd", true)
	if srtp == nil {
		t.Fatal("newSrtpContext returned nil")
	}
	var plainSingleGot []byte
	plainPkt := buildRTPPacket(videoPT, true, 300, 30000, 0x77, buildAnnexBAU(h264SPS))
	deliverMedia(plainPkt, srtp, &recv, func(u []byte) { plainSingleGot = u })
	if !bytes.Equal(plainSingleGot, buildAnnexBAU(h264SPS)) {
		t.Fatalf("group SRTP corrupted plaintext single Annex-B AU: got %x", plainSingleGot)
	}

	// Plaintext multi-fragment Zalo 0x1C AU in group call with SRTP active:
	var plainFragGot []byte
	for i, f := range frags {
		pkt := buildRTPPacket(f.pt, i == len(frags)-1, uint16(310+i), 33000, 0x77, f.payload)
		deliverMedia(pkt, srtp, &recv, func(u []byte) { plainFragGot = u })
	}
	if !bytes.Equal(plainFragGot, idr) {
		t.Fatalf("group SRTP corrupted plaintext fragmented Annex-B AU: len=%d want=%d", len(plainFragGot), len(idr))
	}

	// Actual SRTP-encrypted Annex-B AU still decrypts cleanly:
	encPkt := buildRTPPacket(videoPT, true, 350, 36000, 0x77, buildAnnexBAU(h264PPS))
	srtp.cryptRTPPacket(encPkt)
	var decGot []byte
	deliverMedia(encPkt, srtp, &recv, func(u []byte) { decGot = u })
	if !bytes.Equal(decGot, buildAnnexBAU(h264PPS)) {
		t.Fatalf("group SRTP failed to decrypt encrypted Annex-B AU: got %x", decGot)
	}
}

func TestCallMediaIPv4Z4VsZ6nozDeliveryPLIAndRTCPConn(t *testing.T) {
	// Reproduce Go stdlib z4 (ReadFromUDP on udp4) vs z6noz (ResolveUDPAddr("udp", ...)) mismatch!
	rtpConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer rtpConn.Close()
	rtcpConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer rtcpConn.Close()
	relayConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer relayConn.Close()
	spoofConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer spoofConn.Close()

	relayStr := relayConn.LocalAddr().String()
	resolvedRelay, err := net.ResolveUDPAddr("udp", relayStr)
	if err != nil {
		t.Fatal(err)
	}
	// Confirm stdlib IPv4-mapped z6noz vs 4-byte z4 distinction directly:
	udp4Peer := &net.UDPAddr{IP: net.IP{127, 0, 0, 1}, Port: resolvedRelay.Port}
	if udp4Peer.AddrPort() == resolvedRelay.AddrPort() {
		t.Logf("note: platform returned identical AddrPort (%v == %v)", udp4Peer.AddrPort(), resolvedRelay.AddrPort())
	}
	if !sameUDPPeer(udp4Peer, resolvedRelay) {
		t.Fatalf("sameUDPPeer failed for z4 (%v) vs resolved (%v)", udp4Peer.AddrPort(), resolvedRelay.AddrPort())
	}

	opusCh := make(chan []byte, 4)
	h264Ch := make(chan []byte, 4)
	sess := &MediaCallSession{
		cfg: MediaCallConfig{
			IsVideo: false, // Start as voice, then upgrade via SetVideoEnabled(true)!
			OnOpus:  func(b []byte) { opusCh <- b },
			OnH264:  func(b []byte) { h264Ch <- b },
		},
		fromUID32:    1001,
		partnerUID32: 2002,
		rtpIP:        relayStr,
		rtcpIP:       relayStr,
		rtpConn:      rtpConn,
		rtcpConn:     rtcpConn,
		serverTokens: make(map[string]uint32),
		audioCh:      make(chan []byte, 8),
		videoCh:      make(chan []byte, 8),
		doneCh:       make(chan struct{}),
		pliNotify:    make(chan struct{}, 1),
	}
	sess.relayToken.Store(0x01020304)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sess.runMediaLoop()
	}()
	defer func() {
		sess.markDone("test_done")
		wg.Wait()
	}()

	// Allow read loops to start.
	time.Sleep(40 * time.Millisecond)

	// 1. Spoofed peer packets must be dropped AND must NOT increment Rx packet counters!
	spoofOpus := wrapZaloRelayPacket(0x04, 0, buildAudioRTPPacket(audioPT, 1, 320, 9999, 1, []byte{0x48, 0xAA, 0xBB}))
	spoofOpus = append([]byte{0x04}, buildAudioRTPPacket(audioPT, 1, 320, 9999, 1, []byte{0x48, 0xAA, 0xBB})...)
	_, _ = spoofConn.WriteToUDP(spoofOpus, rtpConn.LocalAddr().(*net.UDPAddr))
	spoofVid := append([]byte{0x0E}, buildRTPPacket(videoPT, true, 1, 3750, 9999, buildAnnexBAU(h264SPS))...)
	_, _ = spoofConn.WriteToUDP(spoofVid, rtpConn.LocalAddr().(*net.UDPAddr))
	time.Sleep(40 * time.Millisecond)
	if st := sess.Stats(); st.AudioRxPackets != 0 || st.VideoRxPackets != 0 {
		t.Fatalf("unauthorized spoof peer incremented counters: %+v", st)
	}
	select {
	case p := <-opusCh:
		t.Fatalf("spoof Opus delivered: %x", p)
	case p := <-h264Ch:
		t.Fatalf("spoof H264 delivered: %x", p)
	default:
	}

	// 2. Authorized IPv4 relay sends Opus + H.264 (and drops HEVC PT 121) -> both deliver cleanly!
	wantOpus := []byte{0x48, 0x11, 0x22, 0x33, 0x44}
	opusWire := append([]byte{0x04}, buildAudioRTPPacket(audioPT, 10, 3200, 2002, 1, wantOpus)...)
	if _, err := relayConn.WriteToUDP(opusWire, rtpConn.LocalAddr().(*net.UDPAddr)); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-opusCh:
		if !bytes.Equal(got, wantOpus) {
			t.Fatalf("OnOpus got %x, want %x", got, wantOpus)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for authorized IPv4 Opus packet (z4 vs z6noz regression!)")
	}

	// HEVC PT 121 must NOT be fed into OnH264.
	hevcWire := append([]byte{0x0E}, buildRTPPacket(121, true, 19, 7500, 2002, []byte{0, 0, 0, 1, 0x40, 0x01})...)
	_, _ = relayConn.WriteToUDP(hevcWire, rtpConn.LocalAddr().(*net.UDPAddr))

	wantAU := buildAnnexBAU(h264SPS, h264PPS, h264IDR)
	vidWire := append([]byte{0x0E}, buildRTPPacket(videoPTFrag, true, 20, 9000, 2002, wantAU)...)
	if _, err := relayConn.WriteToUDP(vidWire, rtpConn.LocalAddr().(*net.UDPAddr)); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-h264Ch:
		if !bytes.Equal(got, wantAU) {
			t.Fatalf("OnH264 got len=%d, want len=%d", len(got), len(wantAU))
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for authorized IPv4 H264 packet (z4 vs z6noz regression!)")
	}
	if st := sess.Stats(); st.AudioRxPackets != 1 || st.VideoRxPackets != 1 {
		t.Fatalf("expected 1 audio + 1 video rx packet (HEVC excluded), got %+v", st)
	}

	// 3. Send RTCP PLI to the separate m.rtcpConn -> verify m.rtcpConn IS actively read!
	peerPLI := wrapZaloRelayPacket(0x0F, 0x01020304, buildPLI(2002, 1001))
	if _, err := relayConn.WriteToUDP(peerPLI, rtcpConn.LocalAddr().(*net.UDPAddr)); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && sess.Stats().RTCPRxPackets == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if sess.Stats().RTCPRxPackets == 0 {
		t.Fatal("m.rtcpConn packet was never read")
	}

	// 4. Enable video dynamically via SetVideoEnabled(true) -> verify RTCP PLI packet is transmitted to relay!
	sess.SetVideoEnabled(true)
	if !sess.VideoEnabled() {
		t.Fatal("SetVideoEnabled(true) did not activate video")
	}
	gotPLI := false
	readDeadline := time.Now().Add(1500 * time.Millisecond)
	buf := make([]byte, 2048)
	for time.Now().Before(readDeadline) {
		_ = relayConn.SetReadDeadline(time.Now().Add(150 * time.Millisecond))
		n, _, rErr := relayConn.ReadFromUDP(buf)
		if rErr != nil {
			continue
		}
		inner := unwrapZaloRelayRTP(buf[:n])
		if len(inner) >= 12 && inner[1] >= 200 && inner[1] <= 207 && rtcpRequestsKeyframe(inner) {
			gotPLI = true
			break
		}
	}
	if !gotPLI {
		t.Fatal("expected outbound RTCP PLI packet after SetVideoEnabled(true) / RequestRemoteKeyframe")
	}
}
