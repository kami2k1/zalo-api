package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

func TestExtraServiceRequests(t *testing.T) {
	type request struct {
		method, path string
		data         map[string]any
	}
	seen := make(chan request, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Error(err)
		}
		select {
		case seen <- request{r.Method, r.URL.Path, data}:
		default:
			t.Errorf("unexpected extra request %s %s", r.Method, r.URL.Path)
		}
		fmt.Fprint(w, `{"error_code":0,"data":{"ok":true}}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	ctx := context.Background()
	label := model.Label{ID: 7, Text: "Nhóm", Color: "#f00", Offset: 3, Conversations: []string{"g42"}}
	check := func(method, path string, expected map[string]any) func(json.RawMessage, error) {
		return func(result json.RawMessage, err error) {
			t.Helper()
			if err != nil || !json.Valid(result) {
				t.Fatalf("%s got %s, %v", path, result, err)
			}
			var got request
			select {
			case got = <-seen:
			default:
				t.Fatalf("missing request for %s", path)
			}
			if got.method != method || got.path != path {
				t.Errorf("got %s %s, want %s %s", got.method, got.path, method, path)
			}
			for k, want := range expected {
				value := got.data[k]
				if k == "labelInfo" || k == "lsLabelInfo" {
					str, ok := value.(string)
					if !ok || json.Unmarshal([]byte(str), &value) != nil {
						t.Fatalf("bad %s: %v", k, value)
					}
				}
				if !reflect.DeepEqual(value, want) {
					t.Errorf("%s %s got %#v, want %#v", path, k, value, want)
				}
			}
		}
	}
	check("GET", "/api/conv/blocksharing/getConvers", nil)(c.Conv.GetBlockSharing(ctx))
	check("POST", "/api/conv/blocksharing/updateConvers", map[string]any{"threadId": "42", "isGroup": float64(1), "isEnabled": float64(1), "clientLang": "vi"})(c.Conv.UpdateBlockSharing(ctx, BlockSharingReq{ThreadID: "g42", IsGroup: true, Enabled: true}))
	check("GET", "/api/v1/emoji-status/resource-config", map[string]any{"version": float64(5)})(c.Profile.GetEmojiStatusConfig(ctx, 5))
	check("GET", "/api/v1/emoji-status/friends", map[string]any{"fromUid": "9999999999999999999", "page": float64(1)})(c.Profile.GetEmojiStatusFriends(ctx, EmojiStatusFriendsReq{Page: 1, FromUID: "9999999999999999999"}))
	check("GET", "/api/banner/v1/info", map[string]any{"imei": identityIMEI(c)})(c.Setting.GetBannerInfo(ctx))
	check("POST", "/api/convlabel/manage/add", map[string]any{"add": []any{"g42"}, "labelInfo": map[string]any{"text": "Nhóm", "color": "#f00"}})(c.Label.Create(ctx, label))
	check("POST", "/api/convlabel/manage/update", map[string]any{"add": []any{"123"}, "remove": []any{}, "labelInfo": map[string]any{"id": float64(7), "text": "Nhóm", "color": "#f00", "offset": float64(3)}})(c.Label.Assign(ctx, label, []string{"123"}, nil))
	check("POST", "/api/convlabel/manage/delete", map[string]any{"labelIds": []any{float64(7)}})(c.Label.Delete(ctx, []int{7}))
	check("POST", "/api/convlabel/manage/reorder", map[string]any{"lsLabelInfo": []any{map[string]any{"id": float64(7), "offset": float64(3)}}})(c.Label.Reorder(ctx, []model.Label{label}))
	check("GET", "/api/voicecall/cancel", map[string]any{"callerId": "42"})(c.Call.CancelCall(ctx, "42", 123, CallTypeVoice))
	check("GET", "/api/voicecall/answer", map[string]any{"callerId": "42"})(c.Call.DispatchNativeSignal(ctx, 402, []byte(`{"callerId":"42"}`)))
	check("GET", "/api/voicecall/cancel", map[string]any{"callerId": "42"})(c.Call.DispatchNativeSignal(ctx, 405, []byte(`{"toId":"42"}`)))
}

func TestBackupInfoUsesFileService(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("backup request reached a non-file service: %s", r.URL.Path)
		fmt.Fprint(w, `{"error_code":-1}`)
	}))
	defer other.Close()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/control" {
			if r.Header.Values("nretry") != nil {
				t.Errorf("backup header leaked into another request: %v", r.Header.Values("nretry"))
			}
			fmt.Fprint(w, `{"error_code":0,"data":{}}`)
			return
		}
		if r.Method != http.MethodGet || r.URL.Path != "/api/message/get_backupmsginfo" || r.URL.Query().Has("params") {
			t.Errorf("unexpected backup request %s %s", r.Method, r.URL)
		}
		if got := r.Header.Get("nretry"); got != "0" {
			t.Errorf("backup nretry = %q, want 0", got)
		}
		fmt.Fprint(w, `{"error_code":-42}`)
	}))
	defer s.Close()
	c := newServiceTestClient(t, other.URL)
	defer c.Close()
	c.registry.RestoreServiceMap(nil, map[string]string{endpoints.DomainFile: s.URL})
	_, err := c.Cloud.GetBackupMsgInfo(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.ServiceCode != 12096 || apiErr.ErrorCode != -42 {
		t.Fatalf("expected a backup info error, got %v", err)
	}
	if _, err := c.Raw.Get(context.Background(), endpoints.DomainFile, "/control", nil); err != nil {
		t.Fatal(err)
	}
}

func TestRequestCallServerInfo(t *testing.T) {
	for _, tc := range []struct {
		name, data string
	}{
		{"flat", `{"sessId":"session-1","rtpAddress":"rtp-1","rtcpAddress":"rtcp-1"}`},
		{"nested", `{"data":{"session_id":"session-1","rtpIP":"rtp-1","rtcpIP":"rtcp-1"}}`},
		{"mixed", `{"session":"session-1","data":{"servers":[{"rtp":"rtp-1","rtcp":"rtcp-1"}]}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/voicecall/requestcall" {
					t.Errorf("unexpected call request %s %s", r.Method, r.URL.Path)
				}
				fmt.Fprintf(w, `{"error_code":0,"data":%s}`, tc.data)
			}))
			defer s.Close()
			c := newServiceTestClient(t, s.URL)
			defer c.Close()
			info, err := c.Call.RequestCall(context.Background(), "42", CallTypeVoice, 123)
			if err != nil {
				t.Fatal(err)
			}
			if info.CallID != 123 || info.Session != "session-1" || info.RTPAddress != "rtp-1" || info.RTCPAddress != "rtcp-1" {
				t.Fatalf("incorrect call info: %+v", info)
			}
		})
	}
}

