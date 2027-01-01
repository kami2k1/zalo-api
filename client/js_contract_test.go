package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/kami2k1/zalo-api/internal/crypto"
	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/model"
)

func contractErr[T any](_ T, err error) error { return err }

func TestGIFContentIDPreservesProviderType(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"", "{}"}, {"null", "{}"}, {`""`, "{}"}, {"0", "{}"}, {"false", "{}"},
		{`{"id":23}`, "{}"}, {"[4]", "{}"}, {"invalid", "{}"},
		{`"0"`, `{"contentId":"0"}`}, {`"gif-tag"`, `{"contentId":"gif-tag"}`},
		{"9007199254740993", `{"contentId":9007199254740993}`},
	} {
		payload := map[string]any{}
		addGIFContentID(payload, json.RawMessage(tc.raw))
		got, err := json.Marshal(payload)
		if err != nil || string(got) != tc.want {
			t.Errorf("id=%q got %s err=%v, want %s", tc.raw, got, err, tc.want)
		}
	}
}

func checkWireJSON(t *testing.T, raw []byte, want string) {
	t.Helper()
	var actual, expected any
	if json.Unmarshal(raw, &actual) != nil || json.Unmarshal([]byte(want), &expected) != nil || !reflect.DeepEqual(actual, expected) {
		t.Errorf("got %s, want %s", raw, want)
	}
}

