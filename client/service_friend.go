package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

type FriendService struct {
	client *Client
}

type FriendRequestReq struct {
	ToUID   model.ID
	Message string
	ReqSrc  int
}

type FriendBlockListReq struct {
	Page    int
	Count   int
	Version int
	LastID  string
}

// NormalizeVNPhone normalizes Vietnamese phone numbers to Zalo's E.164-without-plus
// format (e.g. "0901 234 567" -> "84901234567", "+84-901-234-567" -> "84901234567").
// Non-phone lookup keys (containing letters or other symbols) are returned trimmed unchanged.
func NormalizeVNPhone(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	var digits strings.Builder
	digits.Grow(len(trimmed))
	for i, r := range trimmed {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case r == '+' && i == 0:
		case r == ' ' || r == '-' || r == '.' || r == '(' || r == ')':
		default:
			return trimmed
		}
	}
	d := digits.String()
	if d == "" {
		return trimmed
	}
	if len(d) == 10 && strings.HasPrefix(d, "0") {
		return "84" + d[1:]
	}
	return d
}

func (s *FriendService) GetProfile(ctx context.Context, phone string, reqSrc int) (*model.UserProfile, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	normalized := NormalizeVNPhone(phone)
	if normalized == "" {
		return nil, errors.New("zalo: phone or search key is required")
	}
	imei, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"phone": normalized, "avatar_size": 240, "language": language,
		"imei": imei,
	}
	if reqSrc != 0 {
		payload["reqSrc"] = reqSrc
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriend, "/api/friend/profile/get", 11420, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11420); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var prof model.UserProfile
	if err := json.Unmarshal(data, &prof); err != nil {
		return nil, fmt.Errorf("zalo: decode friend profile: %w", err)
	}
	prof.Raw = append(json.RawMessage(nil), data...)
	return &prof, nil
}

func (s *FriendService) MultiGetProfiles(ctx context.Context, phones []string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	normalized := make([]string, len(phones))
	for i, p := range phones {
		normalized[i] = NormalizeVNPhone(p)
	}
	_, _, language, _ := s.client.http.Identity()
	payload := map[string]any{"phones": normalized, "avatar_size": 240, "language": language}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriend, "/api/friend/profile/multiget", 11440, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11440); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) MultiGetContexts(ctx context.Context, uids []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	payload := map[string]any{"fids": model.StringsFromIDs(uids), "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/context/multiget", 11442, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11442); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) SearchByUsername(ctx context.Context, username string) (*model.UserProfile, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	if username == "" {
		return nil, errors.New("zalo: username is required")
	}
	payload := map[string]any{"user_name": username, "avatar_size": 240}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriend, "/api/friend/search/by-user-name", 10004, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 10004); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var prof model.UserProfile
	if err := json.Unmarshal(data, &prof); err != nil {
		return nil, fmt.Errorf("zalo: decode searched profile: %w", err)
	}
	prof.Raw = append(json.RawMessage(nil), data...)
	return &prof, nil
}

func (s *FriendService) SendRequest(ctx context.Context, req FriendRequestReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	if req.ToUID.IsEmpty() {
		return nil, errors.New("zalo: recipient UID is required")
	}
	src := req.ReqSrc
	if src == 0 {
		src = -1
	}
	imei, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"toid": req.ToUID, "msg": req.Message, "reqsrc": src,
		"imei": imei, "language": language,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/sendreq", 11424, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11424); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) Accept(ctx context.Context, uid model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	if uid.IsEmpty() {
		return errors.New("zalo: friend UID is required")
	}
	_, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/accept", 11427, map[string]any{"fid": uid, "language": language}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11427)
}

