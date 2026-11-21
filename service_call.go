package zalo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

const (
	CallTypeVoice      = 1
	CallTypeVideo      = 3
	CallTypeGroupVoice = 5
	CallTypeGroupVideo = 6
)

type CallServerInfo struct {
	CallID      int             `json:"callId"`
	Session     string          `json:"session"`
	RTPAddress  string          `json:"rtpAddress"`
	RTCPAddress string          `json:"rtcpAddress"`
	Codec       string          `json:"codec"`
	ExtendData  string          `json:"extendData"`
	Raw         json.RawMessage `json:"raw"`
}

type CallService struct {
	client *Client
}

func (s *CallService) RequestCall(ctx context.Context, calleeID model.ID, callType int, callID int) (*CallServerInfo, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: call service is unavailable")
	}
	if calleeID.IsEmpty() {
		return nil, errors.New("zalo: callee ID is required")
	}
	if callType == 0 {
		callType = CallTypeVoice
	}
	if callID <= 0 {
		callID = int(time.Now().Unix() & 0x7fffffff)
	}
	payload := map[string]any{
		"calleeId":    calleeID.String(),
		"callId":      callID,
		"codec":       "[]",
		"typeRequest": callType,
		"imei":        identityIMEI(s.client),
	}
	raw, err := s.GetServerInfo(ctx, payload)
	if err != nil {
		return nil, err
	}
	info := &CallServerInfo{
		CallID: callID,
		Codec:  "[{\"dynamicFptime\":1,\"fptime\":20,\"name\":\"opus\",\"payload\":112}]\n",
		Raw:    append(json.RawMessage(nil), raw...),
	}
	var parsed map[string]any
	if json.Unmarshal(raw, &parsed) == nil {
		if inner, ok := parsed["data"].(map[string]any); ok {
			parsed = inner
		}
		if v := fieldString(raw, "sessId", "session", "session_id", "sessionId"); v != "" {
			info.Session = v
		}
		if v := fieldString(raw, "rtpAddress", "rtpIP", "rtpIp", "rtp"); v != "" {
			info.RTPAddress = v
		}
		if v := fieldString(raw, "rtcpAddress", "rtcpIP", "rtcpIp", "rtcp"); v != "" {
			info.RTCPAddress = v
		}
		if servers, ok := parsed["servers"].([]any); ok && len(servers) > 0 {
			if srv, ok := servers[0].(map[string]any); ok {
				if info.RTPAddress == "" {
					if v, ok := srv["rtp"].(string); ok && v != "" {
						info.RTPAddress = v
					} else if v, ok := srv["rtpIP"].(string); ok && v != "" {
						info.RTPAddress = v
					} else if v, ok := srv["ip"].(string); ok && v != "" {
						info.RTPAddress = v
					}
				}
				if info.RTCPAddress == "" {
					if v, ok := srv["rtcp"].(string); ok && v != "" {
						info.RTCPAddress = v
					} else if v, ok := srv["rtcpIP"].(string); ok && v != "" {
						info.RTCPAddress = v
					}
				}
			}
		}
		if info.RTCPAddress == "" && info.RTPAddress != "" {
			info.RTCPAddress = info.RTPAddress
		}
	}
	return info, nil
}

func (s *CallService) RingCall(ctx context.Context, calleeID model.ID, callType int, info *CallServerInfo) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: call service is unavailable")
	}
	if calleeID.IsEmpty() || info == nil {
		return nil, errors.New("zalo: callee ID and call server info are required")
	}
	codec := info.Codec
	if codec == "" {
		codec = "[{\"dynamicFptime\":1,\"fptime\":20,\"name\":\"opus\",\"payload\":112}]\n"
	}
	payload := map[string]any{
		"calleeId":    calleeID.String(),
		"rtcpAddress": info.RTCPAddress,
		"rtpAddress":  info.RTPAddress,
		"codec":       codec,
		"session":     info.Session,
		"callId":      info.CallID,
		"imei":        identityIMEI(s.client),
	}
	if callType == CallTypeVideo || info.ExtendData != "" {
		ext := info.ExtendData
		if ext == "" {
			ext = `{"video":{"codec":"vp8","width":640,"height":480,"fps":15}}`
		}
		payload["extendData"] = ext
		payload["subCommand"] = 3
	}
	return s.SendRequest(ctx, payload)
}