// PC distinguishes no params, encrypted zero bytes, encrypted JSON and
// ordinary forms. Check each location independently of URL query ordering.
func TestPCRequestContracts(t *testing.T) {
	ctx := context.Background()
	page := map[string]any{"groupId": "g42"}
	const history = `{"groupId":"42","globalMsgId":"9223372036854775808","count":50,"msgIds":[],"src":-1,"imei":"fixture"}`
	for _, tc := range []struct {
		path, method, params, retry string
		cmd                         int
		call                        func(*Client) error
	}{
		{"/api/gid/encrypt", "GET", `{"noiseUids":["9007199254740993"]}`, "", 12053, func(c *Client) error { return contractErr(c.Profile.EncryptGID(ctx, []model.ID{"9007199254740993"})) }},
		{"/api/gid/decrypt", "GET", `{"globalUids":"[\"opaque-id\",\"9007199254740993\"]"}`, "", 12054, func(c *Client) error {
			return contractErr(c.Profile.DecryptGID(ctx, []string{"opaque-id", "9007199254740993"}))
		}},
		{"/api/group/history", "GET", `{"grid":"42","count":32}`, "", 11240, func(c *Client) error { return contractErr(c.Group.GetHistory(ctx, "g42", "", 32)) }},
		{"/api/group/history", "GET", `{"grid":"42","count":50,"lastMsgId":"17"}`, "", 11240, func(c *Client) error { return contractErr(c.Group.GetHistory(ctx, "42", "17", 0)) }},
		{"/api/poll/create", "POST", `{"group_id":"42","question":"Chọn","options":["A","B"],"expired_time":0,"pinAct":true,"allow_multi_choices":true,"allow_add_new_option":false,"is_hide_vote_preview":true,"is_anonymous":false,"poll_type":0,"src":3,"imei":"fixture"}`, "", 12080, func(c *Client) error {
			return contractErr(c.Poll.Create(ctx, CreatePollReq{GroupID: "g42", Question: "Chọn", Options: []string{"A", "B"}, AllowMultiChoices: true, AllowAddNewOption: true, HideVotePreview: true, PinAct: true, Src: 3}))
		}},
		{"/api/poll/create", "POST", `{"group_id":"42","question":"Chọn","options":["A","B"],"expired_time":0,"pinAct":false,"allow_multi_choices":true,"allow_add_new_option":true,"is_hide_vote_preview":false,"is_anonymous":false,"poll_type":0,"src":1,"imei":"fixture"}`, "", 12080, func(c *Client) error {
			return contractErr(c.Poll.Create(ctx, CreatePollReq{GroupID: "g42", Question: "Chọn", Options: []string{"A", "B"}, AllowMultiChoices: true, AllowAddNewOption: true}))
		}},
		{"/api/board/topic/createv2", "POST", `{"grid":"42","type":2,"color":-16777216,"emoji":"","startTime":-1,"duration":-1,"params":"{\"client_msg_id\":\"55\",\"global_msg_id\":\"17\",\"msg_type\":1,\"senderName\":\"Tôi\",\"senderUid\":\"42\",\"title\":\"Ghim tin\"}","pinAct":1,"repeat":0,"src":0,"imei":"fixture"}`, "", 12007, func(c *Client) error {
			return contractErr(c.Board.PinTextMessage(ctx, "g42", model.Message{MsgID: "17", CliMsgID: "55", UIDFrom: "0", MsgType: model.MsgTypeText, SenderName: "Tôi", Content: "Ghim tin"}))
		}},
		{"/api/board/unpinv2", "GET", `{"grid":"42","imei":"fixture","boardVersion":81,"topic":{"topicId":"12345","topicType":2}}`, "", 12005, func(c *Client) error { return contractErr(c.Board.UnpinMessageTopic(ctx, "g42", "12345", 81)) }},
		{"/api/friendboard/list", "GET", `{"conversationId":"42","version":3,"imei":"fixture"}`, "", 12065, func(c *Client) error { return contractErr(c.Board.ListFriendBoard(ctx, "42", 3)) }},
		{"/api/friendboard/create", "GET", `{"conversationId":"42","version":0,"lang":"vi","imei":"fixture","topic":{"src":-1,"pinAct":1,"params":"{\"extra\":\"{\\\"k\\\":1}\"}"}}`, "", 12067, func(c *Client) error {
			extra := map[string]any{"k": 1}
			params := map[string]any{"extra": extra}
			topic := map[string]any{"params": params}
			_, err := c.Board.CreateFriendBoard(ctx, map[string]any{"conversationId": "42", "topic": topic})
			if len(topic) != 1 || !reflect.DeepEqual(params["extra"], extra) {
				return errors.New("mutated original topic")
			}
			return err
		}},
		{"/api/friendboard/reorder", "GET", `{"conversationId":"42","version":3,"lang":"vi","imei":"fixture","topics":[1,2]}`, "", 12068, func(c *Client) error {
			return contractErr(c.Board.ReorderFriendBoard(ctx, map[string]any{"conversationId": "42", "topics": []int{1, 2}, "version": 3}))
		}},
		{"/api/friendboard/multi_unpin", "GET", `{"conversationId":"42","version":0,"lang":"vi","imei":"fixture","topics":[2]}`, "", 12069, func(c *Client) error {
			return contractErr(c.Board.MultiUnpinFriendBoard(ctx, map[string]any{"conversationId": "42", "topics": []int{2}}))
		}},
		{"/api/social/avatar-list", "GET", `{"page":0,"count":50,"albumId":"0","imei":"fixture"}`, "", 12451, func(c *Client) error { return contractErr(c.Profile.ListAvatars(ctx, 0, 0)) }},
		{"/api/social/del-avatars", "GET", `{"delPhotos":"[{\"photoId\":\"42\"},{\"photoId\":\"43\"}]","imei":"fixture"}`, "", 12452, func(c *Client) error { return contractErr(c.Profile.DeleteAvatars(ctx, []string{"42", "43"})) }},
		{"/api/social/reuse-avatar", "GET", `{"photoId":"42","isPostSocial":1,"imei":"fixture"}`, "", 12453, func(c *Client) error { return contractErr(c.Profile.ReuseAvatar(ctx, "42", 2)) }},
		{"/api/message/sticker/ai/list", "GET", `{"imei":"fixture"}`, "", 12190, func(c *Client) error { return contractErr(c.Sticker.ListAIStickers(ctx)) }},
		{"/api/aifeatures/translate/v1/setting", "GET", "-", "", 13395, func(c *Client) error { return contractErr(c.Translate.GetSetting(ctx)) }},
		{"/api/group/getmg", "POST", `{"grids":["12","34"],"avatar_size":160,"member_avatar_size":160,"mpage":1,"mcount":50,"imei":"fixture"}`, "", 12604, func(c *Client) error {
			return contractErr(c.Group.GetMultiInfo(ctx, map[string]string{"g34": "2", "12": "3"}))
		}},
		{"/api/group/link/ginfo", "GET", `{"link":"fixture","avatar_size":160,"member_avatar_size":160,"mpage":1}`, "", 11824, func(c *Client) error { return contractErr(c.Group.GetInfoByLink(ctx, "fixture", 0)) }},
		{"/api/group/inv-box/list", "GET", `{"mpage":1,"page":0,"invPerPage":10,"mcount":10,"lastGroupId":null,"avatar_size":160,"member_avatar_size":160}`, "", 12170, func(c *Client) error { return contractErr(c.Group.ListInviteBox(ctx, GroupInviteBoxListReq{})) }},
		{"/api/group/inv-box/mdel-inv", "GET", `{"invitations":"[{\"grid\":\"42\"}]","block":0}`, "", 12171, func(c *Client) error { return contractErr(c.Group.DeleteInviteBox(ctx, []model.ID{"g42"})) }},
		{"/api/transfer-sync-v2/request-sync", "GET", `{"reqId":"9007199254740993","data":"{\"page\":1}"}`, "", 12888, func(c *Client) error {
			return contractErr(c.Cloud.RequestTransferSyncV2(ctx, map[string]any{"reqId": uint64(9007199254740993), "data": map[string]any{"page": 1}}))
		}},
		{"/api/sync_action/media", "POST", `{"syncList":"[1,2]","imei":"fixture"}`, "", 16213, func(c *Client) error {
			return contractErr(c.Cloud.SyncMediaAction(ctx, map[string]any{"syncList": []int{1, 2}}))
		}},
		{"/api/sync_action/media", "POST", `{"syncList":"[1,2]","imei":"fixture"}`, "", 16213, func(c *Client) error {
			return contractErr(c.Cloud.SyncMediaAction(ctx, map[string]any{"syncList": "[1,2]"}))
		}},
		{"/api/recentsearch/update", "POST", `{"list_recent":[],"list_keyword":["a"],"version":1,"imei":"fixture"}`, "", 12126, func(c *Client) error {
			return contractErr(c.Setting.UpdateRecentSearch(ctx, map[string]any{"list_recent": []any{}, "list_keyword": []string{"a"}, "version": 1}))
		}},
		{"/api/message/giphy/trending", "GET", `{"offset":3,"limit":10,"imei":"fixture"}`, "", 11296, func(c *Client) error { return contractErr(c.Sticker.GiphyTrending(ctx, 3, 0)) }},
		{"/api/message/giphy/gifs", "GET", `{"offset":2,"limit":10,"cate_id":3}`, "", 11295, func(c *Client) error { return contractErr(c.Sticker.GiphyGIFs(ctx, "3", 2, 0)) }},
		{"/api/message/giphy/gifsbydict", "GET", `{"offset":2,"limit":5,"dic_id":4}`, "", 11299, func(c *Client) error { return contractErr(c.Sticker.GiphyGIFsByDict(ctx, "4", 2, 5)) }},
		{"/api/social/profile/changefgtobg", "POST", "-", "", 12135, func(c *Client) error { return c.Profile.ChangeFgToBg(ctx, 1) }},
		{"/api/social/profile/verification/status", "GET", "-", "", 12150, func(c *Client) error { return contractErr(c.Profile.GetVerificationStatus(ctx)) }},
		{"/api/setting/me", "GET", "-", "", 12113, func(c *Client) error { return contractErr(c.Setting.GetMe(ctx)) }},
		{"/api/login/setting", "GET", "-", "", 11329, func(c *Client) error { return contractErr(c.Setting.GetSeasonalSetting(ctx)) }},
		{"/api/group/getlg/v4", "GET", "-", "", 12027, func(c *Client) error { return contractErr(c.Group.ListV4(ctx)) }},
		{"/api/group/getlg/e2ee", "GET", "-", "", 12146, func(c *Client) error { return contractErr(c.Group.ListE2EE(ctx)) }},
		{"/api/group/getlg/v3", "GET", `{"page":2,"count":100,"avatar_size":160,"member_avatar_size":160,"imei":"fixture"}`, "", 11161, func(c *Client) error { return contractErr(c.Group.ListV3(ctx, 2)) }},
		{"/api/social/profile/me-v2", "GET", `{"avatar_size":160,"imei":"fixture"}`, "", 11139, func(c *Client) error { return contractErr(c.Profile.GetMe(ctx)) }},
		{"/api/social/profile/extra", "GET", `{"profile_id":"42","imei":"fixture"}`, "", 11864, func(c *Client) error { return contractErr(c.Profile.GetExtra(ctx)) }},
		{"/api/social/profile/getrank", "GET", `{"profile_id":"43","imei":"fixture"}`, "", 12012, func(c *Client) error { return contractErr(c.Profile.GetRankFor(ctx, "43")) }},
		{"/api/social/friend/onlines", "GET", `{"imei":"fixture"}`, "", 11290, func(c *Client) error { return contractErr(c.Profile.GetOnlineFriends(ctx)) }},
		{"/api/social/friend/active-pcweb", "GET", "-", "", 12072, func(c *Client) error { return contractErr(c.Profile.GetActivePCWeb(ctx)) }},
		{"/api/social/friend/getclosedfriends", "GET", "-", "", 11141, func(c *Client) error { return contractErr(c.Profile.GetCloseFriends(ctx)) }},
		{"/api/friend/profile/get", "GET", `{"phone":"fixture","avatar_size":240,"imei":"fixture","language":"vi"}`, "", 11420, func(c *Client) error { return contractErr(c.Friend.GetProfile(ctx, "fixture", 0)) }},
		{"/api/friend/last-read-contact-tab", "GET", "-", "", 12230, func(c *Client) error { return contractErr(c.Friend.GetLastReadContactTab(ctx)) }},
		{"/api/lan/friends", "GET", `{"avatar_size":160}`, "", 12260, func(c *Client) error { return contractErr(c.Friend.ListLANFriends(ctx)) }},
		{"/api/lan/samemacs", "POST", `{"avatar_size":160,"lan":"[\"example\"]","nearby":"[]"}`, "", 12261, func(c *Client) error { return contractErr(c.Friend.SameMACs(ctx, []string{"example"})) }},
		{"/api/lan/leave", "GET", "-", "", 12262, func(c *Client) error { return c.Friend.LeaveLAN(ctx) }},
		{"/api/message/sticker/category/list", "GET", "", "", 11155, func(c *Client) error { return contractErr(c.Sticker.ListCategories(ctx, 1)) }},
		{"/api/message/sticker/category/list/v2", "GET", "", "", 12020, func(c *Client) error { return contractErr(c.Sticker.ListCategoriesV2(ctx, 1)) }},
		{"/api/message/sticker/recommended", "GET", "-", "", 11748, func(c *Client) error { return contractErr(c.Sticker.ListRecommended(ctx)) }},
		{"/api/message/sticker/search", "GET", `{"keyword":"mèo","limit":10,"srcType":0,"imei":"fixture"}`, "", 11747, func(c *Client) error { return contractErr(c.Sticker.Search(ctx, "mèo", 9, 0)) }},
		{"/api/message/giphy/cates", "GET", `{"offset":0,"limit":10}`, "", 11294, func(c *Client) error { return contractErr(c.Sticker.GiphyCategories(ctx)) }},
		{"/api/transfer/conf", "GET", "-", "", 15309, func(c *Client) error { return contractErr(c.Transfer.GetConfig(ctx)) }},
		{"/api/transfer/list", "GET", `{"page":0,"limit":10}`, "", 15298, func(c *Client) error { return contractErr(c.Transfer.ListAccounts(ctx)) }},
		{"/api/prodcatalog/catalog/list", "POST", `{"version_list_catalog":0,"limit":20,"last_product_id":-1,"page":0}`, "", 12038, func(c *Client) error { return contractErr(c.Catalog.ListCatalogs(ctx, CatalogListReq{})) }},
		{"/api/prodcatalog/product/list", "POST", `{"catalog_id":"12","limit":100,"last_product_id":"-1","version_catalog":0,"page":0}`, "", 12039, func(c *Client) error {
			return contractErr(c.Catalog.ListProducts(ctx, ProductListReq{CatalogID: "12"}))
		}},
		{"/api/prodcatalog/product/delete", "POST", `{"catalog_id":"12","product_id":"17"}`, "", 12042, func(c *Client) error { return contractErr(c.Catalog.DeleteProduct(ctx, "17", "12")) }},
		{"/api/cm/getrecentv2", "GET", history, "", 12506, func(c *Client) error { return contractErr(c.Cloud.GetRecentV2(ctx, page)) }},
		{"/api/cm/getoldv2", "GET", history, "", 12507, func(c *Client) error { return contractErr(c.Cloud.GetOldV2(ctx, page)) }},
		{"/api/cm/rgetv2", "GET", `{"groupId":"42","globalMsgId":"0","count":50,"msgIds":[],"msgJump":1,"src":-1}`, "", 12508, func(c *Client) error { return contractErr(c.Cloud.RangeGetV2(ctx, page)) }},
		{"/api/cm/rgetv2", "GET", `{"groupId":"42","globalMsgId":"1","count":9,"msgIds":["3"],"isOA":1,"msgJump":0,"src":-1}`, "", 12508, func(c *Client) error {
			return contractErr(c.Cloud.RangeGetV2(ctx, map[string]any{"groupId": "g42", "globalMsgId": "1", "count": 9, "localMsgIds": []string{"3"}, "isOA": true, "msgJump": false, "src": 0}))
		}},
		{"/api/cm/getpath", "GET", `{"groupId":"42","globalMsgId":0,"count":50,"reverse":0}`, "", 12504, func(c *Client) error { return contractErr(c.Cloud.GetPath(ctx, page)) }},
		{"/api/cm/getpath", "GET", `{"groupId":"42","ownerId":"2","cliMsgId":"3","globalMsgId":"4","reverse":0}`, "0", 12504, func(c *Client) error {
			return contractErr(c.Cloud.GetPath(ctx, map[string]any{"groupId": "42", "ownerId": "2", "cliMsgId": "3", "globalMsgId": "4"}))
		}},
		{"/api/cm/mget", "GET", `{"groupIds":["42"]}`, "3", 12503, func(c *Client) error {
			return contractErr(c.Cloud.MultiGet(ctx, map[string]any{"groupIds": []string{"42"}, "nretry": 3}))
		}},
		{"/api/message/get_crossdb", "GET", `{"pc_name":"test-pc","sync_session":"example"}`, "0", 12412, func(c *Client) error {
			return contractErr(c.Cloud.GetCrossDB(ctx, map[string]any{"sync_session": "example"}))
		}},
		{"/api/message/gif", "POST", `{"clientId":"12","toid":"34","thumb":"thumb","href":"gif","width":4,"height":5,"src":0,"msg":"","type":0,"ttl":0}`, "", 11292, func(c *Client) error {
			return contractErr(c.Message.SendGIF(ctx, SendGIFReq{ToUID: "34", ClientID: "12", ThumbURL: "thumb", HDURL: "gif", Width: 4, Height: 5}))
		}},
		{"/api/group/gif", "POST", `{"clientId":"12","grid":"34","visibility":1,"thumb":"thumb","href":"gif","width":4,"height":5,"src":0,"msg":"","type":0,"ttl":0}`, "", 11194, func(c *Client) error {
			return contractErr(c.Group.SendGIF(ctx, GroupGIFReq{GroupID: "g34", ClientID: "12", ThumbURL: "thumb", HDURL: "gif", Width: 4, Height: 5, Visibility: 1}))
		}},
		{"/api/message/gif", "POST", `{"clientId":"12","toid":"34","thumb":"thumb","href":"gif","width":4,"height":5,"src":2,"msg":"","type":0,"ttl":0,"contentId":"0034"}`, "", 11292, func(c *Client) error {
			return contractErr(c.Message.SendGIF(ctx, SendGIFReq{ToUID: "34", ClientID: "12", ThumbURL: "thumb", HDURL: "gif", Width: 4, Height: 5, ZSource: 2, ContentID: json.RawMessage(`"0034"`)}))
		}},
		{"/api/group/gif", "POST", `{"clientId":"12","grid":"34","visibility":1,"thumb":"thumb","href":"gif","width":4,"height":5,"src":2,"msg":"","type":0,"ttl":0,"contentId":945}`, "", 11194, func(c *Client) error {
			return contractErr(c.Group.SendGIF(ctx, GroupGIFReq{GroupID: "g34", ClientID: "12", ThumbURL: "thumb", HDURL: "gif", Width: 4, Height: 5, Visibility: 1, ZSource: 2, ContentID: json.RawMessage("945")}))
		}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			var count atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count.Add(1)
				if r.Method != tc.method || r.URL.Path != tc.path || r.Header.Get("nretry") != tc.retry {
					t.Errorf("method/path/nretry: %s %s %q", r.Method, r.URL.Path, r.Header.Get("nretry"))
				}
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				q := r.URL.Query()
				if q.Get("zpw_ver") != "700" || q.Get("zpw_type") != "31" {
					t.Error("missing common query")
				}
				q.Del("zpw_ver")
				q.Del("zpw_type")
				if tc.cmd == 11139 {
					if q.Get("os") != profileOSCode() {
						t.Error("missing platform")
					}
					q.Del("os")
				}
				if tc.cmd == 12506 || tc.cmd == 12507 || tc.cmd == 12508 {
					if q.Get("nretry") != "0" {
						t.Errorf("missing nretry=0 query on cmd %d: %v", tc.cmd, q)
					}
					q.Del("nretry")
				}
				if tc.params == "-" {
					if len(q) != 0 || len(r.PostForm) != 0 {
						t.Error("wanted common query only")
					}
				} else {
					params := q
					if tc.method == "POST" && tc.cmd != 11194 && tc.cmd != 11292 {
						if len(q) != 0 {
							t.Error("unexpected query fields")
						}
						params = r.PostForm
					} else if len(r.PostForm) != 0 {
						t.Error("unexpected body fields")
					}
					if len(params) != 1 || len(params["params"]) != 1 {
						t.Error("expected a single params field")
					}
					plain, err := crypto.DecryptSessionString(params.Get("params"), serviceTestSessionKey)
					if err != nil {
						t.Error(err)
					} else if tc.params == "" {
						if len(plain) != 0 {
							t.Error("expected zero bytes")
						}
					} else {
						checkWireJSON(t, plain, tc.params)
					}
				}
				fmt.Fprint(w, `{"error_code":-42}`)
			}))
			defer server.Close()
			c := newServiceTestClient(t, server.URL)
			defer c.Close()
			c.registry.SetVersions(700, 31, 24)
			c.http.SetIdentity("fixture", "test-pc", 1)
			c.http.SetLanguage("vi")
			c.session.SelfID = "42"
			err := tc.call(c)
			var api *APIError
			if count.Load() != 1 || !errors.As(err, &api) || api.ServiceCode != tc.cmd || api.ErrorCode != -42 {
				t.Fatalf("requests=%d error=%v", count.Load(), err)
			}
		})
	}
	if len(page) != 1 || page["groupId"] != "g42" {
		t.Fatal("mutated caller's map")
	}
}

