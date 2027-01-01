package client

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/model"
)

const (
	videoPT                = 97
	videoPTFrag            = 98
	audioPT                = 112
	zaloFragIndicator      = 0x1C
	rtpMaxPayload          = 1200
	videoIDRIntervalFrames = 24
	audioSampleRate        = 16000
	audioFrameSamples      = 320
)

var (
	opusSilenceFrame = []byte{0x48, 0x0B, 0xE4, 0xFA, 0xC7, 0x05}

	h264SPS = []byte{
		0x67, 0x42, 0xC0, 0x1E, 0xDA, 0x05, 0x07, 0xEC, 0x04, 0x40, 0x00, 0x00, 0x03, 0x00, 0x40, 0x00,
		0x00, 0x07, 0x83, 0xC5, 0x8B, 0xA8,
	}
	h264PPS = []byte{0x68, 0xCE, 0x0F, 0x2C, 0x80}
	h264IDR = []byte{
		0x65, 0x88, 0x84, 0x5C, 0x46, 0x28, 0x00, 0x08, 0x6C, 0xC7, 0x00, 0x02, 0x51, 0xC0, 0x19, 0x39,
		0x39, 0x39, 0x39, 0x39, 0x39, 0x39, 0x39, 0x39, 0x39, 0x39, 0x39, 0x39, 0x39, 0x39, 0x39, 0x39,
		0x39, 0x3A, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE,
		0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA,
		0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB,
		0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE,
		0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA,
		0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB,
		0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE,
		0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA,
		0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB,
		0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE,
		0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA,
		0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB,
		0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE,
		0xBA, 0xEB, 0xAE, 0xBC,
	}
	h264IDRAlt = []byte{
		0x65, 0x88, 0x82, 0x1F, 0x11, 0x8A, 0x00, 0x02, 0x22, 0xF1, 0xC0, 0x00, 0xB4, 0x70, 0x01, 0x93,
		0x93, 0x93, 0x93, 0x93, 0x93, 0x93, 0x93, 0x93, 0x93, 0x93, 0x93, 0x93, 0x93, 0x93, 0x93, 0x93,
		0x93, 0x93, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA,
		0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB,
		0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE,
		0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA,
		0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB,
		0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE,
		0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA,
		0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB,
		0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE,
		0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA,
		0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB,
		0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE,
		0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA, 0xEB, 0xAE, 0xBA,
		0xEB, 0xAE, 0xBA, 0xEB, 0xC0,
	}
	h264PSlices = [][]byte{
		{0x41, 0x9A, 0x21, 0x70, 0x09, 0x6C},
		{0x41, 0x9A, 0x41, 0x70, 0x09, 0x6C},
		{0x41, 0x9A, 0x61, 0x70, 0x09, 0x6C},
		{0x41, 0x9A, 0x81, 0x70, 0x09, 0x6C},
		{0x41, 0x9A, 0xA1, 0x70, 0x09, 0x6C},
		{0x41, 0x9A, 0xC1, 0x70, 0x09, 0x6C},
		{0x41, 0x9A, 0xE1, 0x70, 0x09, 0x6C},
		{0x41, 0x9B, 0x01, 0x70, 0x09, 0x6C},
		{0x41, 0x9B, 0x21, 0x70, 0x09, 0x6C},
		{0x41, 0x9B, 0x41, 0x70, 0x09, 0x6C},
		{0x41, 0x9B, 0x61, 0x70, 0x09, 0x6C},
		{0x41, 0x9B, 0x81, 0x70, 0x09, 0x6C},
		{0x41, 0x9B, 0xA1, 0x70, 0x09, 0x6C},
		{0x41, 0x9B, 0xC1, 0x70, 0x09, 0x6C},
	}
)

type MediaCallConfig struct {
	// Non-nil live sources replace the file and synthetic sources. Supply one
	// 20 ms Opus packet or one Annex B access unit per channel message.
	OpusInput, H264Input <-chan []byte
	// Receivers run on the network goroutine. They own their slice and must
	// return immediately. No incoming media is retained by default.
	OnOpus, OnH264 func([]byte)
	// An explicit list restricts group invitations and disables 1:1 fallback.
	Invitees           []model.ID
	CalleeID           model.ID
	GroupID            model.ID
	IsVideo            bool
	ExternalMediaState bool // Application serializes camera/mic signaling, including the initial connected state.
	StartCameraPaused  bool // Answer/start a video session with local camera initially off (12006 isOnCam=0) while still receiving remote video.
	MediaPath          string
	Playlist           []string
	VideoAspect        string
	VideoPath          string
	AudioPath          string
	LoopMedia          bool
	OnRinging          func(callID int)
	OnAnswered         func(callID int)
	OnEnded            func(callID int, reason string)
	OnLog              func(tag string, msg string)
}

type MediaCallStats struct {
	AudioTxPackets uint32
	VideoTxPackets uint32
	VideoTxFrames  uint32
	AudioRxPackets uint32
	VideoRxPackets uint32
	RTCPTxPackets  uint32
	RTCPRxPackets  uint32
}

type MediaCallSession struct {
	client        *Client
	callCtx       context.Context
	cfg           MediaCallConfig
	callID        int
	groupID32     uint32
	fromUID32     uint32
	partnerUID32  uint32
	sessID        string
	isCallee      bool
	isGroup       bool
	groupFallback bool
	groupName     string
	groupAvatar   string
	partnersJSON  string
	candidateLegs map[int]string
	rtpIP         string
	rtcpIP        string
	relayToken    atomic.Uint32
	serverTokens  map[string]uint32
	mu            sync.Mutex
	rtpConn       *net.UDPConn
	rtcpConn      *net.UDPConn
	unsubSignal   func()
	connected     atomic.Bool
	startedAt     time.Time
	audioCh       chan []byte
	videoCh       chan []byte
	ffmpegProcs   []*exec.Cmd
	ringCh        chan struct{}
	ringOnce      sync.Once
	answerCh      chan struct{}
	answerOnce    sync.Once
	doneCh        chan struct{}
	doneOnce      sync.Once
	closeOnce     sync.Once
	mediaLoopOnce sync.Once
	videoOverride atomic.Bool
	videoEnabled  atomic.Bool
	videoSendMu   sync.Mutex
	videoEpoch    uint64 // protected by videoSendMu
	videoSynced   atomic.Bool
	videoGap      atomic.Bool
	hevcWarned    atomic.Bool
	pliNotify     chan struct{}
	audioTxPkts   atomic.Uint32
	videoTxPkts   atomic.Uint32
	videoTxFrms   atomic.Uint32
	audioRxPkts   atomic.Uint32
	videoRxPkts   atomic.Uint32
	rtcpTxPkts    atomic.Uint32
	rtcpRxPkts    atomic.Uint32
	srtpCtx       *srtpContext
}

type zrtpRelayServer struct {
	RTP      string
	RTCP     string
	RTPIPv6  string
	RTCPIPv6 string
	TPType   int
}

type zrtpProbeResult struct {
	LocalPort    int
	PublicIP     string
	PublicPort   int
	EchoStats    map[string][2]int
	SelectedRTP  string
	Token        uint32
	ServerTokens map[string]uint32
}

type rtpRxStats struct {
	started       bool
	baseSeq       uint16
	maxSeq        uint16
	cycles        uint32
	received      uint32
	expectedPrior uint32
	receivedPrior uint32
}

func (r *rtpRxStats) update(seq uint16) bool {
	gap := false
	if !r.started {
		r.started = true
		r.baseSeq = seq
		r.maxSeq = seq
	} else {
		d := seq - r.maxSeq
		if d != 0 && d < 0x8000 {
			gap = d > 1
			if seq < r.maxSeq {
				r.cycles += 1 << 16
			}
			r.maxSeq = seq
		}
	}
	r.received++
	return gap
}

func (r *rtpRxStats) block(ssrc uint32, lsr uint32, dlsr uint32) ([]byte, bool) {
	if !r.started {
		return nil, false
	}
	extMax := r.cycles | uint32(r.maxSeq)
	expected := (extMax - uint32(r.baseSeq)) + 1
	var lostTotal uint32
	if expected > r.received {
		lostTotal = expected - r.received
		if lostTotal > 0x7FFFFF {
			lostTotal = 0x7FFFFF
		}
	}
	expInt := expected - r.expectedPrior
	rcvInt := r.received - r.receivedPrior
	r.expectedPrior = expected
	r.receivedPrior = r.received
	var lostInt uint32
	if expInt > rcvInt {
		lostInt = expInt - rcvInt
	}
	var fraction uint8
	if expInt > 0 {
		f := (uint64(lostInt) * 256) / uint64(expInt)
		if f > 255 {
			f = 255
		}
		fraction = uint8(f)
	}
	b := make([]byte, 24)
	binary.BigEndian.PutUint32(b[0:4], ssrc)
	b[4] = fraction
	var lt [4]byte
	binary.BigEndian.PutUint32(lt[:], lostTotal)
	copy(b[5:8], lt[1:4])
	binary.BigEndian.PutUint32(b[8:12], extMax)
	binary.BigEndian.PutUint32(b[16:20], lsr)
	binary.BigEndian.PutUint32(b[20:24], dlsr)
	return b, true
}

var lastReqCallID atomic.Int64

func nextReqCallID() int {
	base := (time.Now().UnixMilli() % 1_800_000_000) + 100_000_000
	for {
		prev := lastReqCallID.Load()
		next := base
		if next <= prev {
			next = prev + 1
		}
		if lastReqCallID.CompareAndSwap(prev, next) {
			return int(next)
		}
	}
}

