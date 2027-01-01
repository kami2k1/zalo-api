package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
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
			endpoints.DomainEmojiStatus:      serverURL,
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
		if r.URL.Query().Get("zpw_ver") != "694" || r.URL.Query().Get("zpw_type") != "24" {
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
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case received <- r.Method + " " + r.URL.Path:
		default:
			t.Errorf("unexpected extra request %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"error_code":0,"data":{"userId":"100","photoId":"p1","normalUrl":"https://example.test/photo","poll_id":99,"msgId":"m1"}}`))
	}))
	defer server.Close()
	client := newServiceTestClient(t, server.URL)
	defer client.Close()
	ctx := context.Background()
	check := func(want string) func(any, error) {
		return func(_ any, err error) {
			t.Helper()
			if err != nil {
				t.Fatalf("%s: %v", want, err)
			}
			select {
			case got := <-received:
				if got != want {
					t.Errorf("got %s, want %s", got, want)
				}
			default:
				t.Errorf("missing request for %s", want)
			}
		}
	}

	check("GET /api/update/checkHasPassword")(client.Auth.CheckHasPassword(ctx))
	check("POST /api/message/reaction")(client.Message.React(ctx, ReactReq{ToUID: "100", MsgID: "m1", Icon: model.ReactHeart}))
	check("POST /api/message/upload/photo")(client.File.UploadPhoto(ctx, UploadChunkReq{TargetID: "100", FileName: "a.png", Content: []byte("img")}))
	check("GET /api/group/getlg/v4")(client.Group.ListV4(ctx))
	check("GET /api/friend/profile/get")(client.Friend.GetProfile(ctx, "0901234567", 40))
	check("GET /api/social/profile/me-v2")(client.Profile.GetMe(ctx))
	check("GET /api/pinconvers/list")(client.Conv.ListPinned(ctx))
	check("GET /api/board/list")(client.Board.List(ctx, "g123", 1, 1, 10, ""))
	check("GET /api/poll/detail")(client.Poll.GetDetail(ctx, 99))
	check("GET /api/convlabel/get")(client.Label.Get(ctx))
	check("GET /api/alias/list/v2")(client.Alias.ListV2(ctx))
	check("GET /api/quickmessage/list")(client.QuickMsg.List(ctx, 0))
	check("GET /api/autoreply/list")(client.AutoReply.List(ctx, 0))
	check("POST /api/prodcatalog/catalog/list")(client.Catalog.ListCatalogs(ctx, CatalogListReq{Limit: 10}))
	check("GET /api/transfer/conf")(client.Transfer.GetConfig(ctx))
	check("GET /api/message/sticker/category/list/v2")(client.Sticker.ListCategoriesV2(ctx, 0))
	check("GET /api/message/get_backupmsginfo")(client.Cloud.GetBackupMsgInfo(ctx))
	check("POST /api/aifeatures/translate/v1/manual")(client.Translate.Manual(ctx, "xin chào", "vi", "en"))
	check("GET /api/voicecall/requestcall")(client.Call.GetServerInfo(ctx, nil))
	check("POST /api/e2ee/pc/t/message/delivered")(client.E2EE.MarkDelivered(ctx, map[string]any{"msgId": "100"}))
	check("GET /api/setting/me")(client.Setting.GetMe(ctx))
	check("GET /keepalive")(client.Raw.Get(ctx, endpoints.DomainChat, "/keepalive", nil))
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

func TestNormalizeReceiptMsgInfosSerializesObjectsToJSONString(t *testing.T) {
	already, err := normalizeReceiptMsgInfos(`{"data":[]}`)
	if err != nil || already != `{"data":[]}` {
		t.Fatalf("string passthrough failed: %v %v", already, err)
	}
	encoded, err := normalizeReceiptMsgInfos(map[string]any{"senderId": "123", "data": []any{}})
	if err != nil {
		t.Fatalf("map normalize failed: %v", err)
	}
	str, ok := encoded.(string)
	if !ok || str == "" {
		t.Fatalf("expected JSON string, got %T (%v)", encoded, encoded)
	}
	var roundTrip map[string]any
	if err := json.Unmarshal([]byte(str), &roundTrip); err != nil || roundTrip["senderId"] != "123" {
		t.Fatalf("unexpected normalized json: %q err=%v", str, err)
	}
}