func (s *CallService) CancelCall(ctx context.Context, calleeID model.ID, callID int, callType int) (json.RawMessage, error) {
	if callType == 0 {
		callType = CallTypeVoice
	}
	payload := map[string]any{
		"callerId": calleeID.String(),
		"callId":   callID,
		"callType": callType,
		"status":   0,
		"imei":     identityIMEI(s.client),
	}
	return s.SendReply(ctx, payload)
}

func (s *CallService) EndCall(ctx context.Context, calleeID model.ID, callID int) (json.RawMessage, error) {
	payload := map[string]any{
		"uidTo":  calleeID.String(),
		"callId": callID,
		"status": 3,
		"imei":   identityIMEI(s.client),
	}
	return s.SendFinish(ctx, payload)
}

func (s *CallService) DispatchNativeSignal(ctx context.Context, command int, rawData json.RawMessage) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: call service is unavailable")
	}
	var m map[string]any
	if len(rawData) > 0 {
		_ = json.Unmarshal(rawData, &m)
	}
	if m == nil {
		m = map[string]any{}
	}
	imei := identityIMEI(s.client)
	var raw json.RawMessage
	var err error
	switch command {
	case 401:
		codec := m["codec"]
		if codec == nil {
			codec = "[]"
		}
		raw, err = s.GetServerInfo(ctx, map[string]any{
			"calleeId":    m["calleeId"],
			"callId":      m["callId"],
			"codec":       codec,
			"typeRequest": m["type"],
			"imei":        imei,
		})
	case 416:
		payload := map[string]any{
			"calleeId":    m["calleeId"],
			"rtcpAddress": m["rtcpAddress"],
			"rtpAddress":  m["rtpAddress"],
			"codec":       m["codec"],
			"session":     m["session"],
			"callId":      m["callId"],
			"imei":        imei,
		}
		if ext, ok := m["extendData"]; ok && ext != nil && ext != "" {
			payload["extendData"] = ext
			payload["subCommand"] = 3
		}
		raw, err = s.SendRequest(ctx, payload)
	case 407:
		raw, err = s.SendSignal(ctx, map[string]any{
			"callerId": m["callerId"],
			"callId":   m["callId"],
			"status":   0,
			"imei":     imei,
		})
	case 408:
		raw, err = s.SendChange(ctx, map[string]any{
			"calleeId": m["calleeId"],
			"callId":   m["callId"],
			"status":   0,
			"imei":     imei,
		})
	case 402:
		codec := m["codec"]
		if codec == nil {
			codec = ""
		}
		payload := map[string]any{
			"callerId":    m["callerId"],
			"callId":      m["callId"],
			"status":      m["status"],
			"codec":       codec,
			"rtcpAddress": m["rtcpAddress"],
			"rtpAddress":  m["rtpAddress"],
			"session_id":  m["session"],
		}
		if ext, ok := m["extendData"]; ok && ext != nil && ext != "" {
			payload["extendData"] = ext
			payload["subCommand"] = 3
		}
		raw, err = s.SendCancel(ctx, payload)
	case 405:
		raw, err = s.SendReply(ctx, map[string]any{
			"callerId": m["toId"],
			"callId":   m["callId"],
			"callType": m["callType"],
			"status":   0,
			"imei":     imei,
		})
	case 406:
		raw, err = s.SendUpdateChange(ctx, map[string]any{
			"call_id":    m["callId"],
			"partner_id": m["partnerId"],
			"status":     m["status"],
			"logdata":    m["data"],
			"duration":   m["duration"],
			"role":       m["role"],
			"imei":       imei,
		})
	case 409:
		raw, err = s.SendFinish(ctx, map[string]any{
			"uidTo":  m["toId"],
			"callId": m["callId"],
			"status": 3,
			"imei":   imei,
		})
	case 411:
		raw, err = s.SendOSRequest(ctx, map[string]any{"toId": m["toId"]})
	case 412:
		raw, err = s.SendCheck(ctx, map[string]any{"toId": m["toId"]})
	case 413:
		raw, err = s.SendCallback(ctx, map[string]any{"toId": m["toId"]})
	case 414:
		raw, err = s.SendFeedback(ctx, map[string]any{"toId": m["toId"]})
	case 12006:
		raw, err = s.GetInfo(ctx, map[string]any{
			"calleeId": m["calleeId"],
			"callId":   m["callId"],
			"isOnCam":  m["isOnCam"],
			"isOnMic":  m["isOnMic"],
			"data":     m["data"],
		})
	case 12064:
		raw, err = s.GroupCallFeedback(ctx, map[string]any{
			"uidTo":  m["uidTo"],
			"callId": m["callId"],
			"status": m["status"],
		})
	default:
		return nil, errors.New("zalo: unsupported native call signal command")
	}
	if err != nil {
		return nil, err
	}
	unwrapped, unwrapErr := responseData(raw)
	if unwrapErr == nil && len(unwrapped) > 0 {
		return unwrapped, nil
	}
	return raw, nil
}