func (s *CallService) DialMediaCall(ctx context.Context, cfg MediaCallConfig) (*MediaCallSession, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: call service is unavailable")
	}
	isGroup := !cfg.GroupID.IsEmpty()
	if !isGroup && cfg.CalleeID.IsEmpty() {
		return nil, errors.New("zalo: callee ID or group ID is required")
	}
	WarmMediaCache(cfg)
	reqCallID := nextReqCallID()

	var parsed401 map[string]any
	var realCallID int
	var fromUID32 uint32
	var partnerUID32 uint32
	var groupID32 uint32
	var partnersVec []string
	var groupFallback bool
	groupName := "Group"
	groupAvt := ""
	maxUsers := 10
	candidateLegs := make(map[int]string)
	cleanGID := cfg.GroupID.StripGroupPrefix()

	if isGroup {
		if gid64, err := strconv.ParseUint(cleanGID, 10, 32); err == nil {
			groupID32 = uint32(gid64)
		}
		if gInfo, err := s.client.Group.GetInfo(ctx, cfg.GroupID); err == nil && gInfo != nil {
			if gInfo.Name != "" {
				groupName = gInfo.Name
			}
			if gInfo.FullAvatar != "" {
				groupAvt = gInfo.FullAvatar
			} else if gInfo.Avatar != "" {
				groupAvt = gInfo.Avatar
			}
			myUID := string(s.client.SelfID())
			calleeStr := cfg.CalleeID.String()
			if calleeStr != "" && calleeStr != myUID {
				partnersVec = append(partnersVec, calleeStr)
			}
			for _, mID := range gInfo.MemberIDs {
				u := string(mID)
				if u != "" && u != myUID && u != calleeStr {
					partnersVec = append(partnersVec, u)
					if len(partnersVec) >= 10 {
						break
					}
				}
			}
		}
		if cfg.Invitees != nil {
			partnersVec = nil
			if len(cfg.Invitees) == 0 || len(cfg.Invitees) > 10 {
				return nil, errors.New("zalo: select 1 to 10 call participants")
			}
			seen := map[model.ID]bool{}
			for _, id := range cfg.Invitees {
				if id.IsEmpty() || id == s.client.SelfID() || seen[id] || strings.Trim(id.String(), "0123456789") != "" {
					return nil, errors.New("zalo: invalid call participant")
				}
				seen[id] = true
				partnersVec = append(partnersVec, id.String())
			}
		} else if len(partnersVec) == 0 {
			partnersVec = []string{string(cfg.CalleeID)}
		}

		grpTypeWire := 0
		if cfg.IsVideo {
			grpTypeWire = 1
		}
		innerMeta, _ := json.Marshal(map[string]any{
			"extraData":   "",
			"groupAvatar": groupAvt,
			"groupId":     cleanGID,
			"groupName":   groupName,
			"maxUsers":    maxUsers,
			"noiseId":     partnersVec,
		})
		partnersJSON, _ := json.Marshal(partnersVec)

		req12433 := map[string]any{
			"groupId":     cleanGID,
			"callId":      reqCallID,
			"typeRequest": grpTypeWire,
			"data":        string(innerMeta),
			"partners":    string(partnersJSON),
			"imei":        identityIMEI(s.client),
		}
		raw12433, err := s.GroupCallRequest(ctx, req12433)
		if err != nil {
			return nil, fmt.Errorf("zalo: GroupCallRequest (12433) failed: %w", err)
		}
		if cfg.OnLog != nil {
			cfg.OnLog("12433", string(raw12433))
		}
		parsed401 = unwrapCallDataMap(raw12433)
		realCallID = mapInt(parsed401, "id", "callId")
		if realCallID <= 0 {
			realCallID = reqCallID
		}
		if gid32 := mapUint32(parsed401, "groupId"); gid32 != 0 {
			groupID32 = gid32
		}
		if mu := mapInt(parsed401, "maxUsers"); mu > 0 {
			maxUsers = mu
		}
		fromUID32 = resolveFromUID32(s.client, parsed401)
		if toIDs, ok := parsed401["toId"].([]any); ok {
			for _, item := range toIDs {
				var u32 uint32
				switch v := item.(type) {
				case float64:
					u32 = uint32(uint64(v))
				case string:
					u32 = uidStrToU32(v)
				}
				if u32 != 0 && u32 != fromUID32 {
					partnerUID32 = u32
					break
				}
			}
		}

		// Fallback candidates: when 12433 returns status != 0 or no relay servers,
		// dial candidates directly via 401 concurrent calls to ring group members.
		if cfg.Invitees != nil && (mapInt(parsed401, "status") != 0 || len(collectRelayServers(parsed401)) == 0) {
			return nil, errors.New("zalo: group relay unavailable")
		}
		if len(collectRelayServers(parsed401)) == 0 && len(partnersVec) > 0 {
			if cfg.OnLog != nil {
				cfg.OnLog("GROUP_FALLBACK", fmt.Sprintf("12433 has no servers (status=%d), dialing %d candidates via 401", mapInt(parsed401, "status"), len(partnersVec)))
			}
			reqType := CallTypeVoice
			if cfg.IsVideo {
				reqType = CallTypeVideo
			}
			groupFallback = true
			for i, cand := range partnersVec {
				reqCallID_i := reqCallID + i*10
				req401 := map[string]any{
					"calleeId":    cand,
					"callId":      reqCallID_i,
					"codec":       "[]",
					"typeRequest": reqType,
					"imei":        identityIMEI(s.client),
				}
				rawCand, err := s.GetServerInfo(ctx, req401)
				if err == nil {
					pCand := unwrapCallDataMap(rawCand)
					if mapInt(pCand, "status") == 0 {
						cid := mapInt(pCand, "id")
						if cid <= 0 {
							cid = reqCallID_i
						}
						candidateLegs[cid] = cand
						if len(collectRelayServers(pCand)) > 0 && len(collectRelayServers(parsed401)) == 0 {
							parsed401 = pCand
							partnerUID32 = resolvePartnerUID32(cand, pCand)
							realCallID = cid
							fromUID32 = resolveFromUID32(s.client, pCand)
						}
					}
				}
			}
		}
	} else {
		reqType := CallTypeVoice
		if cfg.IsVideo {
			reqType = CallTypeVideo
		}
		req401 := map[string]any{
			"calleeId":    cfg.CalleeID.String(),
			"callId":      reqCallID,
			"codec":       "[]",
			"typeRequest": reqType,
			"imei":        identityIMEI(s.client),
		}
		raw401, err := s.GetServerInfo(ctx, req401)
		if err != nil {
			return nil, fmt.Errorf("zalo: requestcall (401) failed: %w", err)
		}
		parsed401 = unwrapCallDataMap(raw401)
		if st := mapInt(parsed401, "status"); st != 0 {
			msg := mapStr(parsed401, "msg")
			if msg == "" {
				msg = "requestcall refused"
			}
			return nil, fmt.Errorf("zalo: requestcall (401) status=%d msg=%s", st, msg)
		}
		realCallID = mapInt(parsed401, "id")
		if realCallID <= 0 {
			realCallID = reqCallID
		}
		fromUID32 = resolveFromUID32(s.client, parsed401)
		partnerUID32 = resolvePartnerUID32(cfg.CalleeID.String(), parsed401)
	}

	sessIDRaw := mapStr(parsed401, "sessId", "session")
	if sessIDRaw == "" {
		if cs, ok := parsed401["callSetting"].(map[string]any); ok {
			sessIDRaw = mapStr(cs, "session")
		}
	}
	if sessIDRaw == "" {
		sessIDRaw = generateCallSession()
	}

	partnersJSONBytes, _ := json.Marshal(partnersVec)
	sess := &MediaCallSession{
		client:        s.client,
		callCtx:       ctx,
		cfg:           cfg,
		callID:        realCallID,
		groupID32:     groupID32,
		fromUID32:     fromUID32,
		partnerUID32:  partnerUID32,
		sessID:        sessIDRaw,
		isGroup:       isGroup,
		groupFallback: groupFallback,
		groupName:     groupName,
		groupAvatar:   groupAvt,
		partnersJSON:  string(partnersJSONBytes),
		candidateLegs: candidateLegs,
		serverTokens:  make(map[string]uint32),
		audioCh:       make(chan []byte, 64),
		videoCh:       make(chan []byte, 48),
		ringCh:        make(chan struct{}),
		answerCh:      make(chan struct{}),
		doneCh:        make(chan struct{}),
		pliNotify:     make(chan struct{}, 1),
	}
	sess.videoEnabled.Store(cfg.IsVideo && !cfg.StartCameraPaused)
	if cfg.IsVideo && cfg.StartCameraPaused {
		sess.videoOverride.Store(true)
	}
	sess.logf("INIT", "callId=%d isGroup=%v fromUID32=%d partnerUID32=%d sessLen=%d", realCallID, isGroup, fromUID32, partnerUID32, len(sessIDRaw))

	probe, err := sess.startZRTPRelayProbe(ctx, parsed401)
	if err != nil {
		return nil, err
	}
	sess.logf("ZRTP", "localPort=%d token=%d selected=%s public=%s:%d", probe.LocalPort, probe.Token, probe.SelectedRTP, probe.PublicIP, probe.PublicPort)

	rtpIP, rtcpIP, sessID, codecStr, extendStr := buildPureGoInviteFields(parsed401, cfg.IsVideo, probe)
	if sessID != "" {
		sess.sessID = sessID
	}
	sess.rtpIP = rtpIP
	sess.rtcpIP = rtcpIP

	if isGroup {
		sess.srtpCtx = newSrtpContext(sess.sessID, true)
	}

	sess.unsubSignal = s.client.Handle.OnCallSignal(func(evCtx context.Context, sig event.CallSignal) {
		sess.handleCallSignal(evCtx, sig)
	})

	if isGroup && !groupFallback {
		grpTypeWire := 0
		if cfg.IsVideo {
			grpTypeWire = 1
		}
		inner12434Meta, _ := json.Marshal(map[string]any{
			"extraData":   "",
			"groupAvatar": groupAvt,
			"groupName":   groupName,
			"hostCall":    fromUID32,
			"maxUsers":    maxUsers,
			"noiseId":     partnersVec,
		})
		outer12434Data, _ := json.Marshal(map[string]any{
			"codec":           codecStr,
			"data":            string(inner12434Meta),
			"extendData":      extendStr,
			"rtcpAddress":     rtcpIP,
			"rtcpAddressIPv6": "",
			"rtpAddress":      rtpIP,
			"rtpAddressIPv6":  "",
		})
		req12434 := map[string]any{
			"calleeId": fromUID32,
			"callId":   realCallID,
			"callType": grpTypeWire,
			"data":     string(outer12434Data),
			"session":  sess.sessID,
			"partners": sess.partnersJSON,
			"groupId":  cleanGID,
			"imei":     identityIMEI(s.client),
		}
		if _, err := s.GroupCallStart(ctx, req12434); err != nil {
			_ = sess.Close()
			return nil, fmt.Errorf("zalo: GroupCallCancel (12434) ring invite failed: %w", err)
		}
		_, _ = s.GroupCallBroadcast(ctx, map[string]any{
			"callId":     realCallID,
			"hostCall":   fromUID32,
			"userId":     fromUID32,
			"callState":  3,
			"audioState": 1,
			"videoState": grpTypeWire,
			"params":     "",
		})
	} else {
		// 1-1 call OR group fallback: send 416 ringing request to partner / candidates
		type dialTarget struct {
			callID int
			uid    string
		}
		var targets []dialTarget
		if groupFallback && len(candidateLegs) > 0 {
			for cid, uid := range candidateLegs {
				targets = append(targets, dialTarget{callID: cid, uid: uid})
			}
		} else {
			targets = append(targets, dialTarget{callID: realCallID, uid: cfg.CalleeID.String()})
		}

		for _, tgt := range targets {
			if tgt.uid == "" {
				continue
			}
			req416 := map[string]any{
				"callId":      tgt.callID,
				"calleeId":    tgt.uid,
				"codec":       codecStr,
				"extendData":  extendStr,
				"rtcpAddress": rtcpIP,
				"rtpAddress":  rtpIP,
				"session":     sess.sessID,
				"imei":        identityIMEI(s.client),
				"subCommand":  3,
			}
			raw416, err := s.SendRequest(ctx, req416)
			if err != nil {
				sess.logf("INVITE", "SendRequest (416) to %s failed: %v", tgt.uid, err)
				continue
			}
			parsed416 := unwrapCallDataMap(raw416)
			if st := mapInt(parsed416, "status"); st != 0 {
				sess.logf("INVITE", "SendRequest (416) to %s status=%d msg=%s", tgt.uid, st, mapStr(parsed416, "msg"))
			} else {
				sess.logf("INVITE", "ringing request sent to %s (callId=%d)", tgt.uid, tgt.callID)
			}
		}
	}
	sess.logf("INVITE", "ringing request sent rtp=%s rtcp=%s", rtpIP, rtcpIP)

	go sess.keepaliveLoop(ctx, collectRelayServers(parsed401))
	return sess, nil
}

func (m *MediaCallSession) CallID() int {
	return m.callID
}

func (m *MediaCallSession) Answered() <-chan struct{} {
	return m.answerCh
}

func (m *MediaCallSession) Ringing() <-chan struct{} {
	return m.ringCh
}

func (m *MediaCallSession) Done() <-chan struct{} {
	return m.doneCh
}

// VideoEnabled reports whether video TX and RTCP PLI recovery are currently active.
func (m *MediaCallSession) VideoEnabled() bool {
	if m == nil {
		return false
	}
	return m.isVideoEnabled()
}

// SetVideoEnabled toggles live video transmission and PLI recovery (e.g., when
// upgrading an active voice call to video).
func (m *MediaCallSession) SetVideoEnabled(on bool) {
	if m == nil {
		return
	}
	// Wait for any in-flight datagram before returning camera-off. A frame
	// already packetized by the media loop must pass this same sender gate.
	m.videoSendMu.Lock()
	if !on {
		m.videoEpoch++
	}
	m.videoEnabled.Store(on)
	m.videoOverride.Store(true)
	m.videoSendMu.Unlock()
	if on {
		m.RequestRemoteKeyframe()
	}
}

// InvalidateVideoSource retires frames already taken by the sender, without
// changing whether video or audio is enabled. When switching cameras or
// sharing a screen, stop the old producer and drain its input queue first.
func (m *MediaCallSession) InvalidateVideoSource() {
	if m == nil {
		return
	}
	m.videoSendMu.Lock()
	m.videoEpoch++
	m.videoSendMu.Unlock()
}

// Read and tag a frame atomically with respect to source changes. The lock
// covers a non-blocking receive only, never packetization or encoding.
func (m *MediaCallSession) takeVideoFrame(input <-chan []byte) (frame []byte, epoch uint64, enabled bool) {
	m.videoSendMu.Lock()
	defer m.videoSendMu.Unlock()
	if !m.isVideoEnabled() {
		return nil, m.videoEpoch, false
	}
	select {
	case frame, ok := <-input:
		return frame, m.videoEpoch, ok && len(frame) > 0
	default:
		return nil, m.videoEpoch, true
	}
}

func (m *MediaCallSession) writeVideoDatagram(epoch uint64, conn *net.UDPConn, peer *net.UDPAddr, packet []byte) bool {
	m.videoSendMu.Lock()
	defer m.videoSendMu.Unlock()
	if epoch != m.videoEpoch || !m.isVideoEnabled() {
		return false
	}
	if _, err := conn.WriteToUDP(packet, peer); err != nil {
		return false
	}
	m.videoTxPkts.Add(1)
	return true
}

// RequestRemoteKeyframe resets remote video sync state and wakes the media loop
// to immediately send an RTCP PLI keyframe request to the peer.
func (m *MediaCallSession) RequestRemoteKeyframe() {
	if m == nil {
		return
	}
	m.videoSynced.Store(false)
	m.videoGap.Store(true)
	m.notifyPLI()
}

func (m *MediaCallSession) isVideoEnabled() bool {
	if m.videoOverride.Load() {
		return m.videoEnabled.Load()
	}
	return m.cfg.IsVideo
}

// isVideoSession reports whether video media/RTCP reception is active for this
// call even when local camera transmission is currently paused (isOnCam=0).
func (m *MediaCallSession) isVideoSession() bool {
	return m.cfg.IsVideo || m.isVideoEnabled()
}

func (m *MediaCallSession) ensurePLINotify() chan struct{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pliNotify == nil {
		m.pliNotify = make(chan struct{}, 1)
	}
	return m.pliNotify
}

