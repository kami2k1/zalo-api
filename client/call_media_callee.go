package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/model"
)

type IncomingCall struct {
	CallID       int
	CallerID     model.ID
	CallerU32    uint32
	SelfU32      uint32
	IsVideo      bool
	IsGroup      bool
	Session      string
	Servers      []zrtpRelayServer
	Data         map[string]any
	RingRingSent bool
}

// NotifyIncomingRinging sends command 407 (/api/voicecall/ringring) when an
// incoming 1-1 call begins ringing so the remote caller transitions from
// "Đang kết nối..." to "Đang đổ chuông...". It is idempotent per callID and
// prevents AcceptMediaCall from sending a duplicate 407.
func (s *CallService) NotifyIncomingRinging(ctx context.Context, ic *IncomingCall) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: call service is unavailable")
	}
	if ic == nil || ic.CallID <= 0 || ic.CallerID.IsEmpty() {
		return errors.New("zalo: incoming call details are required")
	}
	if ic.IsGroup {
		return nil
	}
	if ic.RingRingSent || s.wasRingRingSent(ic.CallID) {
		ic.RingRingSent = true
		return nil
	}
	if _, err := s.SendRingRing(ctx, map[string]any{
		"callerId": ic.CallerID.String(),
		"callId":   ic.CallID,
		"status":   0,
		"imei":     identityIMEI(s.client),
	}); err != nil {
		return fmt.Errorf("zalo: ringring (407) failed: %w", err)
	}
	ic.RingRingSent = true
	return nil
}

