package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

const profileAvatarSize = 160

func profileOSCode() string {
	switch httpclient.DefaultPlatformName() {
	case "darwin":
		return "6"
	case "win32":
		return "7"
	case "linux":
		return "8"
	default:
		return "0"
	}
}

type ProfileService struct {
	client *Client
}

type UpdateProfileReq struct {
	Name   string
	DOB    string
	Gender int
	Biz    map[string]any
}

type UploadAvatarReq struct {
	FileName   string
	Content    []byte
	AvatarSize int
	ClientID   string
	MetaData   string
}

type SetMuteReq struct {
	TargetID  model.ID
	Duration  int64
	Action    int
	StartTime int64
	MuteType  int
}

func (s *ProfileService) GetMe(ctx context.Context) (*model.AccountInfo, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	payload := map[string]any{"avatar_size": profileAvatarSize, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/me-v2", 11139, payload, map[string]string{"os": profileOSCode()})
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11139); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	target := data
	var wrapped struct {
		Profile json.RawMessage `json:"profile"`
	}
	if json.Unmarshal(data, &wrapped) == nil {
		if trimmed := bytes.TrimSpace(wrapped.Profile); len(trimmed) > 0 && trimmed[0] == '{' {
			target = trimmed
		}
	}
	var info model.AccountInfo
	if err := json.Unmarshal(target, &info); err != nil {
		return nil, fmt.Errorf("zalo: decode account info: %w", err)
	}
	info.Raw = append(json.RawMessage(nil), data...)
	if info.UID.IsEmpty() || info.UID == s.client.SelfID() {
		s.client.setBroadcastProfile(target)
	}
	return &info, nil
}

func (s *ProfileService) Update(ctx context.Context, req UpdateProfileReq) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	_, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	profJSON, err := json.Marshal(map[string]any{
		"name":   req.Name,
		"dob":    req.DOB,
		"gender": req.Gender,
	})
	if err != nil {
		return err
	}
	bizMap := req.Biz
	if bizMap == nil {
		bizMap = map[string]any{}
	}
	bizJSON, err := json.Marshal(bizMap)
	if err != nil {
		return err
	}
	payload := map[string]any{
		"profile":  string(profJSON),
		"biz":      string(bizJSON),
		"language": language,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/profile/update", 12075, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12075)
}

func (s *ProfileService) UploadAvatar(ctx context.Context, req UploadAvatarReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	if len(req.Content) == 0 {
		return nil, errors.New("zalo: avatar content is required")
	}
	avSize := req.AvatarSize
	if avSize <= 0 {
		avSize = 120
	}
	cid := req.ClientID
	if cid == "" {
		cid = fmt.Sprintf("%s%d", s.client.SelfID(), time.Now().UnixMilli())
	}
	_, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"avatarSize": avSize,
		"clientId":   cid,
		"language":   language,
		"metaData":   req.MetaData,
	}
	env, err := s.client.http.SessionPostMultipart(ctx, endpoints.DomainFile, "/api/profile/upavatar", payload, nil, httpclient.MultipartFile{
		FieldName: "fileContent",
		FileName:  req.FileName,
		Content:   req.Content,
	})
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11819); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetAvatar(ctx context.Context, uid model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/avatar", 11860, map[string]any{"fid": uid, "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11860); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetAvatarURL(ctx context.Context, uids []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	payload := map[string]any{
		"friend_ids":  model.StringsFromIDs(uids),
		"avatar_size": profileAvatarSize,
		"srcReq":      -1,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/profile/avatar-url", 12153, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12153); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) ListAvatars(ctx context.Context, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	if page < 0 {
		page = 0
	}
	if count <= 0 {
		count = 50
	}
	payload := map[string]any{"page": page, "albumId": "0", "count": count, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/avatar-list", 12451, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12451); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) DeleteAvatars(ctx context.Context, photoIDs []string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	photos := make([]map[string]string, len(photoIDs))
	for i, id := range photoIDs {
		photos[i] = map[string]string{"photoId": id}
	}
	encoded, err := json.Marshal(photos)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"delPhotos": string(encoded), "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/del-avatars", 12452, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12452); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) ReuseAvatar(ctx context.Context, photoID string, postSocial int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	if postSocial != 0 {
		postSocial = 1
	}
	payload := map[string]any{"photoId": photoID, "isPostSocial": postSocial, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/reuse-avatar", 12453, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12453); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) SetStatus(ctx context.Context, status string) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/profile/status", 11291, map[string]any{"status": status}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11291)
}