func (m *MediaCallSession) notifyPLI() {
	if m == nil {
		return
	}
	ch := m.ensurePLINotify()
	select {
	case ch <- struct{}{}:
	default:
	}
}

func (m *MediaCallSession) Stats() MediaCallStats {
	return MediaCallStats{
		AudioTxPackets: m.audioTxPkts.Load(),
		VideoTxPackets: m.videoTxPkts.Load(),
		VideoTxFrames:  m.videoTxFrms.Load(),
		AudioRxPackets: m.audioRxPkts.Load(),
		VideoRxPackets: m.videoRxPkts.Load(),
		RTCPTxPackets:  m.rtcpTxPkts.Load(),
		RTCPRxPackets:  m.rtcpRxPkts.Load(),
	}
}

func (m *MediaCallSession) Close() error {
	if m == nil {
		return nil
	}
	m.closeOnce.Do(func() {
		m.closeInternal()
	})
	return nil
}

func (m *MediaCallSession) closeInternal() {
	m.markDone("closed")
	if m.unsubSignal != nil {
		m.unsubSignal()
	}
	m.mu.Lock()
	procs := m.ffmpegProcs
	m.ffmpegProcs = nil
	rtpConn := m.rtpConn
	rtcpConn := m.rtcpConn
	rtpIP := m.rtpIP
	m.mu.Unlock()

	for _, p := range procs {
		if p != nil && p.Process != nil {
			_ = p.Process.Kill()
		}
	}
	if rtpConn != nil && rtpIP != "" {
		if addr, err := net.ResolveUDPAddr("udp", rtpIP); err == nil {
			var pktEnd []byte
			if m.isGroup && !m.groupFallback {
				pktEnd = buildZRTPGroupEndPacket(m.fromUID32, m.relayToken.Load(), uint32(m.callID))
			} else {
				pktEnd = buildZRTPEndPacket(m.fromUID32, uint32(m.callID), m.sessID)
			}
			_, _ = rtpConn.WriteToUDP(pktEnd, addr)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if m.isGroup && !m.groupFallback {
		grpTypeWire := 0
		if m.isVideoEnabled() {
			grpTypeWire = 1
		}
		partnersStr := m.partnersJSON
		if partnersStr == "" {
			partnersStr = "[]"
		}
		payload := map[string]any{
			"calleeId": m.fromUID32,
			"callId":   m.callID,
			"callType": grpTypeWire,
			"hostCall": m.fromUID32,
			"data":     "",
			"partners": partnersStr,
			"groupId":  m.cfg.GroupID.StripGroupPrefix(),
		}
		if m.connected.Load() {
			_, _ = m.client.Call.GroupCallEnd(ctx, payload)
		} else {
			_, _ = m.client.Call.GroupCallCancel(ctx, payload)
		}
	} else if m.connected.Load() {
		_, _ = m.client.Call.EndCall(ctx, m.cfg.CalleeID, m.callID)
		dur := int(time.Since(m.startedAt).Seconds())
		_, _ = m.client.Call.LogEndCall(ctx, map[string]any{
			"call_id":    m.callID,
			"partner_id": m.cfg.CalleeID.String(),
			"status":     0,
			"logdata":    "{}",
			"duration":   dur,
			"role":       1,
		})
	} else {
		callType := CallTypeVoice
		if m.isVideoEnabled() {
			callType = CallTypeVideo
		}
		_, _ = m.client.Call.CancelCall(ctx, m.cfg.CalleeID, m.callID, callType)
	}
	if rtpConn != nil {
		_ = rtpConn.Close()
	}
	if rtcpConn != nil && rtcpConn != rtpConn {
		_ = rtcpConn.Close()
	}
}

func (m *MediaCallSession) logf(tag string, format string, args ...any) {
	if m.cfg.OnLog != nil {
		m.cfg.OnLog(tag, fmt.Sprintf(format, args...))
	}
}

func (m *MediaCallSession) markDone(reason string) {
	m.doneOnce.Do(func() {
		close(m.doneCh)
		if m.cfg.OnEnded != nil {
			go m.cfg.OnEnded(m.callID, reason)
		}
	})
}

func (m *MediaCallSession) handleCallSignal(_ context.Context, sig event.CallSignal) {
	var dataMap map[string]any
	if len(sig.Data) > 0 {
		_ = json.Unmarshal(sig.Data, &dataMap)
	}
	sigCallID := sig.CallID
	if sigCallID == 0 {
		sigCallID = int64(mapInt(dataMap, "callId", "id"))
	}
	if sigCallID == 0 {
		if params, ok := dataMap["params"].(string); ok && params != "" {
			var pm map[string]any
			if json.Unmarshal([]byte(params), &pm) == nil {
				sigCallID = int64(mapInt(pm, "id", "callId"))
			}
		}
	}
	isMyCall := sigCallID == int64(m.callID)
	if !isMyCall && m.groupFallback && m.candidateLegs != nil {
		if _, ok := m.candidateLegs[int(sigCallID)]; ok {
			isMyCall = true
		}
	}
	if !isMyCall {
		return
	}
	m.logf("EVT", "act=%s callId=%d data=%s", sig.Action, sigCallID, string(sig.Data))

	switch sig.Action {
	case "ring_ring", "group_ring_ring":
		if puid := mapUint32(dataMap, "uidFrom", "fromId"); puid != 0 && puid != m.fromUID32 {
			m.partnerUID32 = puid
		}
		m.ringOnce.Do(func() {
			close(m.ringCh)
			if m.cfg.OnRinging != nil {
				go m.cfg.OnRinging(m.callID)
			}
		})
	case "answer", "group_answer":
		status := mapInt(dataMap, "status")
		if sig.Action == "group_answer" {
			if extStr, ok := dataMap["extraData"].(string); ok && strings.HasPrefix(strings.TrimSpace(extStr), "{") {
				var extMap map[string]any
				if json.Unmarshal([]byte(strings.TrimSpace(extStr)), &extMap) == nil {
					if _, hasSt := extMap["status"]; hasSt {
						status = mapInt(extMap, "status")
					}
				}
			}
		}
		if status == 5 && !m.connected.Load() {
			return
		}
		if status != 0 {
			m.markDone(fmt.Sprintf("rejected_status_%d", status))
			return
		}
		if puid := mapUint32(dataMap, "uidFrom", "fromId"); puid != 0 && puid != m.fromUID32 {
			m.partnerUID32 = puid
		}
		if m.connected.Swap(true) {
			if m.isGroup && !m.groupFallback && m.rtpConn != nil && m.rtpIP != "" && m.partnerUID32 != 0 {
				if addr, err := net.ResolveUDPAddr("udp", m.rtpIP); err == nil {
					pktSub := buildZRTPGroupSubscribeVideoPacket(m.fromUID32, m.relayToken.Load(), 1, []uint32{m.partnerUID32})
					_, _ = m.rtpConn.WriteToUDP(pktSub, addr)
				}
			}
			return
		}
		if sigCallID != 0 && int(sigCallID) != m.callID {
			m.callID = int(sigCallID)
		}
		m.startedAt = time.Now()
		mediaParams := parseSignalMediaParams(dataMap)
		if selSrv := mapStr(mediaParams, "rtpSerIp", "rtpIP"); selSrv != "" {
			m.mu.Lock()
			m.rtpIP = selSrv
			if !m.isGroup || m.groupFallback {
				m.rtcpIP = selSrv
			}
			tok := m.serverTokens[selSrv]
			if tok != 0 {
				m.relayToken.Store(tok)
			}
			m.mu.Unlock()
			if tok == 0 && m.rtpConn != nil {
				if addr, err := net.ResolveUDPAddr("udp", selSrv); err == nil {
					var pktInit []byte
					if m.isGroup && !m.groupFallback {
						pktInit = buildZRTPGroupInitPacket(m.fromUID32, uint32(m.callID), m.groupID32, 2, m.sessID)
					} else {
						pktInit = buildZRTPInitPacket(!m.isCallee, m.fromUID32, m.partnerUID32, uint32(m.callID), 2, m.sessID)
					}
					_, _ = m.rtpConn.WriteToUDP(pktInit, addr)
				}
			}
			m.logf("MEDIA", "switched relay to rtpSerIp=%s token=%d", selSrv, m.relayToken.Load())
		}
		if m.rtpConn != nil && m.rtpIP != "" {
			if addr, err := net.ResolveUDPAddr("udp", m.rtpIP); err == nil {
				if m.isGroup && !m.groupFallback {
					tok := m.relayToken.Load()
					pktPing := buildZRTPGroupPingPacket(m.fromUID32, tok, uint32(m.callID), m.groupID32, m.sessID)
					_, _ = m.rtpConn.WriteToUDP(pktPing, addr)
					pktLay := buildZRTPGroupVideoLayersPacket(m.fromUID32, tok, 1)
					_, _ = m.rtpConn.WriteToUDP(pktLay, addr)
					if m.partnerUID32 != 0 {
						pktSub := buildZRTPGroupSubscribeVideoPacket(m.fromUID32, tok, 2, []uint32{m.partnerUID32})
						_, _ = m.rtpConn.WriteToUDP(pktSub, addr)
					}
				} else {
					pktPing := buildZRTPPingPacket(m.fromUID32, m.relayToken.Load(), m.sessID)
					_, _ = m.rtpConn.WriteToUDP(pktPing, addr)
				}
			}
		}
		feedCtx := m.callCtx
		if feedCtx == nil {
			feedCtx = context.Background()
		}
		if !m.stopped(feedCtx) {
			m.startMediaFeeders(feedCtx)
			go m.runMediaLoop()
		}
		go func() {
			ackCtx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			if !m.isGroup {
				_, _ = m.client.Call.AnswerAck(ackCtx, map[string]any{
					"calleeId": m.cfg.CalleeID.String(),
					"callId":   m.callID,
					"status":   0,
				})
			}

			// A desktop client has its own serialized state sender. A delayed,
			// independent startup write could overwrite a mute/camera-off click.
			if m.cfg.ExternalMediaState {
				return
			}
			select {
			case <-m.doneCh:
				return
			case <-feedCtx.Done():
				return
			case <-time.After(250 * time.Millisecond):
			}
			if m.stopped(feedCtx) {
				return
			}
			callee := m.cfg.CalleeID.String()
			if callee == "" && m.partnerUID32 != 0 {
				callee = strconv.FormatUint(uint64(m.partnerUID32), 10)
			}
			cam := 0
			if m.isVideoEnabled() {
				cam = 1
			}
			_, _ = m.client.Call.GetInfo(ackCtx, map[string]any{"calleeId": callee, "callId": m.callID, "isOnCam": cam, "isOnMic": 0, "data": ""})
			if m.isGroup && !m.stopped(feedCtx) {
				cam = 0
				if m.isVideoEnabled() {
					cam = 1
				}
				_, _ = m.client.Call.GroupCallBroadcast(ackCtx, map[string]any{"callId": m.callID, "hostCall": m.fromUID32, "userId": m.fromUID32, "callstate": 3, "audiostate": 1, "videostate": cam, "params": ""})
			}
		}()
		m.answerOnce.Do(func() {
			close(m.answerCh)
			if m.cfg.OnAnswered != nil {
				go m.cfg.OnAnswered(m.callID)
			}
		})
	case "end_call", "cancel", "group_end_call", "group_cancel":
		m.markDone(sig.Action)
	}
}

func (m *MediaCallSession) startZRTPRelayProbe(ctx context.Context, parsed401 map[string]any) (*zrtpProbeResult, error) {
	rtpConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return nil, err
	}
	_ = rtpConn.SetWriteBuffer(1048576)
	_ = rtpConn.SetReadBuffer(1048576)
	servers := collectRelayServers(parsed401)
	needSeparateRTCP := false
	for _, srv := range servers {
		if srv.RTCP != "" && srv.RTCP != srv.RTP {
			needSeparateRTCP = true
			break
		}
	}
	rtcpConn := rtpConn
	if needSeparateRTCP {
		if c, rErr := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0}); rErr == nil {
			_ = c.SetWriteBuffer(1048576)
			_ = c.SetReadBuffer(1048576)
			rtcpConn = c
		}
	}
	m.rtpConn = rtpConn
	m.rtcpConn = rtcpConn

	localPort := 60020
	if la, ok := rtpConn.LocalAddr().(*net.UDPAddr); ok && la.Port > 0 {
		localPort = la.Port
	}
	probe := &zrtpProbeResult{
		LocalPort:    localPort,
		EchoStats:    make(map[string][2]int),
		ServerTokens: make(map[string]uint32),
	}
	var pktInit []byte
	var pktInitV6 []byte
	if m.isGroup && !m.groupFallback {
		pktInit = buildZRTPGroupInitPacket(m.fromUID32, uint32(m.callID), m.groupID32, 2, m.sessID)
		pktInitV6 = buildZRTPGroupInitPacketV6(m.fromUID32, uint32(m.callID), m.sessID)
	} else {
		pktInit = buildZRTPInitPacket(!m.isCallee, m.fromUID32, m.partnerUID32, uint32(m.callID), 2, m.sessID)
	}
	tsNow := strconv.FormatInt(time.Now().Unix(), 10)
	tStart := time.Now()
	var echoSeq uint32 = 1

	abort := func() (*zrtpProbeResult, error) {
		_ = rtpConn.Close()
		if rtcpConn != rtpConn {
			_ = rtcpConn.Close()
		}
		return nil, ctx.Err()
	}
	for burst := 0; burst < 2; burst++ {
		for _, srv := range servers {
			if ctx.Err() != nil {
				return abort()
			}
			addr, err := net.ResolveUDPAddr("udp", srv.RTP)
			if err != nil {
				continue
			}
			_, _ = rtpConn.WriteToUDP(pktInit, addr)
			if len(pktInitV6) > 0 {
				_, _ = rtpConn.WriteToUDP(pktInitV6, addr)
			}
			for i := 0; i < 7; i++ {
				pktEcho := buildZRTPEchoPacket(echoSeq, tsNow)
				echoSeq++
				_, _ = rtpConn.WriteToUDP(pktEcho, addr)
			}
		}
		time.Sleep(20 * time.Millisecond)
	}

	deadline := time.Now().Add(320 * time.Millisecond)
	buf := make([]byte, 1500)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return abort()
		}
		_ = rtpConn.SetReadDeadline(time.Now().Add(40 * time.Millisecond))
		n, peer, err := rtpConn.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		peerStr := peer.String()
		rttMs := int(time.Since(tStart).Milliseconds())
		if rttMs < 1 {
			rttMs = 1
		}
		if n >= 21 && buf[0] == 0x01 && buf[1] == 0x01 {
			cmd := binary.LittleEndian.Uint16(buf[18:20])
			if cmd == 0x0005 {
				cur := probe.EchoStats[peerStr]
				cur[0]++
				if cur[1] == 0 {
					cur[1] = rttMs
				} else {
					cur[1] = (cur[1] + rttMs) / 2
				}
				probe.EchoStats[peerStr] = cur
			}
		} else if code, retCall, token, pubIP, pubPort, ok := parseZRTPInitResponse(buf[:n]); ok {
			m.logf("ZRTP<", "from=%s res=%d call=%d token=%d pub=%s:%d", peerStr, code, retCall, token, pubIP, pubPort)
			if code == 0 {
				probe.ServerTokens[peerStr] = token
				m.mu.Lock()
				m.serverTokens[peerStr] = token
				m.mu.Unlock()
				if probe.SelectedRTP == "" {
					probe.SelectedRTP = peerStr
					probe.Token = token
					m.relayToken.Store(token)
				}
				if probe.PublicIP == "" && pubIP != "" && pubPort > 0 {
					probe.PublicIP = pubIP
					probe.PublicPort = pubPort
				}
				if m.isGroup && !m.groupFallback {
					pktPing := buildZRTPGroupPingPacket(m.fromUID32, token, uint32(m.callID), m.groupID32, m.sessID)
					_, _ = rtpConn.WriteToUDP(pktPing, peer)
					pktLay := buildZRTPGroupVideoLayersPacket(m.fromUID32, token, 1)
					_, _ = rtpConn.WriteToUDP(pktLay, peer)
					if m.partnerUID32 != 0 {
						pktSub := buildZRTPGroupSubscribeVideoPacket(m.fromUID32, token, 2, []uint32{m.partnerUID32})
						_, _ = rtpConn.WriteToUDP(pktSub, peer)
					}
				} else {
					pktPing := buildZRTPPingPacket(m.fromUID32, token, m.sessID)
					_, _ = rtpConn.WriteToUDP(pktPing, peer)
				}
			}
		}
	}
	_ = rtpConn.SetReadDeadline(time.Time{})
	return probe, nil
}