func TestUnsupportedRoutesDoNotSendHTTP(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s", r.URL.Path)
		fmt.Fprint(w, `{"error_code":0}`)
	}))
	defer s.Close()
	c := newServiceTestClient(t, s.URL)
	defer c.Close()
	ctx := context.Background()
	for _, fn := range []func(context.Context, map[string]any) (json.RawMessage, error){c.E2EE.UpdateKeyStore, c.E2EE.GroupInvite, c.E2EE.GroupGetSenderKey, c.Call.GroupCallInfoByLink, c.Call.SendFeedback} {
		if _, err := fn(ctx, map[string]any{"id": "1"}); !errors.Is(err, ErrUnsupportedOperation) {
			t.Fatalf("unexpected err %v", err)
		}
	}
	if _, err := c.E2EE.GetKey(ctx, map[string]any{"uid": "42"}); !errors.Is(err, ErrSocketClosed) {
		t.Fatal(err)
	}
}

func TestLogoutFailurePreservesSession(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"error_code":-1}`) }))
	defer s.Close()
	c := newServiceTestClient(t, s.URL)
	defer c.Close()
	for _, logout := range []func(context.Context) error{c.Auth.Logout, c.Auth.LogoutV1} {
		if err := logout(context.Background()); err == nil || !c.isAuthenticated() || c.jar.ZPWSek() == "" || c.http.DecryptKey() == "" {
			t.Fatalf("logout failure lost local session: %v", err)
		}
	}
}
