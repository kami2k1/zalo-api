package client

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
)

// ReadOpusStream splits an Ogg/Opus stream into frames for MediaCallConfig.
func ReadOpusStream(r io.Reader, consume func([]byte) bool) error {
	err := readOggOpusPackets(r, consume)
	if err == io.EOF {
		return nil
	}
	return err
}

// ReadVideoStream expects H.264 Annex B with an access unit delimiter on
// each frame, as produced by x264 with aud=1 and repeat-headers=1.
func ReadVideoStream(r io.Reader, consume func([]byte) bool) error {
	buf := make([]byte, 8192)
	var pending []byte
	scan := 6
	for {
		n, e := r.Read(buf)
		pending = append(pending, buf[:n]...)
		for {
			k := findAUDDelimiter(pending, scan)
			if k < 0 {
				scan = max(6, len(pending)-5)
				break
			}
			unit := stripLeadingAUD(pending[:k])
			if len(unit) > 0 && !consume(unit) {
				return nil
			}
			pending = pending[k:]
			scan = 6
		}
		if len(pending) > 1<<20 {
			return errors.New("zalo: oversized H264 frame")
		}
		if e == io.EOF {
			if unit := stripLeadingAUD(pending); len(unit) > 0 {
				consume(unit)
			}
			return nil
		}
		if e != nil {
			return e
		}
	}
}

type rxPacketKey struct {
	ssrc uint32
	ts   uint32
	seq  uint16
}

type accessUnitReceiver struct {
	data            []byte
	seq             uint16
	source, ts      uint32
	fuaMode         bool
	curSeqs         []uint16
	delivered       [64]rxPacketKey
	deliveredLen    int
	deliveredPos    int
	plaintextActive bool
	plaintextSrc    uint32
	plaintextTS     uint32
}

func hasAnnexBStartCode(b []byte) bool {
	return bytes.HasPrefix(b, []byte{0, 0, 0, 1}) || bytes.HasPrefix(b, []byte{0, 0, 1})
}

func isPlaintextVideoStart(p []byte) bool {
	if hasAnnexBStartCode(p) {
		return true
	}
	return len(p) >= 6 && (p[0]&0x1F) == 28 && (p[1]&0x9F) == 0x80 && hasAnnexBStartCode(p[2:])
}

func (v *accessUnitReceiver) resetCurrent() {
	v.data = nil
	v.fuaMode = false
	v.curSeqs = v.curSeqs[:0]
}

func (v *accessUnitReceiver) hasCurSeq(seq uint16) bool {
	for _, s := range v.curSeqs {
		if s == seq {
			return true
		}
	}
	return false
}

func (v *accessUnitReceiver) addCurSeq(seq uint16) {
	v.curSeqs = append(v.curSeqs, seq)
}

func (v *accessUnitReceiver) isDelivered(ssrc, ts uint32, seq uint16) bool {
	key := rxPacketKey{ssrc: ssrc, ts: ts, seq: seq}
	for i := 0; i < v.deliveredLen; i++ {
		if v.delivered[i] == key {
			return true
		}
	}
	return false
}

func (v *accessUnitReceiver) recordDelivered(ssrc, ts uint32, seq uint16) {
	v.delivered[v.deliveredPos] = rxPacketKey{ssrc: ssrc, ts: ts, seq: seq}
	v.deliveredPos = (v.deliveredPos + 1) % len(v.delivered)
	if v.deliveredLen < len(v.delivered) {
		v.deliveredLen++
	}
}

func (v *accessUnitReceiver) markCurrentDelivered() {
	for _, seq := range v.curSeqs {
		v.recordDelivered(v.source, v.ts, seq)
	}
}

func (v *accessUnitReceiver) shouldSkipSRTP(pkt, p []byte) bool {
	if len(pkt) < 12 || len(p) == 0 {
		return false
	}
	src := binary.BigEndian.Uint32(pkt[8:12])
	ts := binary.BigEndian.Uint32(pkt[4:8])
	if isPlaintextVideoStart(p) {
		if (p[0]&0x1F) == 28 && (p[1]&0x80) != 0 {
			v.plaintextActive = true
			v.plaintextSrc = src
			v.plaintextTS = ts
		} else {
			v.plaintextActive = false
		}
		return true
	}
	if v.plaintextActive && v.plaintextSrc == src && v.plaintextTS == ts &&
		len(p) >= 3 && (p[0]&0x1F) == 28 && (p[1]&0x1F) == 0 {
		if (p[1] & 0x40) != 0 {
			v.plaintextActive = false
		}
		return true
	}
	return false
}