func (m *MediaCallSession) keepaliveLoop(ctx context.Context, servers []zrtpRelayServer) {
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	var seq uint32 = 20
	for {
		select {
		case <-ctx.Done():
			return
		case <-m.doneCh:
			return
		case <-ticker.C:
			if m.rtpConn == nil {
				return
			}
			curToken := m.relayToken.Load()
			if curToken == 0 {
				var pktInit []byte
				if m.isGroup && !m.groupFallback {
					pktInit = buildZRTPGroupInitPacket(m.fromUID32, uint32(m.callID), m.groupID32, 2, m.sessID)
				} else {
					pktInit = buildZRTPInitPacket(!m.isCallee, m.fromUID32, m.partnerUID32, uint32(m.callID), 2, m.sessID)
				}
				pktEcho := buildZRTPEchoPacket(seq, strconv.FormatInt(time.Now().Unix(), 10))
				seq++
				for _, srv := range servers {
					if addr, err := net.ResolveUDPAddr("udp", srv.RTP); err == nil {
						_, _ = m.rtpConn.WriteToUDP(pktInit, addr)
						_, _ = m.rtpConn.WriteToUDP(pktEcho, addr)
					}
				}
			} else {
				for _, srv := range servers {
					m.mu.Lock()
					tok := m.serverTokens[srv.RTP]
					m.mu.Unlock()
					if tok == 0 {
						tok = curToken
					}
					var pktPing []byte
					if m.isGroup && !m.groupFallback {
						pktPing = buildZRTPGroupPingPacket(m.fromUID32, tok, uint32(m.callID), m.groupID32, m.sessID)
					} else {
						pktPing = buildZRTPPingPacket(m.fromUID32, tok, m.sessID)
					}
					if addr, err := net.ResolveUDPAddr("udp", srv.RTP); err == nil {
						_, _ = m.rtpConn.WriteToUDP(pktPing, addr)
					}
				}
			}
		}
	}
}

func (m *MediaCallSession) startMediaFeeders(ctx context.Context) {
	items := m.mediaItems()
	if len(items) == 0 {
		return
	}
	if _, err := ResolveFFmpegBinary(); err != nil {
		hasAnyCache := false
		for _, it := range items {
			if (m.isVideoEnabled() && HasCachedMedia(it.video, true, m.cfg.VideoAspect)) || HasCachedMedia(it.audio, false, m.cfg.VideoAspect) {
				hasAnyCache = true
				break
			}
		}
		if !hasAnyCache {
			m.logf("FFMPEG", "ffmpeg not found in PATH or standard dirs; using synthetic H264 + Opus silence")
			return
		}
	}
	var barrier *pairBarrier
	if m.isVideoEnabled() {
		barrier = newPairBarrier(2)
	}
	run := func(play func(item mediaItem) bool, enabled func(item mediaItem) bool) {
		for {
			for i, it := range items {
				if enabled(it) {
					m.logf("PLAYLIST", "item %d/%d vid=%q aud=%q", i+1, len(items), it.video, it.audio)
					if !play(it) {
						return
					}
				}
				if barrier != nil && !barrier.wait(ctx, m.doneCh) {
					return
				}
			}
			if !m.cfg.LoopMedia {
				return
			}
		}
	}
	go run(m.playAudioItem(ctx), func(it mediaItem) bool { return it.audio != "" })
	if m.isVideoEnabled() {
		go run(m.playVideoItem(ctx), func(it mediaItem) bool { return it.video != "" })
	}
}

func (m *MediaCallSession) mediaItems() []mediaItem {
	if len(m.cfg.Playlist) > 0 {
		out := make([]mediaItem, 0, len(m.cfg.Playlist))
		for _, p := range m.cfg.Playlist {
			out = append(out, mediaItem{video: p, audio: p})
		}
		return out
	}
	it := mediaItem{video: m.cfg.VideoPath, audio: m.cfg.AudioPath}
	if it.video == "" {
		it.video = m.cfg.MediaPath
	}
	if it.audio == "" {
		it.audio = m.cfg.MediaPath
	}
	if it.video == "" && it.audio == "" {
		return nil
	}
	return []mediaItem{it}
}

func (m *MediaCallSession) stopped(ctx context.Context) bool {
	select {
	case <-m.doneCh:
		return true
	case <-ctx.Done():
		return true
	default:
		return false
	}
}

func (m *MediaCallSession) playAudioItem(ctx context.Context) func(mediaItem) bool {
	return func(it mediaItem) bool {
		if cached, err := ensureAudioCache(it.audio); err == nil {
			if m.feedOpusFromCache(ctx, cached) {
				return !m.stopped(ctx)
			}
		}
		if m.stopped(ctx) {
			return false
		}
		m.feedOpusFromFFmpeg(ctx, it.audio)
		return !m.stopped(ctx)
	}
}

func (m *MediaCallSession) playVideoItem(ctx context.Context) func(mediaItem) bool {
	return func(it mediaItem) bool {
		if cached, err := ensureVideoCache(it.video, m.cfg.VideoAspect); err == nil {
			if m.feedH264FromCache(ctx, cached) {
				return !m.stopped(ctx)
			}
		}
		if m.stopped(ctx) {
			return false
		}
		m.feedH264FromFFmpeg(ctx, it.video)
		return !m.stopped(ctx)
	}
}

func (m *MediaCallSession) feedOpusFromFFmpeg(ctx context.Context, path string) {
	ffmpegBin, err := ResolveFFmpegBinary()
	if err != nil {
		return
	}
	args := audioFFmpegArgs(path, false, "pipe:1")
	cmd := exec.CommandContext(ctx, ffmpegBin, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		return
	}
	m.mu.Lock()
	m.ffmpegProcs = append(m.ffmpegProcs, cmd)
	m.mu.Unlock()

	_ = readOggOpusPackets(stdout, func(pkt []byte) bool {
		select {
		case <-m.doneCh:
			return false
		case <-ctx.Done():
			return false
		case m.audioCh <- pkt:
			return true
		}
	})
	_ = cmd.Wait()
}

func (m *MediaCallSession) feedH264FromFFmpeg(ctx context.Context, path string) {
	ffmpegBin, err := ResolveFFmpegBinary()
	if err != nil {
		return
	}
	args := videoFFmpegArgs(path, false, "pipe:1", 480, 848)
	cmd := exec.CommandContext(ctx, ffmpegBin, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		return
	}
	m.mu.Lock()
	m.ffmpegProcs = append(m.ffmpegProcs, cmd)
	m.mu.Unlock()

	buf := make([]byte, 8192)
	var acc []byte
	for {
		n, rErr := stdout.Read(buf)
		if n > 0 {
			acc = append(acc, buf[:n]...)
			for {
				pos := findAUDDelimiter(acc, 6)
				if pos < 0 {
					break
				}
				chunk := append([]byte(nil), acc[:pos]...)
				acc = acc[pos:]
				clean := stripLeadingAUD(chunk)
				if len(clean) > 0 {
					select {
					case <-m.doneCh:
						return
					case <-ctx.Done():
						return
					case m.videoCh <- clean:
					}
				}
			}
			if len(acc) > 524288 {
				acc = acc[:0]
			}
		}
		if rErr != nil {
			break
		}
	}
	_ = cmd.Wait()
}

func sameUDPPeer(a, b *net.UDPAddr) bool {
	if a == nil || b == nil || a.Port != b.Port {
		return false
	}
	ap, bp := a.AddrPort(), b.AddrPort()
	return ap.IsValid() && bp.IsValid() && ap.Addr().Unmap() == bp.Addr().Unmap()
}

func sameUDPPeerAddrStr(peer *net.UDPAddr, addrStr string) bool {
	if peer == nil || addrStr == "" {
		return false
	}
	pp := peer.AddrPort()
	if !pp.IsValid() {
		return false
	}
	if ap, err := netip.ParseAddrPort(addrStr); err == nil {
		return pp.Port() == ap.Port() && pp.Addr().Unmap() == ap.Addr().Unmap()
	}
	if resolved, err := net.ResolveUDPAddr("udp", addrStr); err == nil {
		return sameUDPPeer(peer, resolved)
	}
	return false
}

func (m *MediaCallSession) isAuthorizedMediaPeer(peer, rtpAddr, rtcpAddr *net.UDPAddr) bool {
	if peer == nil {
		return false
	}
	if sameUDPPeer(peer, rtpAddr) || sameUDPPeer(peer, rtcpAddr) {
		return true
	}
	m.mu.Lock()
	curRTP := m.rtpIP
	curRTCP := m.rtcpIP
	var probed []string
	for addrStr := range m.serverTokens {
		probed = append(probed, addrStr)
	}
	m.mu.Unlock()
	if sameUDPPeerAddrStr(peer, curRTP) || sameUDPPeerAddrStr(peer, curRTCP) {
		return true
	}
	for _, addrStr := range probed {
		if sameUDPPeerAddrStr(peer, addrStr) {
			return true
		}
	}
	return false
}

func (m *MediaCallSession) runMediaLoop() {
	m.mediaLoopOnce.Do(func() {
		m.runMediaLoopInternal()
	})
}