func ParseIncomingCall(sig event.CallSignal) (*IncomingCall, error) {
	if sig.Action != "request" && sig.Action != "group_request" {
		return nil, errors.New("zalo: not an incoming call request")
	}
	var data map[string]any
	if len(sig.Data) == 0 || json.Unmarshal(sig.Data, &data) != nil {
		return nil, errors.New("zalo: invalid call request data")
	}
	ic := &IncomingCall{Data: data, IsGroup: sig.Action == "group_request"}
	ic.CallID = mapInt(data, "callId", "id")
	if ic.CallID <= 0 {
		return nil, errors.New("zalo: call request has no callId")
	}
	ic.CallerID = model.ID(mapStr(data, "uidN"))
	ic.CallerU32 = mapUint32(data, "uidFrom", "fromId")
	ic.SelfU32 = mapUint32(data, "uidTo", "toId")
	ic.Session = mapStr(data, "session", "sessId")
	if ic.CallerID.IsEmpty() {
		return nil, errors.New("zalo: call request has no uidN")
	}
	if ts := int64(mapInt(data, "ts")); ts > 0 {
		if ts < 1_000_000_000_000 {
			ts *= 1000
		}
		if time.Since(time.UnixMilli(ts)) > 60*time.Second {
			return nil, errors.New("zalo: call request too old")
		}
	}
	flat := strings.ReplaceAll(string(sig.Data), `\`, "")
	ic.IsVideo = strings.Contains(flat, `"callType":1`) || strings.Contains(flat, `"video":{`) || strings.Contains(flat, `"call_type":3`)
	ic.Servers = collectRelayServers(data)
	if pm := parseSignalMediaParams(data); pm != nil {
		for _, srv := range collectRelayServers(pm) {
			dup := false
			for _, ex := range ic.Servers {
				if ex.RTP == srv.RTP {
					dup = true
					break
				}
			}
			if !dup {
				ic.Servers = append(ic.Servers, srv)
			}
		}
	}
	return ic, nil
}

func (s *CallService) AcceptMediaCall(ctx context.Context, ic *IncomingCall, cfg MediaCallConfig) (*MediaCallSession, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: call service is unavailable")
	}
	if ic == nil || ic.IsGroup {
		return nil, errors.New("zalo: only 1-1 incoming calls are supported")
	}
	if len(ic.Servers) == 0 {
		return nil, errors.New("zalo: call request has no relay servers")
	}
	cfg.CalleeID = ic.CallerID
	if ic.IsVideo {
		cfg.IsVideo = true
	}
	WarmMediaCache(cfg)

	selfU32 := ic.SelfU32
	if selfU32 == 0 {
		selfU32 = resolveFromUID32(s.client, nil)
	}
	sessID := ic.Session
	if sessID == "" {
		sessID = generateCallSession()
	}
	sess := &MediaCallSession{
		client:       s.client,
		callCtx:      ctx,
		cfg:          cfg,
		callID:       ic.CallID,
		fromUID32:    selfU32,
		partnerUID32: ic.CallerU32,
		sessID:       sessID,
		isCallee:     true,
		serverTokens: make(map[string]uint32),
		audioCh:      make(chan []byte, 64),
		videoCh:      make(chan []byte, 48),
		ringCh:       make(chan struct{}),
		answerCh:     make(chan struct{}),
		doneCh:       make(chan struct{}),
		pliNotify:    make(chan struct{}, 1),
	}
	sess.videoEnabled.Store(cfg.IsVideo && !cfg.StartCameraPaused)
	if cfg.IsVideo && cfg.StartCameraPaused {
		sess.videoOverride.Store(true)
	}
	sess.logf("IN", "callId=%d caller=%s from32=%d self32=%d video=%v camPaused=%v servers=%d", ic.CallID, ic.CallerID, ic.CallerU32, selfU32, ic.IsVideo, cfg.StartCameraPaused, len(ic.Servers))

	sess.unsubSignal = s.client.Handle.OnCallSignal(func(evCtx context.Context, sig event.CallSignal) {
		sess.handleCallSignal(evCtx, sig)
	})

	imei := identityIMEI(s.client)
	if !ic.RingRingSent && !s.wasRingRingSent(ic.CallID) {
		if err := s.NotifyIncomingRinging(ctx, ic); err != nil {
			_ = sess.Close()
			return nil, err
		}
		sess.logf("407", "ringring sent")
	} else {
		ic.RingRingSent = true
		sess.logf("407", "ringring already sent on ringing")
	}

	srvList := make([]any, 0, len(ic.Servers))
	for _, srv := range ic.Servers {
		srvList = append(srvList, map[string]any{"rtp": srv.RTP, "rtcp": srv.RTCP, "rtpIPv6": srv.RTPIPv6, "rtcpIPv6": srv.RTCPIPv6, "tpType": srv.TPType})
	}
	synth := map[string]any{"servers": srvList, "session": sessID}

	probe, err := sess.startZRTPRelayProbe(ctx, synth)
	if err != nil {
		_ = sess.Close()
		return nil, err
	}
	sess.logf("ZRTP", "localPort=%d token=%d selected=%s public=%s:%d", probe.LocalPort, probe.Token, probe.SelectedRTP, probe.PublicIP, probe.PublicPort)

	rtpIP, rtcpIP, _, codecStr, extendStr := buildPureGoInviteFields(synth, ic.IsVideo, probe)
	var ext map[string]any
	if json.Unmarshal([]byte(strings.TrimSpace(extendStr)), &ext) == nil {
		delete(ext, "serverResult")
		ext["numServers"] = 0
		if b, err := json.Marshal(ext); err == nil {
			extendStr = string(b) + "\n"
		}
	}
	sess.rtpIP = rtpIP
	sess.rtcpIP = rtcpIP

	if _, err := s.Answer(ctx, map[string]any{
		"callerId":    ic.CallerID.String(),
		"callId":      ic.CallID,
		"status":      0,
		"codec":       codecStr,
		"rtcpAddress": rtcpIP,
		"rtpAddress":  rtpIP,
		"session_id":  sessID,
		"extendData":  extendStr,
		"imei":        imei,
		"subCommand":  3,
	}); err != nil {
		_ = sess.Close()
		return nil, fmt.Errorf("zalo: answer (402) failed: %w", err)
	}
	sess.logf("402", "answered rtp=%s rtcp=%s", rtpIP, rtcpIP)

	sess.connected.Store(true)
	sess.startedAt = time.Now()
	go sess.keepaliveLoop(ctx, ic.Servers)
	sess.answerOnce.Do(func() {
		close(sess.answerCh)
		if cfg.OnAnswered != nil {
			go cfg.OnAnswered(ic.CallID)
		}
	})
	if !sess.stopped(ctx) {
		sess.startMediaFeeders(ctx)
		go sess.runMediaLoop()
	}
	go func() {
		if !cfg.ExternalMediaState && sess.isVideoSession() {
			time.Sleep(250 * time.Millisecond)
			if sess.stopped(ctx) {
				return
			}
			isOnCam := 0
			if sess.isVideoEnabled() {
				isOnCam = 1
			}
			gctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			_, _ = s.GetInfo(gctx, map[string]any{
				"calleeId": ic.CallerID.String(),
				"callId":   ic.CallID,
				"isOnCam":  isOnCam,
				"isOnMic":  0,
				"data":     "",
			})
		}
	}()
	return sess, nil
}

type AutoAnswerOptions struct {
	Config    func(ic *IncomingCall) MediaCallConfig
	Authorize func(ic *IncomingCall) bool
	OnSession func(ic *IncomingCall, sess *MediaCallSession)
	OnError   func(ic *IncomingCall, err error)
	MaxCalls  int
}

func (s *CallService) AutoAnswerMediaCalls(ctx context.Context, opts AutoAnswerOptions) func() {
	var (
		mu     sync.Mutex
		seen   = make(map[int]time.Time)
		active int
	)
	return s.client.Handle.OnCallSignal(func(_ context.Context, sig event.CallSignal) {
		if sig.Action != "request" {
			return
		}
		ic, err := ParseIncomingCall(sig)
		if err != nil || len(ic.Servers) == 0 {
			return
		}
		if opts.Authorize != nil && !opts.Authorize(ic) {
			return
		}
		mu.Lock()

		now := time.Now()
		for id, t := range seen {
			if now.Sub(t) > 10*time.Minute {
				delete(seen, id)
			}
		}
		if _, dup := seen[ic.CallID]; dup || (opts.MaxCalls > 0 && active >= opts.MaxCalls) {
			mu.Unlock()
			return
		}
		seen[ic.CallID] = now
		active++
		mu.Unlock()

		go func() {
			defer func() {
				mu.Lock()
				active--
				mu.Unlock()
			}()
			var cfg MediaCallConfig
			if opts.Config != nil {
				cfg = opts.Config(ic)
			}
			sess, err := s.AcceptMediaCall(ctx, ic, cfg)
			if err != nil {
				if opts.OnError != nil {
					opts.OnError(ic, err)
				}
				return
			}
			if opts.OnSession != nil {
				opts.OnSession(ic, sess)
			}
			select {
			case <-sess.Done():
			case <-ctx.Done():
			case <-time.After(30 * time.Minute):
			}
			_ = sess.Close()
		}()
	})
}