func TestPlainSettingsForms(t *testing.T) {
	const comment = "Xin chào +/%?&=!'()*"
	var n atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		switch r.URL.Path {
		case "/api/feedback":
			want := url.Values{"description": {comment}, "zpw_ver": {"700"}, "zpw_type": {"31"}}
			if r.Method != "POST" || r.URL.RawQuery != "" || !reflect.DeepEqual(r.PostForm, want) {
				t.Errorf("feedback fields: %v", r.Form)
			}
		case "/api/setting/rating":
			want := url.Values{"type": {"31"}, "client_version": {"700"}, "imei": {"fixture"}, "rating": {"5"}, "question_id": {"7"}, "comment": {comment}}
			if r.Method != "GET" || !reflect.DeepEqual(r.URL.Query(), want) {
				t.Errorf("rating fields: %v", r.Form)
			}
		default:
			t.Errorf("wrong path %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"error_code":0,"data":{}}`)
	}))
	defer s.Close()
	c := newServiceTestClient(t, s.URL)
	defer c.Close()
	c.registry.SetVersions(700, 31, 24)
	c.http.SetIdentity("fixture", "test-pc", 1)
	payload := map[string]any{"description": comment, "rating": 5, "question_id": 7, "comment": comment, "unrelated": "ignored"}
	if _, err := c.Setting.Rating(t.Context(), payload); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Setting.SendFeedback(t.Context(), payload); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Setting.SendFeedback(t.Context(), nil); err == nil || n.Load() != 2 {
		t.Fatal("bad request count or missing description accepted")
	}
}