func (m *MediaCallSession) runMediaLoopInternal() {
	m.mu.Lock()
	rtpAddrStr := m.rtpIP
	rtcpAddrStr := m.rtcpIP
	rtpConn := m.rtpConn
	rtcpConn := m.rtcpConn
	m.mu.Unlock()
	if rtpConn == nil {
		return
	}

	rtpAddr, err := net.ResolveUDPAddr("udp", rtpAddrStr)
	if err != nil {
		m.logf("MEDIA!", "invalid rtpAddr=%s: %v", rtpAddrStr, err)
		return
	}
	rtcpAddr, err := net.ResolveUDPAddr("udp", rtcpAddrStr)
	if err != nil {
		rtcpAddr = rtpAddr
	}
	ssrc := m.fromUID32
	if ssrc == 0 {
		ssrc = 0x5A414C4F
	}
	vidSSRC := ssrc

	var (
		audSeq        uint16
		audTS         uint32
		audPktsTx     uint32
		audOctetsTx   uint32
		vidSeq        uint16
		vidTS         uint32
		vidFrameNo    uint32
		vidGopPos     int
		vidIDRParity  uint8
		vidPktsTx     uint32
		vidOctetsTx   uint32
		negoSeq       uint32 = 1
		rxMu          sync.Mutex
		videoRxMu     sync.Mutex
		video         accessUnitReceiver
		rxAudio       rtpRxStats
		rxVideo       rtpRxStats
		peerSSRC      uint32
		audioPeerSSRC uint32
		videoPeerSSRC uint32
		lastPeerSR    uint32
		lastPeerSRAt  time.Time
		lastPLIAt     time.Time
		wantKeyframe  atomic.Bool
		startedFileV  bool
	)

	resolveMediaPeerSSRC := func() uint32 {
		rxMu.Lock()
		defer rxMu.Unlock()
		if videoPeerSSRC != 0 {
			return videoPeerSSRC
		}
		if audioPeerSSRC != 0 {
			return audioPeerSSRC
		}
		if peerSSRC != 0 {
			return peerSSRC
		}
		return m.partnerUID32
	}

	sendPLI := func(force bool) {
		if !m.isVideoSession() {
			return
		}
		mediaSSRC := resolveMediaPeerSSRC()
		if mediaSSRC == 0 {
			return
		}
		if !force && !lastPLIAt.IsZero() && time.Since(lastPLIAt) < 250*time.Millisecond {
			return
		}
		lastPLIAt = time.Now()
		tok := m.relayToken.Load()
		compound := buildReceiverReport(vidSSRC, nil)
		compound = append(compound, buildPLI(vidSSRC, mediaSSRC)...)
		m.sendRTCPPacket(0x0F, tok, compound, rtcpAddr, rtpAddr)
	}

	sendRTCPReports := func() {
		rxMu.Lock()
		var lsr, dlsr uint32
		if lastPeerSR != 0 && !lastPeerSRAt.IsZero() {
			lsr = lastPeerSR
			dlsr = uint32(time.Since(lastPeerSRAt).Seconds() * 65536.0)
		}
		tok := m.relayToken.Load()
		ntp := ntpNow()

		audReportSSRC := audioPeerSSRC
		if audReportSSRC == 0 {
			audReportSSRC = peerSSRC
		}
		vidReportSSRC := videoPeerSSRC
		if vidReportSSRC == 0 {
			vidReportSSRC = audReportSSRC
		}
		if vidReportSSRC == 0 {
			vidReportSSRC = m.partnerUID32
		}
		audBlk, _ := rxAudio.block(audReportSSRC, lsr, dlsr)
		vidBlk, _ := rxVideo.block(vidReportSSRC, lsr, dlsr)
		rxMu.Unlock()
		audSR := buildSenderReport(ssrc, ntp, audTS, audPktsTx, audOctetsTx, audBlk)
		audSR = append(audSR, buildSDESEmpty(ssrc)...)
		m.sendRTCPPacket(0x05, tok, audSR, rtcpAddr, rtpAddr)

		if m.isVideoSession() {
			sr := buildSenderReport(vidSSRC, ntp, vidTS, vidPktsTx, vidOctetsTx, vidBlk)
			sr = append(sr, buildSDESEmpty(vidSSRC)...)
			if vidReportSSRC != 0 {
				sr = append(sr, buildREMB(vidSSRC, vidReportSSRC, 1_500_000)...)
			}
			m.sendRTCPPacket(0x0F, tok, sr, rtcpAddr, rtpAddr)
			if tok != 0 {
				negoPkt := buildZRTPIncallNegotiatePacket(m.partnerUID32, tok, negoSeq)
				negoSeq++
				_, _ = rtpConn.WriteToUDP(negoPkt, rtpAddr)
			}
		}
	}

	handleIncomingUDP := func(raw []byte, peer *net.UDPAddr) {
		if len(raw) == 0 || peer == nil {
			return
		}
		if code, _, token, _, _, ok := parseZRTPInitResponse(raw); ok && code == 0 && token != 0 {
			m.mu.Lock()
			if m.serverTokens == nil {
				m.serverTokens = make(map[string]uint32)
			}
			m.serverTokens[peer.String()] = token
			m.mu.Unlock()
			if m.relayToken.Load() == 0 {
				m.relayToken.Store(token)
			}
			return
		}
		inner := unwrapZaloRelayRTP(raw)
		if len(inner) < 12 {
			return
		}
		if inner[1] >= 200 && inner[1] <= 207 {
			if !m.isAuthorizedMediaPeer(peer, rtpAddr, rtcpAddr) {
				return
			}
			m.rtcpRxPkts.Add(1)
			senderSSRC := binary.BigEndian.Uint32(inner[4:8])
			if senderSSRC != 0 {
				rxMu.Lock()
				if peerSSRC == 0 {
					peerSSRC = senderSSRC
				}
				rxMu.Unlock()
			}
			if mid, ok := srMiddleNTP(inner); ok {
				rxMu.Lock()
				lastPeerSR = mid
				lastPeerSRAt = time.Now()
				rxMu.Unlock()
			}
			if rtcpRequestsKeyframe(inner) {
				wantKeyframe.Store(true)
				m.logf("RTCP<", "PLI/FIR from %s -> keyframe requested", peer.String())
			}
			return
		}
		pt := inner[1] & 0x7F
		seq := binary.BigEndian.Uint16(inner[2:4])
		pSSRC := binary.BigEndian.Uint32(inner[8:12])
		if pt == audioPT {
			if !m.isAuthorizedMediaPeer(peer, rtpAddr, rtcpAddr) {
				return
			}
			rxMu.Lock()
			rxAudio.update(seq)
			audioPeerSSRC = pSSRC
			if peerSSRC == 0 {
				peerSSRC = pSSRC
			}
			rxMu.Unlock()
			cnt := m.audioRxPkts.Add(1)
			if m.cfg.OnOpus != nil {
				deliverMedia(inner, m.srtpCtx, nil, m.cfg.OnOpus)
			}
			if cnt == 1 || cnt%150 == 0 {
				m.logf("RTP<A", "rx=%d seq=%d ssrc=%d len=%d", cnt, seq, pSSRC, len(raw))
			}
		} else if pt == 121 || pt == 122 {
			if !m.isAuthorizedMediaPeer(peer, rtpAddr, rtcpAddr) {
				return
			}
			if m.hevcWarned.CompareAndSwap(false, true) {
				m.logf("RTP<V", "unexpected HEVC pt=%d seq=%d ssrc=%d despite supportHevcDecode=0; dropping", pt, seq, pSSRC)
			}
		} else if pt == 96 || pt == videoPT || pt == videoPTFrag || raw[0] == 0x0E {
			if !m.isAuthorizedMediaPeer(peer, rtpAddr, rtcpAddr) {
				return
			}
			rxMu.Lock()
			gap := rxVideo.update(seq)
			videoPeerSSRC = pSSRC
			peerSSRC = pSSRC
			rxMu.Unlock()
			if gap {
				m.videoGap.Store(true)
				m.notifyPLI()
			}
			cnt := m.videoRxPkts.Add(1)
			var unit []byte
			videoRxMu.Lock()
			deliverMedia(inner, m.srtpCtx, &video, func(u []byte) {
				unit = u
			})
			videoRxMu.Unlock()
			if len(unit) > 0 {
				if auHasNALType(unit, 5) || auHasNALType(unit, 7) {
					m.videoSynced.Store(true)
				}
				if m.cfg.OnH264 != nil {
					m.cfg.OnH264(unit)
				}
			}
			if cnt == 1 || cnt%75 == 0 {
				m.logf("RTP<V", "rx=%d pt=%d seq=%d ssrc=%d len=%d", cnt, pt, seq, pSSRC, len(raw))
			}
		}
	}

	readSocketLoop := func(conn *net.UDPConn) {
		buf := make([]byte, 4096)
		for {
			select {
			case <-m.doneCh:
				return
			default:
			}
			_ = conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
			n, peer, err := conn.ReadFromUDP(buf)
			if err != nil {
				continue
			}
			handleIncomingUDP(buf[:n], peer)
		}
	}

	go readSocketLoop(rtpConn)
	if rtcpConn != nil && rtcpConn != rtpConn {
		go readSocketLoop(rtcpConn)
	}

	inputAudio, inputVideo := (<-chan []byte)(m.audioCh), (<-chan []byte)(m.videoCh)
	if m.cfg.OpusInput != nil {
		inputAudio = m.cfg.OpusInput
	}
	if m.cfg.H264Input != nil {
		inputVideo = m.cfg.H264Input
		startedFileV = true
	}
	audTicker := time.NewTicker(20 * time.Millisecond)
	defer audTicker.Stop()
	vidInterval := time.Second / 24
	vidTicker := time.NewTicker(vidInterval)
	defer vidTicker.Stop()
	rtcpTicker := time.NewTicker(1 * time.Second)
	defer rtcpTicker.Stop()
	pliTicker := time.NewTicker(500 * time.Millisecond)
	defer pliTicker.Stop()

	pliCh := m.ensurePLINotify()
	m.logf("MEDIA", "started loop rtp=%s rtcp=%s video=%v videoSession=%v token=%d", rtpAddr.String(), rtcpAddr.String(), m.isVideoEnabled(), m.isVideoSession(), m.relayToken.Load())
	if m.isVideoSession() {
		sendPLI(true)
	}

	isGroupSFU := strings.HasSuffix(rtpAddrStr, ":3000") || strings.HasSuffix(rtcpAddrStr, ":3500")

	for {
		select {
		case <-m.doneCh:
			return
		case <-pliCh:
			m.videoGap.Store(false)
			sendPLI(false)
		case <-pliTicker.C:
			if m.isVideoSession() && (!m.videoSynced.Load() || m.videoGap.Swap(false)) {
				sendPLI(false)
			}
		case <-audTicker.C:
			var opusPkt []byte
			select {
			case p := <-inputAudio:
				opusPkt = p
				if len(p) == 0 || len(p) > 1275 {
					opusPkt = opusSilenceFrame
				}
			default:
				opusPkt = opusSilenceFrame
			}
			var rtpPkt []byte
			if isGroupSFU {
				ntp := ntpNow()
				rtpPkt = buildGroupAudioRTPPacket(audioPT, audSeq, audTS, ssrc, ntp, opusPkt)
				if m.srtpCtx != nil {
					m.srtpCtx.cryptRTPPacket(rtpPkt)
				}
			} else {
				rtpPkt = buildAudioRTPPacket(audioPT, audSeq, audTS, ssrc, uint16(audPktsTx+1), opusPkt)
			}
			audSeq++
			audTS += audioFrameSamples
			audPktsTx++
			audOctetsTx += uint32(len(opusPkt))
			tok := m.relayToken.Load()
			if tok != 0 {
				wire := wrapZaloRelayPacket(0x03, tok, rtpPkt)
				_, _ = rtpConn.WriteToUDP(wire, rtpAddr)
			} else {
				_, _ = rtpConn.WriteToUDP(rtpPkt, rtpAddr)
			}
			cnt := m.audioTxPkts.Add(1)
			if cnt == 10 || cnt == 30 {
				sendRTCPReports()
			}
			if cnt == 1 || cnt%250 == 0 {
				m.logf("RTP>A", "tx=%d seq=%d ts=%d len=%d", cnt, audSeq-1, audTS-audioFrameSamples, len(opusPkt))
			}

		case <-vidTicker.C:
			auBytes, epoch, enabled := m.takeVideoFrame(inputVideo)
			if !enabled {
				continue
			}
			if auBytes != nil {
				startedFileV = true
			} else {
				if startedFileV {
					continue
				}
				forceKF := vidFrameNo == 0 || vidGopPos >= len(h264PSlices) || vidFrameNo%videoIDRIntervalFrames == 0 || wantKeyframe.Swap(false)
				idrNAL := h264IDR
				if (vidIDRParity & 1) != 0 {
					idrNAL = h264IDRAlt
				}
				if forceKF {
					vidIDRParity++
					vidGopPos = 0
					auBytes = buildAnnexBAU(h264SPS, h264PPS, idrNAL)
				} else {
					pNAL := h264PSlices[vidGopPos]
					vidGopPos++
					auBytes = buildAnnexBAU(pNAL)
				}
			}
			if len(auBytes) == 0 || len(auBytes) > 1<<20 {
				continue
			}
			payloads := packetizeZaloAU(auBytes, rtpMaxPayload)
			lastIdx := len(payloads) - 1
			tok := m.relayToken.Load()
			picID := uint16(vidFrameNo + 1)
			curNTP := ntpNow()
			frameComplete := true
			for i, item := range payloads {
				var vpkt []byte
				if isGroupSFU {
					vpkt = buildGroupVideoRTPPacket(item.pt, i == lastIdx, vidSeq, vidTS, vidSSRC, picID, 0x00, curNTP, item.payload)
					if m.srtpCtx != nil {
						m.srtpCtx.cryptRTPPacket(vpkt)
					}
				} else {
					vpkt = buildRTPPacket(item.pt, i == lastIdx, vidSeq, vidTS, vidSSRC, item.payload)
				}
				vidSeq++
				if tok != 0 {
					wire := wrapZaloRelayPacket(0x0D, tok, vpkt)
					if !m.writeVideoDatagram(epoch, rtpConn, rtpAddr, wire) {
						frameComplete = false
						break
					}
				} else {
					if !m.writeVideoDatagram(epoch, rtpConn, rtpAddr, vpkt) {
						frameComplete = false
						break
					}
				}
				vidPktsTx++
				vidOctetsTx += uint32(len(item.payload))
			}
			vidFrameNo++
			vidTS += 3750
			if !frameComplete {
				continue
			}
			fcnt := m.videoTxFrms.Add(1)
			if fcnt == 1 || fcnt%48 == 0 {
				m.logf("RTP>V", "frame=%d pkts=%d frags=%d auLen=%d idr=%v", fcnt, m.videoTxPkts.Load(), len(payloads), len(auBytes), auHasIDR(auBytes))
			}

		case <-rtcpTicker.C:
			sendRTCPReports()
		}
	}
}