func (s *ProfileService) SetMode(ctx context.Context, status int) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/mode", 11865, map[string]any{"mode": status}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11865)
}

func (s *ProfileService) GetExtra(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	return s.GetExtraFor(ctx, s.client.SelfID())
}

func (s *ProfileService) GetExtraFor(ctx context.Context, uid model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	if uid.IsEmpty() {
		return nil, errors.New("zalo: profile UID is required")
	}
	payload := map[string]any{"profile_id": uid, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/extra", 11864, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11864); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) UpdateLanguage(ctx context.Context, language string) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/updatelang", 11289, map[string]any{"language": strings.ToUpper(language)}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11289)
}

// Zalo PC active/online presence status codes sent in WS cmd=4 ("at") and
// GET /api/social/profile/ping ("status").
const (
	ActiveStatusBackground      = 0 // on login / OS resume in background
	ActiveStatusKeepForeground  = 1 // periodic 60s ping in foreground / on send message
	ActiveStatusFirstForeground = 2 // on window focus gained / app unlock
	ActiveStatusToBackground    = 3 // v1 foreground -> background
	ActiveStatusKeepBackground  = 4 // periodic 60s ping while unfocused but PC active
)

func (s *ProfileService) Ping(ctx context.Context) error {
	return s.PingWithStatus(ctx, ActiveStatusKeepForeground)
}

// PingWithStatus sends an HTTP online-presence heartbeat to
// GET /api/social/profile/ping (cmd 11142) with the given Zalo active status.
func (s *ProfileService) PingWithStatus(ctx context.Context, status int) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	payload := map[string]any{"status": status, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/ping", 11142, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11142)
}

// PingActive marks the user online matching Zalo PC's dual transport:
// tries WebSocket cmd=4, subCmd=1 ({"at": status, "reqId": "cmd_4"}) first
// and automatically falls back to HTTP GET /api/social/profile/ping.
func (s *ProfileService) PingActive(ctx context.Context, status int) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := s.client.requestSocketSub(ctx, ws.CmdPingActive, ws.SubKeepAlive, map[string]any{"at": status}, 5*time.Second); err == nil {
		return nil
	} else if ctx.Err() != nil {
		return ctx.Err()
	}
	return s.PingWithStatus(ctx, status)
}

func (s *ProfileService) Deactive(ctx context.Context) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	payload := map[string]any{"imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/deactive", 11143, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11143)
}

// DeactiveV2 marks the user offline/inactive using Zalo PC's v2 deactive payload
// (GET /api/social/profile/deactive, cmd 11143, {"status": 0, "imei": imei}).
func (s *ProfileService) DeactiveV2(ctx context.Context) error {
	return s.DeactiveWithStatus(ctx, 0)
}

// DeactiveWithStatus sends GET /api/social/profile/deactive (cmd 11143) with an
// explicit status code alongside the device IMEI.
func (s *ProfileService) DeactiveWithStatus(ctx context.Context, status int) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	payload := map[string]any{"status": status, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/deactive", 11143, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11143)
}