func TestEncryptedStatusHandling(t *testing.T) {
	for _, tc := range []struct {
		name, plain, field string
		outer, code        int
		want               string
		invalid            bool
	}{
		{"pending", `{"error_code":1,"data":{"chunkId":2}}`, "chunkContent", 0, 0, `{"chunkId":2}`, false},
		{"accepted", `{"error_code":220,"data":{"chunkId":3}}`, "chunkContent", 0, 0, `{"chunkId":3}`, false},
		{"outer", `{"error_code":0,"data":{}}`, "chunkContent", 220, 220, "", false},
		{"no data", `{"error_code":1,"data":null}`, "chunkContent", 0, 1, "null", false},
		{"backup", `{"error_code":220,"data":{"chunkId":3}}`, "chunkContent", 0, 220, `{"chunkId":3}`, false},
		{"invalid ack", `{"error_code":1,"data":false}`, "chunkContent", 0, 1, "false", false},
		{"other multipart", `{"error_code":220,"data":{}}`, "fileContent", 0, 220, "{}", false},
		{"ordinary", `{"error_code":1,"data":{}}`, "", 0, 1, "{}", false},
		{"other code", `{"error_code":220,"data":{}}`, "", 0, 220, "{}", false},
		{"rate limit", `{"error_code":112,"error_message":"busy","data":{"retry":true}}`, "", 0, 112, `{"retry":true}`, false},
		{"business object", `{"act":"done","reqId":"1","data":{"n":2}}`, "", 0, 0, `{"act":"done","reqId":"1","data":{"n":2}}`, false},
		{"malformed", `{"data":`, "", 0, 0, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			encrypted, err := crypto.EncryptSessionString(tc.plain, serviceTestSessionKey)
			if err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"error_code":%d,"data":%q}`, tc.outer, encrypted)
			}))
			defer server.Close()
			c := newServiceTestClient(t, server.URL)
			defer c.Close()
			var raw json.RawMessage
			if tc.field == "" {
				raw, err = c.Friend.ListSentRequests(t.Context())
			} else {
				var env *httpclient.Envelope
				env, err = c.http.SessionPostMultipart(t.Context(), endpoints.DomainFile, "/fixture", nil, nil, httpclient.MultipartFile{AcceptChunkAck: tc.name != "backup", FieldName: tc.field, Content: []byte("fixture")})
				if err == nil {
					err = checkEnvelope(env, 42)
					raw = env.Data
				}
			}
			if tc.invalid {
				if err == nil {
					t.Fatal("invalid JSON accepted")
				}
				return
			}
			if tc.code != 0 {
				var api *APIError
				if !errors.As(err, &api) || api.ErrorCode != tc.code {
					t.Fatalf("wrong status: %v", err)
				}
				if tc.code == 112 && (api.Message != "busy" || api.ServiceCode != 12203) {
					t.Error("lost error context")
				}
				raw = api.Data
			} else if err != nil {
				t.Fatal(err)
			}
			if tc.want != "" && string(raw) != tc.want {
				t.Errorf("data=%s", raw)
			}
		})
	}
}

func TestPCEnterpriseCallSite(t *testing.T) {
	var count atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		if r.Method != "POST" || r.URL.Path != "/api/enterprise/loginEmailPassword" || r.URL.RawQuery != "" {
			t.Errorf("wrong request %s %s", r.Method, r.URL.Path)
		}
		fmt.Fprint(w, `{"error_code":-42}`)
	}))
	defer s.Close()
	c := newServiceTestClient(t, s.URL)
	defer c.Close()
	_, err := c.Auth.LoginEnterprise(t.Context(), LoginEnterpriseReq{})
	var api *APIError
	if count.Load() != 1 || !errors.As(err, &api) || api.ServiceCode != 11177 || api.ErrorCode != -42 {
		t.Fatalf("wrong status %v", err)
	}
}

func TestPCPhonebookQueries(t *testing.T) {
	var n atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		q := r.URL.Query()
		if r.Method != "GET" || q.Get("src") != "2" || len(q) != 4 {
			t.Errorf("unexpected phonebook query %s %v", r.Method, q)
		}
		switch r.URL.Path {
		case "/api/social/friend/phonebook":
			if q.Get("lastTimeReq") != "17" || q.Has("params") {
				t.Error("wrong plain query")
			}
		case "/api/social/friend/phonebook/v2":
			raw, err := crypto.DecryptSessionString(q.Get("params"), serviceTestSessionKey)
			if err != nil {
				t.Error(err)
			} else {
				checkWireJSON(t, raw, `{"phonebook_version":3}`)
			}
		default:
			t.Error("wrong route")
		}
		fmt.Fprint(w, `{"error_code":0,"data":{}}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	input := map[string]any{"lastTimeReq": 17, "src": 2, "phonebook_version": 3, "unrelated": "ignored"}
	if _, err := c.Profile.GetPhonebook(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Profile.GetPhonebookV2(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	if n.Load() != 2 {
		t.Errorf("requests=%d", n.Load())
	}
}

func TestPCEncryptedChunkSequence(t *testing.T) {
	var n atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seq := n.Add(1)
		if r.Method != "POST" || r.URL.Path != "/api/message/asyncfile/upload" || r.URL.Query().Get("type") != "2" {
			t.Error("wrong file upload route")
		}
		file, header, err := r.FormFile("chunkContent")
		if err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		defer file.Close()
		if header.Filename != "f.bin" || seq == 1 && header.Size != 2<<20 || seq == 2 && header.Size != 1 {
			t.Errorf("chunk %d length %d", seq, header.Size)
		}
		plain, err := crypto.DecryptSessionString(r.URL.Query().Get("params"), serviceTestSessionKey)
		if err != nil {
			t.Error(err)
		}
		var req struct {
			ChunkID, TotalChunk int
			ClientID            json.RawMessage
		}
		if json.Unmarshal(plain, &req) != nil || int(seq) != req.ChunkID || req.TotalChunk != 2 || string(req.ClientID) != "123" {
			t.Errorf("wrong chunk parameters %s", plain)
		}
		inner := `{"error_code":220,"data":{"chunkId":1}}`
		if seq == 2 {
			inner = `{"error_code":1,"data":{"chunkId":2,"fileId":"456","url":"https://example.invalid/file"}}`
		}
		encoded, err := crypto.EncryptSessionString(inner, serviceTestSessionKey)
		if err != nil {
			t.Error(err)
		}
		fmt.Fprintf(w, `{"error_code":0,"data":%q}`, encoded)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	req := UploadChunkReq{TargetID: "42", ClientID: "123", FileName: "f.bin", Content: make([]byte, (2<<20)+1)}
	data, err := c.File.UploadAsyncChunk(t.Context(), req)
	if err != nil || n.Load() != 2 || fieldString(data, "fileId") != "456" {
		t.Fatalf("chunk sequence: calls=%d data=%s err=%v", n.Load(), data, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.File.UploadAsyncChunk(ctx, req); !errors.Is(err, context.Canceled) || n.Load() != 2 {
		t.Fatalf("cancelled upload: %v, calls=%d", err, n.Load())
	}
}