func (m *MediaCallSession) sendRTCPPacket(rtcpType uint8, tok uint32, pkt []byte, rtcpAddr *net.UDPAddr, rtpAddr *net.UDPAddr) {
	wire := pkt
	if tok != 0 {
		wire = wrapZaloRelayPacket(rtcpType, tok, pkt)
	}
	if m.rtpConn != nil {
		_, _ = m.rtpConn.WriteToUDP(wire, rtcpAddr)
		if !sameUDPPeer(rtpAddr, rtcpAddr) {
			_, _ = m.rtpConn.WriteToUDP(wire, rtpAddr)
		}
	}
	if m.rtcpConn != nil && m.rtcpConn != m.rtpConn && !sameUDPPeer(rtpAddr, rtcpAddr) {
		_, _ = m.rtcpConn.WriteToUDP(wire, rtcpAddr)
	}
	m.rtcpTxPkts.Add(1)
}

func wrapZaloRelayPacket(typeByte uint8, token uint32, inner []byte) []byte {
	wire := make([]byte, 5+len(inner))
	wire[0] = typeByte
	binary.LittleEndian.PutUint32(wire[1:5], token)
	copy(wire[5:], inner)
	return wire
}

func buildRTPPacket(pt uint8, marker bool, seq uint16, ts uint32, ssrc uint32, payload []byte) []byte {
	p := make([]byte, 12+len(payload))
	p[0] = 0x80
	if marker {
		p[1] = 0x80 | pt
	} else {
		p[1] = pt
	}
	binary.BigEndian.PutUint16(p[2:4], seq)
	binary.BigEndian.PutUint32(p[4:8], ts)
	binary.BigEndian.PutUint32(p[8:12], ssrc)
	copy(p[12:], payload)
	return p
}

type zaloVideoPayload struct {
	pt      uint8
	payload []byte
}

func packetizeZaloAU(au []byte, maxPayload int) []zaloVideoPayload {
	if len(au) == 0 {
		return nil
	}
	pt := uint8(videoPT)
	if auHasIDR(au) {
		pt = videoPTFrag
	}
	if len(au) <= maxPayload || maxPayload < 3 {
		return []zaloVideoPayload{{pt: pt, payload: append([]byte(nil), au...)}}
	}
	bodyMax := maxPayload - 2
	parts := (len(au) + bodyMax - 1) / bodyMax
	chunk := (len(au) + parts - 1) / parts
	n := (len(au) + chunk - 1) / chunk
	out := make([]zaloVideoPayload, 0, n)
	for i := 0; i < n; i++ {
		start := i * chunk
		end := start + chunk
		if end > len(au) {
			end = len(au)
		}
		var flags uint8
		if i == 0 {
			flags |= 0x80
		}
		if i+1 == n {
			flags |= 0x40
		}
		frag := make([]byte, 2+(end-start))
		frag[0] = zaloFragIndicator
		frag[1] = flags
		copy(frag[2:], au[start:end])
		out = append(out, zaloVideoPayload{pt: pt, payload: frag})
	}
	return out
}

func buildAnnexBAU(nals ...[]byte) []byte {
	var out []byte
	for _, n := range nals {
		out = append(out, 0x00, 0x00, 0x00, 0x01)
		out = append(out, n...)
	}
	return out
}

func auHasIDR(au []byte) bool {
	return auHasNALType(au, 5)
}

func auHasNALType(au []byte, target uint8) bool {
	for i := 0; i+3 < len(au); {
		if au[i] == 0 && au[i+1] == 0 && au[i+2] == 1 {
			if (au[i+3] & 0x1F) == target {
				return true
			}
			i += 3
		} else {
			i++
		}
	}
	return false
}

func findAUDDelimiter(buf []byte, startFrom int) int {
	if len(buf) < startFrom+6 {
		return -1
	}
	for i := startFrom; i <= len(buf)-6; i++ {
		if buf[i] == 0 && buf[i+1] == 0 && buf[i+2] == 0 && buf[i+3] == 1 && (buf[i+4]&0x1F) == 9 {
			return i
		}
	}
	return -1
}

func stripLeadingAUD(au []byte) []byte {
	if len(au) >= 6 && au[0] == 0 && au[1] == 0 && au[2] == 0 && au[3] == 1 && (au[4]&0x1F) == 9 {
		return normalizeAnnexBAU4Byte(au[6:])
	}
	return normalizeAnnexBAU4Byte(au)
}

func normalizeAnnexBAU4Byte(au []byte) []byte {
	type nalRange struct {
		s int
		e int
	}
	var ranges []nalRange
	curStart := -1
	for i := 0; i+3 <= len(au); {
		scLen := 0
		if i+4 <= len(au) && au[i] == 0 && au[i+1] == 0 && au[i+2] == 0 && au[i+3] == 1 {
			scLen = 4
		} else if au[i] == 0 && au[i+1] == 0 && au[i+2] == 1 {
			scLen = 3
		}
		if scLen > 0 {
			if curStart >= 0 && i > curStart {
				ranges = append(ranges, nalRange{s: curStart, e: i})
			}
			curStart = i + scLen
			i += scLen
		} else {
			i++
		}
	}
	if curStart >= 0 && len(au) > curStart {
		ranges = append(ranges, nalRange{s: curStart, e: len(au)})
	}
	if len(ranges) == 0 {
		return append([]byte(nil), au...)
	}
	out := make([]byte, 0, len(au)+len(ranges)*2)
	for _, r := range ranges {
		nal := au[r.s:r.e]
		if len(nal) == 0 {
			continue
		}
		nalType := nal[0] & 0x1F
		if nalType == 6 || nalType == 9 {
			continue
		}
		out = append(out, 0x00, 0x00, 0x00, 0x01)
		out = append(out, nal...)
	}
	return out
}

func readOggOpusPackets(r io.Reader, onPacket func([]byte) bool) error {
	var hdr [27]byte
	var segTable [255]byte
	var curPkt []byte
	for {
		if _, err := io.ReadFull(r, hdr[:]); err != nil {
			return err
		}
		if string(hdr[0:4]) != "OggS" {
			return errors.New("zalo: invalid ogg page sync")
		}
		nSegs := int(hdr[26])
		if nSegs > 0 {
			if _, err := io.ReadFull(r, segTable[:nSegs]); err != nil {
				return err
			}
		}
		totalBytes := 0
		for i := 0; i < nSegs; i++ {
			totalBytes += int(segTable[i])
		}
		pageData := make([]byte, totalBytes)
		if _, err := io.ReadFull(r, pageData); err != nil {
			return err
		}
		offset := 0
		for i := 0; i < nSegs; i++ {
			segLen := int(segTable[i])
			if len(curPkt)+segLen > 1<<20 {
				return errors.New("zalo: oversized Ogg packet")
			}
			curPkt = append(curPkt, pageData[offset:offset+segLen]...)
			offset += segLen
			if segLen < 255 {
				if len(curPkt) > 0 && !bytes.HasPrefix(curPkt, []byte("OpusHead")) && !bytes.HasPrefix(curPkt, []byte("OpusTags")) {
					pktCopy := append([]byte(nil), curPkt...)
					if !onPacket(pktCopy) {
						return nil
					}
				}
				curPkt = curPkt[:0]
			}
		}
	}
}

func writeZRTPCommonHeader(buf []byte, payloadType uint8, seqOrTS uint32, ssrcOrSeq uint32, fromID uint32, callOrMagic uint32, cmd uint16, subCmd uint8) {
	buf[0] = 0x01
	buf[1] = payloadType
	binary.LittleEndian.PutUint32(buf[2:6], seqOrTS)
	binary.LittleEndian.PutUint32(buf[6:10], ssrcOrSeq)
	binary.LittleEndian.PutUint32(buf[10:14], fromID)
	binary.LittleEndian.PutUint32(buf[14:18], callOrMagic)
	binary.LittleEndian.PutUint16(buf[18:20], cmd)
	buf[20] = subCmd
}

func buildZRTPGroupInitPacket(fromUID, callID, groupID uint32, subCmd uint8, sessID string) []byte {
	sessBytes := []byte(sessID)
	extra := []byte{0x00, 0x03, 0x01, 0x01}
	buf := make([]byte, 21+10+len(sessBytes)+6)
	writeZRTPCommonHeader(buf[:21], 0x7E, 0, 0, fromUID, 0, 0x000B, subCmd)
	binary.LittleEndian.PutUint32(buf[21:25], callID)
	binary.LittleEndian.PutUint32(buf[25:29], groupID)
	binary.LittleEndian.PutUint16(buf[29:31], uint16(len(sessBytes)))
	copy(buf[31:], sessBytes)
	offset := 31 + len(sessBytes)
	binary.LittleEndian.PutUint16(buf[offset:offset+2], uint16(len(extra)))
	copy(buf[offset+2:], extra)
	return buf
}

func buildZRTPGroupInitPacketV6(fromUID, callID uint32, sessID string) []byte {
	sessBytes := []byte(sessID)
	extra := []byte{0x00, 0x03, 0x01, 0x01}
	buf := make([]byte, 21+9+len(sessBytes)+6)
	writeZRTPCommonHeader(buf[:21], 0x7E, 0, 0, fromUID, 0, 0x000C, 6)
	binary.LittleEndian.PutUint32(buf[21:25], callID)
	copy(buf[25:28], []byte{0x00, 0x03, 0x00})
	binary.LittleEndian.PutUint16(buf[28:30], uint16(len(sessBytes)))
	copy(buf[30:], sessBytes)
	offset := 30 + len(sessBytes)
	binary.LittleEndian.PutUint16(buf[offset:offset+2], uint16(len(extra)))
	copy(buf[offset+2:], extra)
	return buf
}

func buildZRTPGroupPingPacket(fromUID, token, callID, groupID uint32, sessID string) []byte {
	sessBytes := []byte(sessID)
	extra := []byte{0x00, 0x03, 0x01}
	buf := make([]byte, 21+10+len(sessBytes)+5)
	writeZRTPCommonHeader(buf[:21], 0x7E, 0, 0, fromUID, token, 0x0033, 0x01)
	binary.LittleEndian.PutUint32(buf[21:25], callID)
	binary.LittleEndian.PutUint32(buf[25:29], groupID)
	binary.LittleEndian.PutUint16(buf[29:31], uint16(len(sessBytes)))
	copy(buf[31:], sessBytes)
	offset := 31 + len(sessBytes)
	binary.LittleEndian.PutUint16(buf[offset:offset+2], uint16(len(extra)))
	copy(buf[offset+2:], extra)
	return buf
}

func buildZRTPInitPacket(isCaller bool, fromUID uint32, partnerUID uint32, callID uint32, subCmd uint8, sessID string) []byte {
	cmd := uint16(0x000C)
	if isCaller {
		cmd = 0x000B
	}
	sessBytes := []byte(sessID)
	buf := make([]byte, 21+10+len(sessBytes))
	writeZRTPCommonHeader(buf[:21], 0x7E, 0, 0, fromUID, 0, cmd, subCmd)
	binary.LittleEndian.PutUint32(buf[21:25], callID)
	binary.LittleEndian.PutUint32(buf[25:29], partnerUID)
	binary.LittleEndian.PutUint16(buf[29:31], uint16(len(sessBytes)))
	copy(buf[31:], sessBytes)
	return buf
}

