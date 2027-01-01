package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallAndE2EERoutes(t *testing.T) {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := encryptedPayloadFromRequest(r)
		if err != nil || data["marker"] != "test" {
			t.Errorf("payload for %v: %v %v", r.URL.Path, data, err)
		}
		select {
		case received <- r.Method + " " + r.URL.Path:
		default:
			t.Errorf("unexpected extra request %s %s", r.Method, r.URL.Path)
		}
		fmt.Fprint(w, `{"error_code":-42}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	for _, tc := range []struct {
		name         string
		fn           func(context.Context, map[string]any) (json.RawMessage, error)
		method, path string
		cmd          int
	}{
		{"Call.GetServerInfo", c.Call.GetServerInfo, "GET", "/api/voicecall/requestcall", 11300},
		{"Call.SendRequest", c.Call.SendRequest, "GET", "/api/voicecall/request", 11301},
		{"Call.SendRingRing", c.Call.SendRingRing, "GET", "/api/voicecall/ringring", 11302},
		{"Call.Answer", c.Call.Answer, "GET", "/api/voicecall/answer", 11303},
		{"Call.AnswerAck", c.Call.AnswerAck, "GET", "/api/voicecall/answerack", 11304},
		{"Call.SendCancel", c.Call.SendCancel, "GET", "/api/voicecall/cancel", 11305},
		{"Call.SendFinish", c.Call.SendFinish, "GET", "/api/voicecall/endcall", 11306},
		{"Call.HoldReq", c.Call.HoldReq, "GET", "/api/voicecall/holdreq", 11307},
		{"Call.HoldResp", c.Call.HoldResp, "GET", "/api/voicecall/holdresp", 11308},
		{"Call.UnholdReq", c.Call.UnholdReq, "GET", "/api/voicecall/unholdreq", 11309},
		{"Call.UnholdResp", c.Call.UnholdResp, "GET", "/api/voicecall/unholdresp", 11310},
		{"Call.LogEndCall", c.Call.LogEndCall, "GET", "/api/voicecall/logendcall", 11311},
		{"Call.GetInfo", c.Call.GetInfo, "GET", "/api/voicecall/conf", 12006},
		{"Call.GroupCallJoin", c.Call.GroupCallJoin, "GET", "/api/voicecall/group/join", 12043},
		{"Call.GroupCallShareScreen", c.Call.GroupCallShareScreen, "GET", "/api/voicecall/group/sharescreen", 12044},
		{"Call.RequestAudioToVideo", c.Call.RequestAudioToVideo, "GET", "/api/voicecall/requestaudio2video", 12056},
		{"Call.GroupCallRequest", c.Call.GroupCallRequest, "GET", "/api/voicecall/group/requestcall", 12433},
		{"Call.GroupCallStart", c.Call.GroupCallStart, "GET", "/api/voicecall/group/request", 12434},
		{"Call.GroupCallInvite", c.Call.GroupCallInvite, "GET", "/api/voicecall/group/adduser", 12435},
		{"Call.GroupCallReply", c.Call.GroupCallReply, "GET", "/api/voicecall/group/answer", 12436},
		{"Call.GroupCallCancel", c.Call.GroupCallCancel, "GET", "/api/voicecall/group/cancel", 12437},
		{"Call.GroupCallEnd", c.Call.GroupCallEnd, "GET", "/api/voicecall/group/endcall", 12438},
		{"Call.GroupCallRingRing", c.Call.GroupCallRingRing, "GET", "/api/voicecall/group/ringring", 12439},
		{"Call.RequestShareScreen", c.Call.RequestShareScreen, "GET", "/api/voicecall/requestsharescreen", 12064},
		{"Call.GroupCallPing", c.Call.GroupCallPing, "GET", "/api/voicecall/group/ping", 12097},
		{"Call.GroupCallBroadcast", c.Call.GroupCallBroadcast, "GET", "/api/voicecall/group/broadcast", 12098},
		{"Call.GroupCallInfo", c.Call.GroupCallInfo, "GET", "/api/voicecall/group/state", 12445},
		{"Call.GroupCallFinish", c.Call.GroupCallFinish, "GET", "/api/voicecall/group/finish", 12446},
		{"Call.GroupCallNotify", c.Call.GroupCallNotify, "GET", "/api/voicecall/group/notify", 12447},
		{"E2EE.SendMessage", c.E2EE.SendMessage, "POST", "/api/e2ee/pc/message/sms", 16000},
		{"E2EE.SendSticker", c.E2EE.SendSticker, "POST", "/api/e2ee/pc/message/sticker", 16001},
		{"E2EE.SendLink", c.E2EE.SendLink, "POST", "/api/e2ee/pc/message/link", 16002},
		{"E2EE.Quote", c.E2EE.Quote, "POST", "/api/e2ee/pc/message/quote", 16003},
		{"E2EE.SendPhoto", c.E2EE.SendPhoto, "POST", "/api/e2ee/pc/message/photo", 16004},
		{"E2EE.SendFile", c.E2EE.SendFile, "POST", "/api/e2ee/pc/message/file", 16005},
		{"E2EE.SendContact", c.E2EE.SendContact, "POST", "/api/e2ee/pc/message/contact", 16006},
		{"E2EE.Undo", c.E2EE.Undo, "POST", "/api/e2ee/pc/message/undo", 16007},
		{"E2EE.MultiUndo", c.E2EE.MultiUndo, "POST", "/api/e2ee/pc/message/multi_undo", 16008},
		{"E2EE.Delete", c.E2EE.Delete, "POST", "/api/e2ee/pc/message/delete", 16009},
		{"E2EE.DeleteConversation", c.E2EE.DeleteConversation, "POST", "/api/e2ee/pc/message/deleteconver", 16010},
		{"E2EE.SendGIF", c.E2EE.SendGIF, "POST", "/api/e2ee/pc/message/gif", 16011},
		{"E2EE.Forward", c.E2EE.Forward, "POST", "/api/e2ee/pc/message/forward", 16012},
		{"E2EE.MarkDelivered", c.E2EE.MarkDelivered, "POST", "/api/e2ee/pc/t/message/delivered", 16200},
		{"E2EE.MarkSeen", c.E2EE.MarkSeen, "POST", "/api/e2ee/pc/t/message/seen", 16201},
		{"E2EE.GroupSendMessage", c.E2EE.GroupSendMessage, "POST", "/api/e2ee/pc/group/sms", 16100},
		{"E2EE.GroupSendSticker", c.E2EE.GroupSendSticker, "POST", "/api/e2ee/pc/group/sticker", 16101},
		{"E2EE.GroupSendLink", c.E2EE.GroupSendLink, "POST", "/api/e2ee/pc/group/link", 16102},
		{"E2EE.GroupQuote", c.E2EE.GroupQuote, "POST", "/api/e2ee/pc/group/quote", 16103},
		{"E2EE.GroupSendPhoto", c.E2EE.GroupSendPhoto, "POST", "/api/e2ee/pc/group/photo", 16104},
		{"E2EE.GroupSendFile", c.E2EE.GroupSendFile, "POST", "/api/e2ee/pc/group/file", 16105},
		{"E2EE.GroupSendContact", c.E2EE.GroupSendContact, "POST", "/api/e2ee/pc/group/contact", 16106},
		{"E2EE.GroupUndo", c.E2EE.GroupUndo, "POST", "/api/e2ee/pc/group/undoMsg", 16107},
		{"E2EE.GroupMultiUndo", c.E2EE.GroupMultiUndo, "POST", "/api/e2ee/pc/group/multiUndoMsg", 16108},
		{"E2EE.GroupDelete", c.E2EE.GroupDelete, "POST", "/api/e2ee/pc/group/deleteMsg", 16109},
		{"E2EE.GroupDeleteConversation", c.E2EE.GroupDeleteConversation, "POST", "/api/e2ee/pc/group/deleteConv", 16110},
		{"E2EE.GroupMention", c.E2EE.GroupMention, "POST", "/api/e2ee/pc/group/mention", 16111},
		{"E2EE.GroupForward", c.E2EE.GroupForward, "POST", "/api/e2ee/pc/group/forward", 16112},
		{"E2EE.GroupSendGIF", c.E2EE.GroupSendGIF, "POST", "/api/e2ee/pc/group/gif", 16113},
		{"E2EE.GroupMarkDelivered", c.E2EE.GroupMarkDelivered, "POST", "/api/e2ee/pc/t/group/delivered", 16203},
		{"E2EE.GroupMarkSeen", c.E2EE.GroupMarkSeen, "POST", "/api/e2ee/pc/t/group/seen", 16204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := map[string]any{"marker": "test"}
			_, err := tc.fn(context.Background(), payload)
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.ServiceCode != tc.cmd {
				t.Fatalf("want cmd %d, got %v", tc.cmd, err)
			}
			select {
			case got := <-received:
				if got != tc.method+" "+tc.path {
					t.Errorf("got %s, want %s %s", got, tc.method, tc.path)
				}
			default:
				t.Errorf("missing request for %s", tc.name)
			}
			if len(payload) != 1 {
				t.Error("input map was modified")
			}
		})
	}
}