func (s *CallService) GetServerInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/requestcall", 11300, payload)
}

func (s *CallService) SendRequest(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/request", 11301, payload)
}

func (s *CallService) SendSignal(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/ringring", 11302, payload)
}

func (s *CallService) SendCancel(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/answer", 11303, payload)
}

func (s *CallService) SendChange(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/answerack", 11304, payload)
}

func (s *CallService) SendReply(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/cancel", 11305, payload)
}

func (s *CallService) SendFinish(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/endcall", 11306, payload)
}

func (s *CallService) SendOSRequest(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/holdreq", 11307, payload)
}

func (s *CallService) SendCheck(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/holdresp", 11308, payload)
}

func (s *CallService) SendCallback(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/unholdreq", 11309, payload)
}

func (s *CallService) SendFeedback(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/unholdresp", 11310, payload)
}

func (s *CallService) SendUpdateChange(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/logendcall", 11311, payload)
}

func (s *CallService) GetInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/conf", 12006, payload)
}

func (s *CallService) SendNotif(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/join", 12043, payload)
}

func (s *CallService) SendRingRing(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/sharescreen", 12044, payload)
}

func (s *CallService) SendSubSignal(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/requestaudio2video", 12056, payload)
}

func (s *CallService) GroupCallRequest(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/requestcall", 12433, payload)
}

func (s *CallService) GroupCallCancel(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/request", 12434, payload)
}

func (s *CallService) GroupCallReply(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/adduser", 12435, payload)
}

func (s *CallService) GroupCallFinish(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/answer", 12436, payload)
}

func (s *CallService) GroupCallPing(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/cancel", 12437, payload)
}

func (s *CallService) GroupCallInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/endcall", 12438, payload)
}

func (s *CallService) GroupCallInvite(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/ringring", 12439, payload)
}

func (s *CallService) GroupCallFeedback(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/requestsharescreen", 12064, payload)
}

func (s *CallService) GroupCallGetAll(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/ping", 12097, payload)
}

func (s *CallService) GroupCallHostCmd(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/broadcast", 12098, payload)
}

func (s *CallService) GroupCallJoinByLink(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/state", 12445, payload)
}

func (s *CallService) GroupCallInfoByLink(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/finish", 12446, payload)
}

func (s *CallService) GroupCallVerifyByLink(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.getCall(ctx, "/api/voicecall/group/notify", 12447, payload)
}

func (s *CallService) getCall(ctx context.Context, path string, cmd int, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: call service is unavailable")
	}
	if payload == nil {
		payload = map[string]any{}
	}
	if payload["imei"] == nil {
		payload["imei"] = identityIMEI(s.client)
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainVoiceCall, path, cmd, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CallService) postCall(ctx context.Context, path string, cmd int, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: call service is unavailable")
	}
	if payload == nil {
		payload = map[string]any{}
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainVoiceCall, path, cmd, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	return env.Data, nil
}