func buildZRTPEchoPacket(seq uint32, tsStr string) []byte {
	tsBytes := []byte(tsStr)
	buf := make([]byte, 21+2+len(tsBytes))
	writeZRTPCommonHeader(buf[:21], 0x01, 0, seq, 0x003E9765, 0x012F833C, 0x0005, 0x00)
	binary.LittleEndian.PutUint16(buf[21:23], uint16(len(tsBytes)))
	copy(buf[23:], tsBytes)
	return buf
}

func buildZRTPPingPacket(fromUID uint32, callOrToken uint32, sessID string) []byte {
	sessBytes := []byte(sessID)
	buf := make([]byte, 21+2+len(sessBytes))
	writeZRTPCommonHeader(buf[:21], 0x01, 0, 0, fromUID, callOrToken, 0x0002, 0x01)
	binary.LittleEndian.PutUint16(buf[21:23], uint16(len(sessBytes)))
	copy(buf[23:], sessBytes)
	return buf
}

func buildZRTPEndPacket(fromUID uint32, callID uint32, sessID string) []byte {
	sessBytes := []byte(sessID)
	buf := make([]byte, 21+4+len(sessBytes))
	writeZRTPCommonHeader(buf[:21], 0x01, 0, 0, fromUID, callID, 0x0020, 0x09)
	binary.LittleEndian.PutUint32(buf[21:25], uint32(len(sessBytes)))
	copy(buf[25:], sessBytes)
	return buf
}

func buildZRTPGroupEndPacket(fromUID, token, callID uint32) []byte {
	buf := make([]byte, 25)
	writeZRTPCommonHeader(buf[:21], 0x7E, 0, 0, fromUID, token, 0x0003, 0x01)
	binary.LittleEndian.PutUint32(buf[21:25], callID)
	return buf
}

func buildZRTPGroupSubscribeVideoPacket(fromUID, token, seq uint32, partnerUIDs []uint32) []byte {
	count := len(partnerUIDs)
	if count > 32 {
		count = 32
	}
	bodyLen := 1 + count*5
	buf := make([]byte, 21+2+bodyLen)
	writeZRTPCommonHeader(buf[:21], 0x01, 0, seq, fromUID, token, 0x0020, 0x0D)
	binary.LittleEndian.PutUint16(buf[21:23], uint16(bodyLen))
	buf[23] = uint8(count)
	for i := 0; i < count; i++ {
		off := 24 + i*5
		binary.LittleEndian.PutUint32(buf[off:off+4], partnerUIDs[i])
		buf[off+4] = 0
	}
	return buf
}

func buildZRTPGroupVideoLayersPacket(fromUID, token, seq uint32) []byte {
	layers := [3]struct {
		qid uint8
		br  uint32
		w   uint16
		h   uint16
	}{
		{0, 120, 160, 120},
		{3, 300, 320, 240},
		{6, 600, 640, 480},
	}
	bodyLen := 1 + len(layers)*9
	buf := make([]byte, 21+2+bodyLen)
	writeZRTPCommonHeader(buf[:21], 0x01, 0, seq, fromUID, token, 0x0020, 0x0C)
	binary.LittleEndian.PutUint16(buf[21:23], uint16(bodyLen))
	buf[23] = uint8(len(layers))
	for i, l := range layers {
		off := 24 + i*9
		buf[off] = l.qid
		binary.LittleEndian.PutUint32(buf[off+1:off+5], l.br)
		binary.LittleEndian.PutUint16(buf[off+5:off+7], l.w)
		binary.LittleEndian.PutUint16(buf[off+7:off+9], l.h)
	}
	return buf
}

func buildZRTPIncallNegotiatePacket(callID uint32, relayToken uint32, negoSeq uint32) []byte {
	body := make([]byte, 11)
	binary.BigEndian.PutUint32(body[0:4], negoSeq)
	body[4] = 2
	copy(body[5:9], []byte{0x0B, 0x02, 0xD0, 0x1E})
	copy(body[9:11], []byte{0x29, 0x01})

	pkt := make([]byte, 25+len(body))
	writeZRTPCommonHeader(pkt[:21], 0x01, negoSeq, 0, callID, relayToken, 0x0020, 0x14)
	binary.LittleEndian.PutUint32(pkt[21:25], uint32(len(body)))
	copy(pkt[25:], body)
	return pkt
}

func parseZRTPInitResponse(buf []byte) (int32, uint32, uint32, string, int, bool) {
	if len(buf) < 25 || (buf[0] != 0x01 && buf[0] != 0x02) || (buf[1] != 0x7E && buf[1] != 0x7F) {
		return 0, 0, 0, "", 0, false
	}
	cmd := binary.LittleEndian.Uint16(buf[18:20])
	if cmd != 0x000B && cmd != 0x000C {
		return 0, 0, 0, "", 0, false
	}
	res := int32(binary.LittleEndian.Uint32(buf[21:25]))
	if res != 0 || len(buf) < 33 {
		return res, 0, 0, "", 0, true
	}
	retCallID := binary.LittleEndian.Uint32(buf[25:29])
	token := binary.LittleEndian.Uint32(buf[29:33])
	var pubIP string
	var pubPort int
	if len(buf) >= 35 {
		addrLen := int(binary.LittleEndian.Uint16(buf[33:35]))
		if addrLen > 0 && len(buf) >= 35+addrLen {
			raw := strings.TrimSpace(string(buf[35 : 35+addrLen]))
			sep := strings.LastIndexByte(raw, '|')
			if sep < 0 {
				sep = strings.LastIndexByte(raw, ':')
			}
			if sep > 0 {
				if p, err := strconv.Atoi(strings.TrimSpace(raw[sep+1:])); err == nil && p > 0 {
					pubIP = strings.TrimSpace(raw[:sep])
					pubPort = p
				}
			}
		}
	}
	return res, retCallID, token, pubIP, pubPort, true
}

func unwrapZaloRelayRTP(pkt []byte) []byte {
	if len(pkt) < 12 {
		return nil
	}
	var inner []byte
	switch pkt[0] {
	case 0x04, 0x07, 0x0E:
		inner = pkt[1:]
	case 0x03, 0x05, 0x0D, 0x0F:
		if len(pkt) > 5 {
			inner = pkt[5:]
		}
	case 0x7F:
		if len(pkt) > 9 {
			cmd := binary.LittleEndian.Uint16(pkt[7:9])
			if cmd >= 6 && cmd <= 10 {
				inner = pkt[9:]
			}
		}
	case 0x02:
		if len(pkt) > 25 && binary.LittleEndian.Uint16(pkt[18:20]) == 0x0032 {
			inner = pkt[25:]
		}
	default:
		if (pkt[0] & 0xC0) == 0x80 {
			inner = pkt
		}
	}
	if len(inner) >= 12 && (inner[0]&0xC0) == 0x80 {
		return inner
	}
	return nil
}

func ntpNow() [2]uint32 {
	now := time.Now()
	secs := uint32(uint64(now.Unix()) + 2_208_988_800)
	frac := uint32((uint64(now.Nanosecond()) << 32) / 1_000_000_000)
	return [2]uint32{secs, frac}
}

func buildSenderReport(ssrc uint32, ntp [2]uint32, rtpTS uint32, packets uint32, octets uint32, block []byte) []byte {
	rc := uint8(0)
	if len(block) == 24 {
		rc = 1
	}
	words := uint16(6 + 6*uint16(rc))
	p := make([]byte, 28, 28+len(block))
	p[0] = 0x80 | rc
	p[1] = 200
	binary.BigEndian.PutUint16(p[2:4], words)
	binary.BigEndian.PutUint32(p[4:8], ssrc)
	binary.BigEndian.PutUint32(p[8:12], ntp[0])
	binary.BigEndian.PutUint32(p[12:16], ntp[1])
	binary.BigEndian.PutUint32(p[16:20], rtpTS)
	binary.BigEndian.PutUint32(p[20:24], packets)
	binary.BigEndian.PutUint32(p[24:28], octets)
	if len(block) == 24 {
		p = append(p, block...)
	}
	return p
}

func buildSDESEmpty(ssrc uint32) []byte {
	p := make([]byte, 12)
	p[0] = 0x81
	p[1] = 202
	p[2] = 0
	p[3] = 2
	binary.BigEndian.PutUint32(p[4:8], ssrc)
	return p
}

func buildReceiverReport(ssrc uint32, block []byte) []byte {
	rc := uint8(0)
	if len(block) == 24 {
		rc = 1
	}
	words := uint16(1 + 6*uint16(rc))
	p := make([]byte, 8, 8+len(block))
	p[0] = 0x80 | rc
	p[1] = 201
	binary.BigEndian.PutUint16(p[2:4], words)
	binary.BigEndian.PutUint32(p[4:8], ssrc)
	if len(block) == 24 {
		p = append(p, block...)
	}
	return p
}

func buildPLI(senderSSRC uint32, mediaSSRC uint32) []byte {
	p := make([]byte, 12)
	p[0] = 0x81 // V=2, P=0, FMT=1 (PLI)
	p[1] = 206  // PT=206 (PSFB)
	binary.BigEndian.PutUint16(p[2:4], 2)
	binary.BigEndian.PutUint32(p[4:8], senderSSRC)
	binary.BigEndian.PutUint32(p[8:12], mediaSSRC)
	return p
}

func buildREMB(senderSSRC uint32, mediaSSRC uint32, bitrateBps uint32) []byte {
	var exp uint8
	mantissa := bitrateBps
	for mantissa > 0x3FFFF && exp < 63 {
		mantissa >>= 1
		exp++
	}
	p := make([]byte, 24)
	p[0] = 0x8F
	p[1] = 206
	p[2] = 0
	p[3] = 5
	binary.BigEndian.PutUint32(p[4:8], senderSSRC)
	copy(p[12:16], []byte("REMB"))
	p[16] = 1
	p[17] = (exp << 2) | uint8((mantissa>>16)&0x03)
	binary.BigEndian.PutUint16(p[18:20], uint16(mantissa))
	binary.BigEndian.PutUint32(p[20:24], mediaSSRC)
	return p
}

func srMiddleNTP(rtcp []byte) (uint32, bool) {
	for i := 0; i+4 <= len(rtcp); {
		if (rtcp[i] & 0xC0) != 0x80 {
			return 0, false
		}
		words := int(binary.BigEndian.Uint16(rtcp[i+2 : i+4]))
		if rtcp[i+1] == 200 && i+14 <= len(rtcp) {
			return binary.BigEndian.Uint32(rtcp[i+10 : i+14]), true
		}
		i += (words + 1) * 4
	}
	return 0, false
}

func rtcpRequestsKeyframe(rtcp []byte) bool {
	for i := 0; i+4 <= len(rtcp); {
		if (rtcp[i] & 0xC0) != 0x80 {
			return false
		}
		fmtCode := rtcp[i] & 0x1F
		pt := rtcp[i+1]
		words := int(binary.BigEndian.Uint16(rtcp[i+2 : i+4]))
		if pt == 206 && (fmtCode == 1 || fmtCode == 4) {
			return true
		}
		i += (words + 1) * 4
	}
	return false
}

func collectRelayServers(payload map[string]any) []zrtpRelayServer {
	var out []zrtpRelayServer
	servers, _ := payload["servers"].([]any)
	if len(servers) == 0 {
		if cs, ok := payload["callSetting"].(map[string]any); ok {
			servers, _ = cs["servers"].([]any)
		}
	}
	for _, rawSrv := range servers {
		srv, ok := rawSrv.(map[string]any)
		if !ok {
			continue
		}
		rtp := mapStr(srv, "rtpaddr", "rtp")
		rtcp := mapStr(srv, "rtcpaddr", "rtcp")
		if rtcp == "" {
			rtcp = rtp
		}
		if rtp == "" {
			continue
		}
		dup := false
		for _, ex := range out {
			if ex.RTP == rtp {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, zrtpRelayServer{
				RTP:      rtp,
				RTCP:     rtcp,
				RTPIPv6:  mapStr(srv, "rtpIPv6"),
				RTCPIPv6: mapStr(srv, "rtcpIPv6"),
				TPType:   mapInt(srv, "tpType"),
			})
		}
	}
	if len(out) == 0 {
		topRTP := mapStr(payload, "rtpIP", "rtpAddress", "rtpSerIp")
		topRTCP := mapStr(payload, "rtcpIP", "rtcpAddress")
		if topRTCP == "" {
			topRTCP = topRTP
		}
		if topRTP != "" {
			out = append(out, zrtpRelayServer{RTP: topRTP, RTCP: topRTCP})
		}
	}
	return out
}