func (s *ProfileService) GetLastOnline(ctx context.Context, uid model.ID, convType int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	if convType == 0 {
		convType = 1
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/lastOnline", 12090, map[string]any{"uid": uid, "conv_type": convType, "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12090); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetOnlineFriends(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/friend/onlines", 11290, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11290); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetActivePCWeb(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainProfile, "/api/social/friend/active-pcweb", 12072, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12072); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetFriends(ctx context.Context, page int, count int, version int) ([]model.UserProfile, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	if page <= 0 {
		page = 1
	}
	if count <= 0 {
		count = 20000
	}
	imei, _, _, _ := s.client.http.Identity()
	payload := map[string]any{
		"incInvalid": 1, "page": page, "count": count, "avatar_size": profileAvatarSize,
		"actiontime": 0, "imei": imei,
	}
	var query map[string]string
	if version != 0 {
		query = map[string]string{"init": "1"}
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/friend/getfriends", 11137, payload, query)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11137); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var list []model.UserProfile
	if err := json.Unmarshal(data, &list); err == nil {
		return list, nil
	}
	var wrapper struct {
		Data []model.UserProfile `json:"data"`
	}
	if err := json.Unmarshal(env.Data, &wrapper); err != nil {
		return nil, fmt.Errorf("zalo: decode friend list: %w", err)
	}
	return wrapper.Data, nil
}

func (s *ProfileService) VerifyFriend(ctx context.Context, uid model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	imei, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"phonebook_version":   0,
		"friend_pversion_map": []string{uid.String() + "_0"},
		"avatar_size":         profileAvatarSize,
		"language":            language,
		"imei":                imei,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/friend/verify", 11138, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11138); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetCloseFriends(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainProfile, "/api/social/friend/getclosedfriends", 11141, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11141); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetProfilesV2(ctx context.Context, friendVersionMap []string, phonebookVersion int64) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	imei, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"phonebook_version":   phonebookVersion,
		"friend_pversion_map": friendVersionMap,
		"avatar_size":         profileAvatarSize,
		"language":            language,
		"show_online_status":  1,
		"imei":                imei,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/friend/getprofiles/v2", 11140, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11140); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetMiniProfiles(ctx context.Context, uids []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	payload := map[string]any{
		"friend_ids":  model.StringsFromIDs(uids),
		"avatar_size": profileAvatarSize,
		"incInvalid":  1,
		"srcReq":      -1,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/friend/getminiprofiles", 12134, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12134); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetGroupMembers(ctx context.Context, friendVersionMap []string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/group/members", 12030, map[string]any{"friend_pversion_map": friendVersionMap}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12030); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetPhonebook(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	query := map[string]string{"lastTimeReq": "0"}
	if value := payload["lastTimeReq"]; value != nil {
		query["lastTimeReq"] = fmt.Sprint(value)
	}
	if src, err := strconv.Atoi(fmt.Sprint(payload["src"])); err == nil && src > 0 {
		query["src"] = strconv.Itoa(src)
	}
	env, err := s.client.http.SessionGet(ctx, endpoints.DomainProfile, "/api/social/friend/phonebook", nil, query)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11862); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetPhonebookV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	version := payload["phonebook_version"]
	if version == nil {
		version = 0
	}
	var query map[string]string
	if src, err := strconv.Atoi(fmt.Sprint(payload["src"])); err == nil && src > 0 {
		query = map[string]string{"src": strconv.Itoa(src)}
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/friend/phonebook/v2", 12428, map[string]any{"phonebook_version": version}, query)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12428); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) SetMute(ctx context.Context, req SetMuteReq) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	startTime := req.StartTime
	if startTime == 0 {
		startTime = time.Now().Unix()
	}
	muteType := req.MuteType
	if muteType == 0 {
		muteType = 1
		if strings.HasPrefix(req.TargetID.String(), model.GroupIDPrefix) {
			muteType = 2
		}
	}
	payload := map[string]any{
		"toid": req.TargetID.StripGroupPrefix(), "duration": req.Duration, "action": req.Action,
		"startTime": startTime, "muteType": muteType, "imei": identityIMEI(s.client),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/profile/setmute", 11288, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11288)
}

func (s *ProfileService) GetMute(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/getmute", 11280, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11280); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetRank(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	return s.GetRankFor(ctx, s.client.SelfID())
}

func (s *ProfileService) GetRankFor(ctx context.Context, uid model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	if uid.IsEmpty() {
		return nil, errors.New("zalo: profile UID is required")
	}
	payload := map[string]any{"profile_id": uid, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/getrank", 12012, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12012); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) ChangeFgToBg(ctx context.Context, statusType int) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPost(ctx, endpoints.DomainProfile, "/api/social/profile/changefgtobg", nil, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12135)
}

func (s *ProfileService) GetVerificationStatus(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainProfile, "/api/social/profile/verification/status", 12150, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12150); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) PushEkycOA(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/ekyc/push-oa", 12151, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12151); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) BlockOA(ctx context.Context, oaID model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/oa/block", 12681, map[string]any{"oaid": oaID}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12681)
}

func (s *ProfileService) UnblockOA(ctx context.Context, oaID model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/oa/unblock", 12682, map[string]any{"oaid": oaID}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12682)
}

func (s *ProfileService) ConvertOAID(ctx context.Context, oaID model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	payload := map[string]any{"oa_ids": []string{oaID.String()}}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/oa/convertid", 11863, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11863); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// ConvertOAIDs resolves one or more Official Account IDs via GET
// /api/social/oa/convertid (cmd 11863, compact-app-pc.pretty.js:303507-303509,
// 601099-601109), stripping any leading "o" deep-link prefix and returning a
// map of requested OA ID -> resolved conversation/user ID.
func (s *ProfileService) ConvertOAIDs(ctx context.Context, oaIDs []string) (map[string]model.ID, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	cleaned := make([]string, 0, len(oaIDs))
	seen := make(map[string]struct{}, len(oaIDs))
	for _, raw := range oaIDs {
		id := strings.TrimSpace(raw)
		if strings.HasPrefix(id, "o") || strings.HasPrefix(id, "O") {
			id = strings.TrimSpace(id[1:])
		}
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		cleaned = append(cleaned, id)
	}
	if len(cleaned) == 0 {
		return map[string]model.ID{}, nil
	}
	payload := map[string]any{"oa_ids": cleaned}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/oa/convertid", 11863, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11863); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	out := make(map[string]model.ID, len(cleaned))
	var rawMap map[string]model.ID
	if err := json.Unmarshal(data, &rawMap); err == nil {
		for k, v := range rawMap {
			if !v.IsEmpty() {
				out[k] = v
			}
		}
		return out, nil
	}
	// Fallback when server wraps map entries as objects or mixed JSON values.
	var anyMap map[string]json.RawMessage
	if err := json.Unmarshal(data, &anyMap); err != nil {
		return nil, fmt.Errorf("zalo: decode convert OA IDs response: %w", err)
	}
	for k, v := range anyMap {
		var id model.ID
		if json.Unmarshal(v, &id) == nil && !id.IsEmpty() {
			out[k] = id
		}
	}
	return out, nil
}

// GetOAInfo fetches Official Account profile details (type, verified status,
// oaInfo metadata, and oa_status.blocked) using Real Zalo PC's exact endpoint
// POST /api/social/friend/getprofiles/v2 (cmd 11140; compact-app-pc.pretty.js:
// 386979, 417929-417962, 598707-598723, 610081-610220).
//
// Note: Real Zalo PC v26.10.20 has no separate /api/social/oa/getoainfo or
// /api/social/oa/unfollow endpoint; OA moderation uses BlockOA (12681) and
// UnblockOA (12682).
func (s *ProfileService) GetOAInfo(ctx context.Context, oaID string) (*model.OAProfile, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	id := strings.TrimSpace(oaID)
	if strings.HasPrefix(id, "o") || strings.HasPrefix(id, "O") {
		id = strings.TrimSpace(id[1:])
	}
	if id == "" {
		return nil, errors.New("zalo: OA ID is required")
	}
	raw, err := s.GetProfilesV2(ctx, []string{id + "_0"}, 0)
	if err != nil {
		return nil, err
	}
	data, err := responseData(raw)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Changed   map[string]json.RawMessage `json:"changed_profiles"`
		Unchanged map[string]json.RawMessage `json:"unchanged_profiles"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("zalo: decode OA profile envelope: %w", err)
	}
	entry := findProfileEntry(resp.Changed, id)
	if len(entry) == 0 {
		entry = findProfileEntry(resp.Unchanged, id)
	}
	if len(entry) == 0 {
		return nil, fmt.Errorf("zalo: OA profile %q not found", id)
	}
	var up model.UserProfile
	if err := json.Unmarshal(entry, &up); err != nil {
		return nil, fmt.Errorf("zalo: decode OA profile: %w", err)
	}
	if up.UID.IsEmpty() {
		up.UID = model.ID(id)
	}
	return &model.OAProfile{
		UID:         up.UID,
		DisplayName: up.DisplayName,
		ZaloName:    up.ZaloName,
		Avatar:      up.Avatar,
		Cover:       up.Cover,
		Type:        up.Type,
		OAInfo:      up.OAInfo,
		OAStatus:    up.OAStatus,
		Raw:         append(json.RawMessage(nil), entry...),
	}, nil
}

func findProfileEntry(m map[string]json.RawMessage, id string) json.RawMessage {
	if len(m) == 0 {
		return nil
	}
	if v, ok := m[id]; ok && len(bytes.TrimSpace(v)) > 0 {
		return v
	}
	if v, ok := m[id+"_0"]; ok && len(bytes.TrimSpace(v)) > 0 {
		return v
	}
	prefix := id + "_"
	for k, v := range m {
		if strings.HasPrefix(k, prefix) && len(bytes.TrimSpace(v)) > 0 {
			return v
		}
	}
	return nil
}

func (s *ProfileService) GetBizAccount(ctx context.Context, uid model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/friend/get-bizacc", 12074, map[string]any{"fid": uid}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12074); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) RegisterBizTrial(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/profile/biz-register-trial", 12130, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12130); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) RegisterBizTrialV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/profile/biz-register-trial-v2", 12152, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12152); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) OffBizRemind(ctx context.Context) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/profile/biz-off-remind", 12131, map[string]any{"uid": s.client.SelfID()}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12131)
}

func (s *ProfileService) GetEnterpriseProfiles(ctx context.Context, uids []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/enterprise/profiles", 12193, map[string]any{"uids": model.StringsFromIDs(uids)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12193); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) EncryptGID(ctx context.Context, uids []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	payload := map[string]any{
		"noiseUids": model.StringsFromIDs(uids),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/gid/encrypt", 12053, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12053); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) DecryptGID(ctx context.Context, gids []string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	// PC 26.12.20, getUidFromGlobalNoiseId (650508): this field
	// contains a JSON array encoded as a string, unlike noiseUids.
	if gids == nil {
		gids = []string{}
	}
	encoded, err := json.Marshal(gids)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"globalUids": string(encoded)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/gid/decrypt", 12054, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12054); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) ReportAbuse(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/profile/reportabuse", 31582, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 31582); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) ReportAbuseV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/report/abuse-v2", 15295, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 15295); err != nil {
		return nil, err
	}
	return env.Data, nil
}

type EmojiStatusFriendsReq struct {
	Version          int64    `json:"version"`
	FromUID          model.ID `json:"fromUid"`
	MaxEmojiStatusID uint64   `json:"maxEmojiStatusId"`
	Page             int      `json:"page"`
}

func (s *ProfileService) GetEmojiStatusConfig(ctx context.Context, version int64) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainEmojiStatus, "/api/v1/emoji-status/resource-config", 16300, map[string]any{"version": version}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 16300); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ProfileService) GetEmojiStatusFriends(ctx context.Context, req EmojiStatusFriendsReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainEmojiStatus, "/api/v1/emoji-status/friends", 16301, req, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 16301); err != nil {
		return nil, err
	}
	return env.Data, nil
}
