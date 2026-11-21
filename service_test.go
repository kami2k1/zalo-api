package zalo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/crypto"
	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

const serviceTestSessionKey = "MDEyMzQ1Njc4OWFiY2RlZg=="

func newServiceTestClient(t *testing.T, serverURL string) *Client {
	t.Helper()
	client, err := NewClient(Config{AuthDomain: serverURL, HTTPClient: &http.Client{Timeout: 3 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	client.registry.IngestServerConfig(map[string]any{
		"zpw_service_map_new": map[string]any{
			endpoints.DomainAuth:             serverURL,
			endpoints.DomainChat:             serverURL,
			endpoints.DomainGroup:            serverURL,
			endpoints.DomainFile:             serverURL,
			endpoints.DomainPhoto:            serverURL,
			endpoints.DomainPhotoOriginal:    serverURL,
			endpoints.DomainFriend:           serverURL,
			endpoints.DomainProfile:          serverURL,
			endpoints.DomainSticker:          serverURL,
			endpoints.DomainVoiceCall:        serverURL,
			endpoints.DomainConversation:     serverURL,
			endpoints.DomainLabel:            serverURL,
			endpoints.DomainAlias:            serverURL,
			endpoints.DomainBoard:            serverURL,
			endpoints.DomainGroupBoard:       serverURL,
			endpoints.DomainFriendBoard:      serverURL,
			endpoints.DomainGroupPoll:        serverURL,
			endpoints.DomainMediaStore:       serverURL,
			endpoints.DomainMediaStoreSendMe: serverURL,
			endpoints.DomainFriendLAN:        serverURL,
			endpoints.DomainReaction:         serverURL,
			endpoints.DomainAutoReply:        serverURL,
			endpoints.DomainQuickMessage:     serverURL,
			endpoints.DomainRecentSearch:     serverURL,
			endpoints.DomainCatalog:          serverURL,
			endpoints.DomainGroupCloud:       serverURL,
			endpoints.DomainChatE2EE:         serverURL,
			endpoints.DomainGroupE2EE:        serverURL,
			endpoints.DomainSyncAction:       serverURL,
			endpoints.DomainCloudAPI:         serverURL,
			endpoints.DomainBackupPCMobile:   serverURL,
			endpoints.DomainAIFeatures:       serverURL,
			endpoints.DomainZInstantMsg:      serverURL,
			endpoints.DomainBanner:           serverURL,
		},
	})
	if err := client.jar.SetAppCookie("fixture-session"); err != nil {
		t.Fatal(err)
	}
	if err := client.http.SetDecryptKey(serviceTestSessionKey); err != nil {
		t.Fatal(err)
	}
	client.session.DecryptKey = serviceTestSessionKey
	client.session.Language = "en"
	client.authenticated = true
	return client
}

func encryptedPayloadFromRequest(r *http.Request) (map[string]any, error) {
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	plain, err := crypto.DecryptSessionString(r.Form.Get("params"), serviceTestSessionKey)
	if err != nil {
		return nil, err
	}
	var value map[string]any
	if err := json.Unmarshal(plain, &value); err != nil {
		return nil, err
	}
	return value, nil
}

func TestMessageSendTextUsesEncryptedSessionBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/message/sms" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("zpw_ver") != "694" || r.URL.Query().Get("zpw_type") != "30" {
			t.Errorf("common query missing: %s", r.URL.RawQuery)
		}
		payload, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decode encrypted request: %v", err)
			return
		}
		if payload["message"] != "hello" || payload["toid"] != "123" || payload["imei"] == nil {
			t.Errorf("unexpected payload: %#v", payload)
		}
		if payload["metaData"].(map[string]any)["urgency"] != float64(2) {
			t.Errorf("urgency missing: %#v", payload["metaData"])
		}
		_, _ = w.Write([]byte(`{"error_code":0,"data":{"clientId":"client-1","msgId":"987654321012345678"}}`))
	}))
	defer server.Close()
	client := newServiceTestClient(t, server.URL)
	result, err := client.Message.SendText(context.Background(), SendTextReq{
		ToUID: model.ID("123"), Text: "hello", Urgency: model.UrgencyUrgent, ClientID: "client-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.MsgID != model.ID("987654321012345678") || result.ClientID != "client-1" {
		t.Fatalf("result = %+v", result)
	}
}

func TestMessageQuoteUsesExpandedQuoteFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decode encrypted request: %v", err)
			return
		}
		if payload["toid"] != "123" || payload["qmsgOwner"] != "456" || payload["qmsgId"] != "789" || payload["qmsgCliId"] != "qid" || payload["qmsgType"] != float64(7) {
			t.Errorf("unexpected quote payload: %#v", payload)
		}
		_, _ = w.Write([]byte(`{"error_code":0,"data":{"msgId":"99"}}`))
	}))
	defer server.Close()
	client := newServiceTestClient(t, server.URL)
	_, err := client.Message.Quote(context.Background(), SendQuoteReq{
		ToUID: model.ID("123"), Text: "reply", ClientID: "c1",
		Quote: model.QuoteRef{OwnerUID: model.ID("456"), MsgID: model.ID("789"), CliMsgID: "qid", CliMsgType: 7, Timestamp: 123, Text: "original"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestMessageSendLinkUsesCanonicalFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decode encrypted request: %v", err)
			return
		}
		if payload["toId"] != "123" || payload["msg"] != "https://example.test" || payload["href"] != "https://example.test" || payload["language"] == nil || payload["mentionInfo"] != "" {
			t.Errorf("unexpected link payload: %#v", payload)
		}
		_, _ = w.Write([]byte(`{"error_code":0,"data":{"msgId":"100"}}`))
	}))
	defer server.Close()
	client := newServiceTestClient(t, server.URL)
	_, err := client.Message.SendLink(context.Background(), SendLinkReq{ToUID: model.ID("123"), URL: "https://example.test"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGroupSendTextUsesPostBodyAndGrid(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/group/sendmsg" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		payload, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decode encrypted request: %v", err)
			return
		}
		if payload["grid"] != "456" || payload["message"] != "group text" || payload["visibility"] != float64(0) {
			t.Errorf("unexpected group payload: %#v", payload)
		}
		_, _ = w.Write([]byte(`{"error_code":0,"data":{"clientId":"c2","msgId":"222"}}`))
	}))
	defer server.Close()
	client := newServiceTestClient(t, server.URL)
	result, err := client.Group.SendText(context.Background(), GroupTextReq{GroupID: model.ID("g456"), Text: "group text", ClientID: "c2"})
	if err != nil {
		t.Fatal(err)
	}
	if result.MsgID != model.ID("222") {
		t.Fatalf("result = %+v", result)
	}
}

func TestGroupGetInfoUsesEncryptedGETParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/group/getgi/v2" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		values, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			t.Errorf("parse query: %v", err)
			return
		}
		plain, err := crypto.DecryptSessionString(values.Get("params"), serviceTestSessionKey)
		if err != nil {
			t.Errorf("decrypt params: %v", err)
			return
		}
		var request map[string]any
		if err := json.Unmarshal(plain, &request); err != nil {
			t.Errorf("decode params: %v", err)
			return
		}
		if request["grid"] != "987" || request["imei"] == nil || request["avatar_size"] != float64(160) {
			t.Errorf("unexpected group-info payload: %#v", request)
		}
		_, _ = w.Write([]byte(`{"error_code":0,"data":{"groupId":"g987","name":"test","totalMember":1}}`))
	}))
	defer server.Close()
	client := newServiceTestClient(t, server.URL)
	info, err := client.Group.GetInfo(context.Background(), model.ID("g987"))
	if err != nil {
		t.Fatal(err)
	}
	if info.GroupID != model.ID("g987") || info.Name != "test" {
		t.Fatalf("info = %+v", info)
	}
}

func TestGroupCreateUsesGETAndFullPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/group/create/v2" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		payload, err := crypto.DecryptSessionString(r.URL.Query().Get("params"), serviceTestSessionKey)
		if err != nil {
			t.Errorf("decrypt payload: %v", err)
			return
		}
		var request map[string]any
		if err := json.Unmarshal(payload, &request); err != nil {
			t.Errorf("decode payload: %v", err)
			return
		}
		if request["gname"] != "group" || request["clientLang"] != "en" || request["createLink"] != float64(1) || request["imei"] == nil {
			t.Errorf("unexpected create payload: %#v", request)
		}
		_, _ = w.Write([]byte(`{"error_code":0,"data":{"groupId":"g321","name":"group"}}`))
	}))
	defer server.Close()
	client := newServiceTestClient(t, server.URL)
	info, err := client.Group.Create(context.Background(), CreateGroupReq{Name: "group", MemberIDs: []model.ID{"10"}, ClientID: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	if info.GroupID != model.ID("g321") {
		t.Fatalf("created group = %+v", info)
	}
}

func TestGroupInviteUsesMembersAndClientLanguage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/group/invite/v2" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		payload, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decode payload: %v", err)
			return
		}
		members, ok := payload["members"].([]any)
		if !ok || len(members) != 1 || members[0] != "55" || payload["clientLang"] != "en" || payload["imei"] == nil {
			t.Errorf("unexpected invite payload: %#v", payload)
		}
		_, _ = w.Write([]byte(`{"error_code":0,"data":{}}`))
	}))
	defer server.Close()
	client := newServiceTestClient(t, server.URL)
	if err := client.Group.Invite(context.Background(), GroupInviteReq{GroupID: model.ID("g44"), UIDs: []model.ID{"55"}, MemberTypes: []int{0}}); err != nil {
		t.Fatal(err)
	}
}

func TestResponseDataPreservesFlatPayload(t *testing.T) {
	input := json.RawMessage(`{"groupId":"g1"}`)
	got, err := responseData(input)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(input) {
		t.Fatalf("got %s", got)
	}
	if _, err := responseData(nil); err == nil {
		t.Fatal("expected empty response error")
	}
}

func TestAll22ServicesAttachedAndCallable(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		_, _ = w.Write([]byte(`{"error_code":0,"data":{"userId":"100","photoId":"p1","poll_id":99,"msgId":"m1"}}`))
	}))
	defer server.Close()
	client := newServiceTestClient(t, server.URL)
	ctx := context.Background()

	if _, err := client.Auth.CheckHasPassword(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Message.React(ctx, ReactReq{ToUID: "100", MsgID: "m1", Icon: model.ReactHeart}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.File.UploadPhoto(ctx, UploadChunkReq{TargetID: "100", FileName: "a.png", Content: []byte("img")}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Group.ListV4(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Friend.GetProfile(ctx, "0901234567", 40); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Profile.GetMe(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Conv.ListPinned(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Board.List(ctx, "g123", 1, 1, 10, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Poll.GetDetail(ctx, 99); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Label.Get(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Alias.ListV2(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.QuickMsg.List(ctx, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := client.AutoReply.List(ctx, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Catalog.ListCatalogs(ctx, CatalogListReq{Limit: 10}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Transfer.GetConfig(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Sticker.ListCategoriesV2(ctx, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Cloud.GetBackupMsgInfo(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Translate.Manual(ctx, "xin chào", "vi", "en"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Call.GetServerInfo(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := client.E2EE.GetKey(ctx, map[string]any{"uid": "100"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Setting.GetMe(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Raw.Get(ctx, endpoints.DomainChat, "/keepalive", nil); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 22 {
		t.Fatalf("expected 22 service calls, got %d: %v", len(paths), paths)
	}
}

func TestDispatchUndoAndTypingEvents(t *testing.T) {
	client, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	undoCh := make(chan event.Undo, 1)
	typingCh := make(chan event.Typing, 1)
	client.Handle.On(func(ctx context.Context, ev event.Undo) {
		undoCh <- ev
	})
	client.Handle.On(func(ctx context.Context, ev event.Typing) {
		typingCh <- ev
	})

	client.handlePushPayload(ws.CmdPushOneOne, []byte(`{"msgs":[{"msgId":"900","cliMsgId":"c900","msgType":"chat.undo","uidFrom":"111","idTo":"222","content":{"globalMsgId":"888","cliMsgId":"c888"}}]}`))
	client.handleControlFrame(ws.Frame{Version: 1, Cmd: 601, SubCmd: 0}, []byte(`{"act":"typing","data":{"uid":"111"}}`))

	gotUndo := <-undoCh
	gotTyping := <-typingCh
	if gotUndo.GlobalMsgID != "888" || gotUndo.UIDFrom != "111" {
		t.Fatalf("unexpected undo event: %+v", gotUndo)
	}
	if gotTyping.UID != "111" || gotTyping.Action != "typing" || gotTyping.IsGroup {
		t.Fatalf("unexpected typing event: %+v", gotTyping)
	}
}