func buildPureGoInviteFields(resp401 map[string]any, isVideo bool, probe *zrtpProbeResult) (string, string, string, string, string) {
	servers := collectRelayServers(resp401)
	var chosen zrtpRelayServer
	if len(servers) > 0 {
		chosen = servers[0]
		if probe != nil && probe.SelectedRTP != "" {
			for _, s := range servers {
				if s.RTP == probe.SelectedRTP {
					chosen = s
					break
				}
			}
		}
	}
	rtpIP := chosen.RTP
	if rtpIP == "" && probe != nil {
		rtpIP = probe.SelectedRTP
	}
	if rtpIP == "" {
		rtpIP = mapStr(resp401, "rtpIP", "rtpSerIp", "rtpAddress")
	}
	rtcpIP := chosen.RTCP
	if rtcpIP == "" {
		rtcpIP = mapStr(resp401, "rtcpIP", "rtcpAddress")
	}
	if rtcpIP == "" {
		rtcpIP = rtpIP
	}
	sessID := mapStr(resp401, "sessId", "session")
	if sessID == "" {
		if cs, ok := resp401["callSetting"].(map[string]any); ok {
			sessID = mapStr(cs, "session", "sessId")
		}
	}

	localPort := 60020
	if probe != nil && probe.LocalPort > 0 {
		localPort = probe.LocalPort
	}
	localIP := detectLocalIPv4()
	p2pEntries := []map[string]any{
		{
			"ip":   localIP,
			"port": localPort,
			"type": 0,
		},
	}
	if probe != nil && probe.PublicIP != "" && probe.PublicPort > 0 && probe.PublicIP != localIP {
		p2pEntries = append(p2pEntries, map[string]any{
			"ip":   probe.PublicIP,
			"port": probe.PublicPort,
			"type": 1,
		})
	}

	serverResult := make([]map[string]any, 0, len(servers))
	serverAddr := make([]map[string]any, 0, len(servers))
	for _, srv := range servers {
		recv := 14
		rtt := 25
		if probe != nil {
			if st, ok := probe.EchoStats[srv.RTP]; ok && st[0] > 0 {
				recv = st[0]
				rtt = st[1]
			}
		}
		serverResult = append(serverResult, map[string]any{
			"recv":     recv,
			"rtcp":     srv.RTCP,
			"rtcpIPv6": srv.RTCPIPv6,
			"rtp":      srv.RTP,
			"rtpIPv6":  srv.RTPIPv6,
			"rtt":      rtt,
			"spTcp":    1,
			"tpType":   srv.TPType,
		})
		serverAddr = append(serverAddr, map[string]any{
			"rtcp":     srv.RTCP,
			"rtcpIPv6": srv.RTCPIPv6,
			"rtp":      srv.RTP,
			"rtpIPv6":  srv.RTPIPv6,
			"tpType":   srv.TPType,
		})
	}
	if len(serverAddr) == 0 && rtpIP != "" {
		serverAddr = append(serverAddr, map[string]any{
			"rtcp":     rtcpIP,
			"rtcpIPv6": "",
			"rtp":      rtpIP,
			"rtpIPv6":  "",
			"tpType":   0,
		})
	}

	callTypeVal := 0
	if isVideo {
		callTypeVal = 1
	}
	extendObj := map[string]any{
		"callType":          callTypeVal,
		"fecTP":             0,
		"gccAudio":          1,
		"gccEarlyCall":      0,
		"gccMode":           1,
		"gccSVLR":           1,
		"maxFT":             60,
		"newZrtc":           1,
		"numServers":        len(serverResult),
		"p2p":               p2pEntries,
		"packetMode":        2,
		"platform":          2,
		"sP2P":              0,
		"serverAddr":        serverAddr,
		"serverResult":      serverResult,
		"spTcp":             1,
		"srtcp":             0,
		"srtpMode":          0,
		"supportCallBusy":   1,
		"supportHevcDecode": 0,
		"tpType":            0,
		"video": map[string]any{
			"codec": []map[string]any{
				{
					"name":    "h264",
					"payload": 97,
				},
			},
		},
	}
	extBytes, _ := json.Marshal(extendObj)
	codecStr := "[{\"dynamicFptime\":0,\"frmPtime\":20,\"name\":\"opus/16000/1\",\"payload\":112}]\n"
	extendStr := string(extBytes) + "\n"
	return rtpIP, rtcpIP, sessID, codecStr, extendStr
}

func detectLocalIPv4() string {
	conn, err := net.Dial("udp4", "8.8.8.8:80")
	if err == nil {
		defer conn.Close()
		if ua, ok := conn.LocalAddr().(*net.UDPAddr); ok && ua.IP != nil {
			return ua.IP.String()
		}
	}
	return "127.0.0.1"
}

func generateCallSession() string {
	b := make([]byte, 115)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func uidStrToU32(uid string) uint32 {
	u, err := strconv.ParseUint(strings.TrimSpace(uid), 10, 64)
	if err != nil {
		return 0
	}
	return uint32(u)
}

func resolveFromUID32(c *Client, resp401 map[string]any) uint32 {
	if v := mapUint32(resp401, "fromId", "callerId"); v != 0 {
		return v
	}
	if c != nil && c.jar != nil {
		sek := c.jar.ZPWSek()
		parts := strings.Split(sek, ".")
		if len(parts) >= 2 {
			if u, err := strconv.ParseUint(parts[1], 10, 32); err == nil && u > 0 {
				return uint32(u)
			}
		}
	}
	return uidStrToU32(c.SelfID().String())
}

func resolvePartnerUID32(calleeID string, resp401 map[string]any) uint32 {
	if v := mapUint32(resp401, "toId", "calleeId"); v != 0 {
		return v
	}
	return uidStrToU32(calleeID)
}

func unwrapCallDataMap(raw json.RawMessage) map[string]any {
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			_ = json.Unmarshal([]byte(strings.TrimSpace(s)), &m)
		}
	}
	if m == nil {
		return map[string]any{}
	}
	out := m
	if inner, ok := m["data"].(map[string]any); ok {
		out = inner
	} else if innerStr, ok := m["data"].(string); ok && strings.HasPrefix(strings.TrimSpace(innerStr), "{") {
		var inner map[string]any
		if json.Unmarshal([]byte(strings.TrimSpace(innerStr)), &inner) == nil {
			out = inner
		}
	}
	if pStr, ok := out["params"].(string); ok && strings.HasPrefix(strings.TrimSpace(pStr), "{") {
		var pObj map[string]any
		if json.Unmarshal([]byte(strings.TrimSpace(pStr)), &pObj) == nil {
			for k, v := range pObj {
				if _, exists := out[k]; !exists {
					out[k] = v
				}
			}
		}
	}
	return out
}

func parseSignalMediaParams(dataMap map[string]any) map[string]any {
	raw, ok := dataMap["params"].(string)
	if !ok {
		return nil
	}
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "{") {
		return nil
	}
	var out map[string]any
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func mapStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		switch v := m[k].(type) {
		case string:
			if strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		case float64:
			return strconv.FormatInt(int64(v), 10)
		case json.Number:
			return v.String()
		}
	}
	return ""
}

func mapInt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		switch v := m[k].(type) {
		case float64:
			return int(v)
		case int:
			return v
		case int64:
			return int(v)
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				return n
			}
		}
	}
	return 0
}

func mapUint32(m map[string]any, keys ...string) uint32 {
	for _, k := range keys {
		switch v := m[k].(type) {
		case float64:
			if v > 0 {
				return uint32(uint64(v))
			}
		case string:
			if u, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64); err == nil && u > 0 {
				return uint32(u)
			}
		}
	}
	return 0
}

func buildAudioRTPPacket(pt uint8, seq uint16, ts uint32, ssrc uint32, counter uint16, payload []byte) []byte {
	p := make([]byte, 20+len(payload))
	p[0] = 0x90
	p[1] = pt
	if seq == 0 {
		p[1] |= 0x80
	}
	binary.BigEndian.PutUint16(p[2:4], seq)
	binary.BigEndian.PutUint32(p[4:8], ts)
	binary.BigEndian.PutUint32(p[8:12], ssrc)
	p[12] = 0xBE
	p[13] = 0xDE
	p[14] = 0x00
	p[15] = 0x01
	p[16] = 0x51
	binary.BigEndian.PutUint16(p[17:19], counter)
	p[19] = 0x00
	copy(p[20:], payload)
	return p
}

type srtpContext struct {
	sessionKey  [16]byte
	sessionSalt [14]byte
	noSeq       bool
}

func newSrtpContext(keyStr string, noSeq bool) *srtpContext {
	raw := []byte(keyStr)
	if len(raw) < 30 {
		return nil
	}
	masterKey := raw[0:16]
	masterSalt := raw[16:30]
	c, err := aes.NewCipher(masterKey)
	if err != nil {
		return nil
	}

	var iv0 [16]byte
	copy(iv0[0:14], masterSalt)
	iv0[7] ^= 0x00
	var sessionKey [16]byte
	c.Encrypt(sessionKey[:], iv0[:])

	var iv2 [16]byte
	copy(iv2[0:14], masterSalt)
	iv2[7] ^= 0x02
	var blk2 [16]byte
	c.Encrypt(blk2[:], iv2[:])
	var sessionSalt [14]byte
	copy(sessionSalt[:], blk2[0:14])

	return &srtpContext{
		sessionKey:  sessionKey,
		sessionSalt: sessionSalt,
		noSeq:       noSeq,
	}
}

func rtpPayloadOffset(rtp []byte) int {
	if len(rtp) < 12 || (rtp[0]&0xC0) != 0x80 {
		return -1
	}
	cc := int(rtp[0] & 0x0F)
	hasExt := (rtp[0] & 0x10) != 0
	offset := 12 + cc*4
	if hasExt {
		if len(rtp) < offset+4 {
			return -1
		}
		extWords := int(binary.BigEndian.Uint16(rtp[offset+2 : offset+4]))
		offset += 4 + extWords*4
	}
	if offset <= len(rtp) {
		return offset
	}
	return -1
}

func (s *srtpContext) cryptRTPPacket(rtp []byte) {
	offset := rtpPayloadOffset(rtp)
	if offset < 0 || offset >= len(rtp) {
		return
	}
	var baseIV [16]byte
	copy(baseIV[0:14], s.sessionSalt[:])
	baseIV[4] ^= rtp[8]
	baseIV[5] ^= rtp[9]
	baseIV[6] ^= rtp[10]
	baseIV[7] ^= rtp[11]
	if !s.noSeq {
		baseIV[12] ^= rtp[2]
		baseIV[13] ^= rtp[3]
	}
	c, err := aes.NewCipher(s.sessionKey[:])
	if err != nil {
		return
	}
	payload := rtp[offset:]
	for blkIdx := 0; blkIdx*16 < len(payload); blkIdx++ {
		start := blkIdx * 16
		end := start + 16
		if end > len(payload) {
			end = len(payload)
		}
		iv := baseIV
		ctr := uint16(blkIdx)
		iv[14] = byte(ctr >> 8)
		iv[15] = byte(ctr)
		var ks [16]byte
		c.Encrypt(ks[:], iv[:])
		for j := 0; j < end-start; j++ {
			payload[start+j] ^= ks[j]
		}
	}
}

func buildGroupAudioRTPPacket(pt uint8, seq uint16, ts uint32, ssrc uint32, ntp [2]uint32, payload []byte) []byte {
	p := make([]byte, 28+len(payload))
	p[0] = 0x90 // V=2, P=0, X=1, CC=0
	p[1] = pt
	binary.BigEndian.PutUint16(p[2:4], seq)
	binary.BigEndian.PutUint32(p[4:8], ts)
	binary.BigEndian.PutUint32(p[8:12], ssrc)
	copy(p[12:16], []byte{0xBE, 0xDE, 0x00, 0x03})
	copy(p[16:18], []byte{0x20, 0x4A}) // ID=2 (audio level), len=1
	p[18] = 0xD6                       // ID=13 (Zalo NTP timestamp), len=7
	secBE := make([]byte, 4)
	binary.BigEndian.PutUint32(secBE, ntp[0])
	copy(p[19:22], secBE[1:4])
	binary.BigEndian.PutUint32(p[22:26], ntp[1])
	p[26] = 0x00
	p[27] = 0x00
	copy(p[28:], payload)
	return p
}

func buildGroupVideoRTPPacket(pt uint8, marker bool, seq uint16, ts uint32, ssrc uint32, picID uint16, layerByte uint8, ntp [2]uint32, payload []byte) []byte {
	p := make([]byte, 36+len(payload))
	p[0] = 0x90 // V=2, P=0, X=1, CC=0
	if marker {
		p[1] = 0x80 | pt
	} else {
		p[1] = pt
	}
	binary.BigEndian.PutUint16(p[2:4], seq)
	binary.BigEndian.PutUint32(p[4:8], ts)
	binary.BigEndian.PutUint32(p[8:12], ssrc)
	copy(p[12:16], []byte{0xBE, 0xDE, 0x00, 0x05})
	absSend24 := make([]byte, 4)
	binary.BigEndian.PutUint32(absSend24, (ts/3)&0x00FFFFFF)
	p[16] = 0x32
	copy(p[17:20], absSend24[1:4])
	twcc := seq + 1
	p[20] = 0x51
	p[21] = byte(twcc >> 8)
	p[22] = byte(twcc)
	p[23] = 0xC2
	p[24] = layerByte
	binary.BigEndian.PutUint16(p[25:27], picID)
	p[27] = 0xD6
	secBE := make([]byte, 4)
	binary.BigEndian.PutUint32(secBE, ntp[0])
	copy(p[28:31], secBE[1:4])
	binary.BigEndian.PutUint32(p[31:35], ntp[1])
	p[35] = 0x00
	copy(p[36:], payload)
	return p
}