func TestNextReqCallIDUniqueUnderConcurrency(t *testing.T) {
	const total = 100
	ids := make(chan int, total)
	for i := 0; i < total; i++ {
		go func() {
			ids <- nextReqCallID()
		}()
	}
	seen := make(map[int]struct{}, total)
	for i := 0; i < total; i++ {
		id := <-ids
		if id <= 0 {
			t.Fatalf("invalid reqCallID %d", id)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate reqCallID %d", id)
		}
		seen[id] = struct{}{}
	}
}

func TestKeepAliveAndProfilePingSendEncryptedIMEIAndStatus(t *testing.T) {
	var seenKeepAlive, seenPing bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decode encrypted request %s: %v", r.URL.Path, err)
			return
		}
		switch r.URL.Path {
		case "/keepalive":
			seenKeepAlive = true
			if imei, _ := payload["imei"].(string); imei == "" {
				t.Errorf("keepalive missing imei: %#v", payload)
			}
		case "/api/social/profile/ping":
			seenPing = true
			if status, _ := payload["status"].(float64); status != 1 {
				t.Errorf("profile/ping expected status=1, got %#v", payload)
			}
			if imei, _ := payload["imei"].(string); imei == "" {
				t.Errorf("profile/ping missing imei: %#v", payload)
			}
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"error_code":0,"data":{}}`))
	}))
	defer server.Close()

	client := newServiceTestClient(t, server.URL)
	if err := client.Message.KeepAlive(context.Background()); err != nil {
		t.Fatalf("KeepAlive failed: %v", err)
	}
	if err := client.Profile.Ping(context.Background()); err != nil {
		t.Fatalf("Profile.Ping failed: %v", err)
	}
	if !seenKeepAlive || !seenPing {
		t.Fatalf("expected both keepalive and profile/ping calls: keepalive=%v ping=%v", seenKeepAlive, seenPing)
	}
}

func TestPurgeMediaCacheRemovesCachedFiles(t *testing.T) {
	src := filepath.Join(t.TempDir(), "custom.mp4")
	if err := os.WriteFile(src, []byte("fake-mp4-data"), 0o600); err != nil {
		t.Fatal(err)
	}
	specs := []struct {
		kind string
		ext  string
	}{
		{kind: "aud", ext: "ogg"},
		{kind: "vid848x480", ext: "h264"},
		{kind: "vid480x848", ext: "h264"},
	}
	var cachedPaths []string
	for _, spec := range specs {
		p, err := mediaCachePath(src, spec.kind, spec.ext)
		if err != nil {
			t.Fatalf("mediaCachePath(%s): %v", spec.kind, err)
		}
		if err := os.WriteFile(p, []byte("cached"), 0o600); err != nil {
			t.Fatal(err)
		}
		cachedPaths = append(cachedPaths, p)
	}

	PurgeMediaCache(src)
	for _, p := range cachedPaths {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("expected cached file %s to be removed, stat err=%v", p, err)
		}
	}
}

func TestResolveFFmpegBinaryHonorsEnvOverride(t *testing.T) {
	dir := t.TempDir()
	fakeFFmpeg := filepath.Join(dir, "ffmpeg.exe")
	fakeFFprobe := filepath.Join(dir, "ffprobe.exe")
	if err := os.WriteFile(fakeFFmpeg, []byte("stub"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fakeFFprobe, []byte("stub"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BOT_FFMPEG_PATH", fakeFFmpeg)
	t.Setenv("BOT_FFPROBE_PATH", fakeFFprobe)

	gotFF, err := ResolveFFmpegBinary()
	if err != nil || gotFF != fakeFFmpeg {
		t.Fatalf("ResolveFFmpegBinary got=%q err=%v want=%q", gotFF, err, fakeFFmpeg)
	}
	gotFP, err := ResolveFFprobeBinary()
	if err != nil || gotFP != fakeFFprobe {
		t.Fatalf("ResolveFFprobeBinary got=%q err=%v want=%q", gotFP, err, fakeFFprobe)
	}
}