func (v *accessUnitReceiver) accept(pkt, p []byte) []byte {
	if len(p) == 0 || len(pkt) < 12 {
		return nil
	}
	seq := binary.BigEndian.Uint16(pkt[2:4])
	ts := binary.BigEndian.Uint32(pkt[4:8])
	source := binary.BigEndian.Uint32(pkt[8:12])

	if v.isDelivered(source, ts, seq) {
		return nil
	}
	if v.data != nil && v.source == source && v.ts == ts && v.hasCurSeq(seq) {
		return nil
	}

	// 1. Plain Annex-B single-packet AU (Zalo native unfragmented video).
	if hasAnnexBStartCode(p) {
		v.resetCurrent()
		v.recordDelivered(source, ts, seq)
		return bytes.Clone(p)
	}

	nalType := p[0] & 0x1F

	// 2. Zalo 0x1C Annex-B fragmentation (accept any NRI bits when FU nalType==0).
	if nalType == 28 && len(p) >= 2 && (p[1]&0x1F) == 0 {
		if len(p) < 3 {
			return nil
		}
		if p[1]&0x80 != 0 {
			v.resetCurrent()
			v.seq, v.source, v.ts, v.fuaMode = seq, source, ts, false
			v.data = make([]byte, 0, len(p)*2)
		}
		if v.data == nil || v.fuaMode || v.seq != seq || v.ts != ts || v.source != source || len(v.data)+len(p)-2 > 1<<20 {
			v.resetCurrent()
			return nil
		}
		v.addCurSeq(seq)
		v.seq++
		v.data = append(v.data, p[2:]...)
		if p[1]&0x40 == 0 {
			return nil
		}
		unit := v.data
		v.markCurrentDelivered()
		v.resetCurrent()
		if !hasAnnexBStartCode(unit) {
			return nil
		}
		return unit
	}

	// 3. RFC 6184 FU-A fragmentation (nalType==28, inner NAL type 1..31).
	if nalType == 28 {
		if len(p) < 3 {
			return nil
		}
		innerType := p[1] & 0x1F
		if innerType == 0 {
			return nil
		}
		if p[1]&0x80 != 0 {
			v.resetCurrent()
			v.seq, v.source, v.ts, v.fuaMode = seq, source, ts, true
			nalHeader := (p[0] & 0xE0) | innerType
			v.data = make([]byte, 0, 5+len(p)*2)
			v.data = append(v.data, 0x00, 0x00, 0x00, 0x01, nalHeader)
		}
		if v.data == nil || !v.fuaMode || v.seq != seq || v.ts != ts || v.source != source || len(v.data)+len(p)-2 > 1<<20 {
			v.resetCurrent()
			return nil
		}
		v.addCurSeq(seq)
		v.seq++
		v.data = append(v.data, p[2:]...)
		if p[1]&0x40 == 0 {
			return nil
		}
		unit := v.data
		v.markCurrentDelivered()
		v.resetCurrent()
		return unit
	}

	// 4. RFC 6184 STAP-A aggregation packet (nalType==24).
	if nalType == 24 {
		v.resetCurrent()
		var out []byte
		off := 1
		for off+2 <= len(p) {
			nLen := int(binary.BigEndian.Uint16(p[off : off+2]))
			off += 2
			if nLen <= 0 || off+nLen > len(p) {
				return nil
			}
			out = append(out, 0x00, 0x00, 0x00, 0x01)
			out = append(out, p[off:off+nLen]...)
			off += nLen
		}
		if len(out) == 0 || off != len(p) {
			return nil
		}
		v.recordDelivered(source, ts, seq)
		return out
	}

	// 5. RFC 6184 Single NAL unit (nalType 1..23, forbidden_zero_bit == 0).
	if (p[0]&0x80) == 0 && nalType >= 1 && nalType <= 23 {
		v.resetCurrent()
		out := make([]byte, 4+len(p))
		out[3] = 0x01
		copy(out[4:], p)
		v.recordDelivered(source, ts, seq)
		return out
	}

	v.resetCurrent()
	return nil
}

func deliverMedia(packet []byte, s *srtpContext, v *accessUnitReceiver, deliver func([]byte)) {
	off := rtpPayloadOffset(packet)
	if off < 0 || off >= len(packet) {
		return
	}
	if s != nil {
		if v == nil || !v.shouldSkipSRTP(packet, packet[off:]) {
			s.cryptRTPPacket(packet)
		}
	}
	p := packet[off:]
	if packet[0]&0x20 != 0 {
		n := int(p[len(p)-1])
		if n == 0 || n >= len(p) {
			return
		}
		p = p[:len(p)-n]
	}
	if v != nil {
		if unit := v.accept(packet, p); len(unit) > 0 {
			deliver(unit)
		}
	} else if len(p) <= 1275 {
		deliver(bytes.Clone(p))
	}
}