func (s *FriendService) Reject(ctx context.Context, uid model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	if uid.IsEmpty() {
		return errors.New("zalo: friend UID is required")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/reject", 11428, map[string]any{"fid": uid}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11428)
}

func (s *FriendService) UndoRequest(ctx context.Context, uid model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	if uid.IsEmpty() {
		return errors.New("zalo: friend UID is required")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/undo", 11441, map[string]any{"fid": uid}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11441)
}

func (s *FriendService) GetRequestStatus(ctx context.Context, uid model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriend, "/api/friend/reqstatus", 11430, map[string]any{"fid": uid, "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11430); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) ListSentRequests(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriend, "/api/friend/requested/list", 12203, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12203); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) Remove(ctx context.Context, uid model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	if uid.IsEmpty() {
		return errors.New("zalo: friend UID is required")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/remove", 11423, map[string]any{"fid": uid, "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11423)
}

func (s *FriendService) UpdateCloseFriend(ctx context.Context, uid model.ID, isClose bool) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	val := 0
	if isClose {
		val = 1
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/closefr/update", 11421, map[string]any{"fids": []string{uid.String()}, "action": val}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11421)
}

func (s *FriendService) GetRelatedGroups(ctx context.Context, uids []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	encoded, err := json.Marshal(model.StringsFromIDs(uids))
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/group/related", 11439, map[string]any{"friend_ids": string(encoded), "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11439); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) ListRecommendsV2(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriend, "/api/friend/recommendsv2/list", 11437, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11437); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) RemoveRecommend(ctx context.Context, uid model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/recommends/remove", 11432, map[string]any{"uid": uid, "src": 0}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11432)
}

func (s *FriendService) RemoveRecommendV2(ctx context.Context, uids []model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	var uidArg any = model.StringsFromIDs(uids)
	if len(uids) == 1 {
		uidArg = uids[0].String()
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/recommendsv2/remove", 11438, map[string]any{"uid": uidArg, "src": 0, "type": 0}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11438)
}

func (s *FriendService) ReadRequests(ctx context.Context, uids []model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/recommendsv2/read-requests", 12232, map[string]any{"uids_seen": model.StringsFromIDs(uids)}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12232)
}

func (s *FriendService) ReadContactTab(ctx context.Context, lastSeenTS int64) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/read-contact-tab", 12231, map[string]any{"ts": lastSeenTS}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12231)
}

func (s *FriendService) GetLastReadContactTab(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainFriend, "/api/friend/last-read-contact-tab", 12230, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12230); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) Block(ctx context.Context, uid model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/block", 11422, map[string]any{"fid": uid.StripGroupPrefix(), "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11422)
}

func (s *FriendService) Unblock(ctx context.Context, uid model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/unblock", 11433, map[string]any{"fid": uid.StripGroupPrefix(), "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11433)
}

func (s *FriendService) ListBlockedV2(ctx context.Context, req FriendBlockListReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	count := req.Count
	if count <= 0 {
		count = 50
	}
	payload := map[string]any{
		"page": page, "count": count, "avatar": 75,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriend, "/api/friend/blocklistv2", 11429, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11429); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) BlockFeed(ctx context.Context, uid model.ID, block bool) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	val := 0
	if block {
		val = 1
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/feed/block", 12204, map[string]any{"fid": uid, "isBlockFeed": val, "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12204)
}

func (s *FriendService) MultiGetQR(ctx context.Context, uids []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriend, "/api/friend/mget-qr", 12128, map[string]any{"fids": model.StringsFromIDs(uids)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12128); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) GetLANStatus(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriendLAN, "/api/lan/status", 12264, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12264); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) ListLANFriends(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriendLAN, "/api/lan/friends", 12260, map[string]any{"avatar_size": profileAvatarSize}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12260); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) SubmitLAN(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriendLAN, "/api/lan/submit", 12263, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12263); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *FriendService) LeaveLAN(ctx context.Context) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: friend service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainFriendLAN, "/api/lan/leave", 12262, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12262)
}

// SameMACs supplies the LAN list and an empty nearby list.
func (s *FriendService) SameMACs(ctx context.Context, macs []string) (json.RawMessage, error) {
	return s.SameMACsNearby(ctx, macs, nil)
}

// SameMACsNearby sends the two lists as JSON strings inside the encrypted object.
func (s *FriendService) SameMACsNearby(ctx context.Context, lan, nearby []string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: friend service is unavailable")
	}
	encode := func(values []string) string {
		if values == nil {
			return "[]"
		}
		raw, _ := json.Marshal(values)
		return string(raw)
	}
	payload := map[string]any{"avatar_size": profileAvatarSize, "lan": encode(lan), "nearby": encode(nearby)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFriendLAN, "/api/lan/samemacs", 12261, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12261); err != nil {
		return nil, err
	}
	return env.Data, nil
}
