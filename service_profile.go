package zalo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/model"
)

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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/me-v2", 11139, map[string]any{}, nil)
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
	var info model.AccountInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("zalo: decode account info: %w", err)
	}
	info.Raw = append(json.RawMessage(nil), data...)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/avatar", 11860, map[string]any{"fid": uid}, nil)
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
		"fids":        model.StringsFromIDs(uids),
		"avatar_size": 120,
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
	if page <= 0 {
		page = 1
	}
	if count <= 0 {
		count = 50
	}
	payload := map[string]any{"page": page, "count": count, "imei": identityIMEI(s.client)}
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
	payload := map[string]any{"photoIds": photoIDs, "imei": identityIMEI(s.client)}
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/mode", 11865, map[string]any{"mode": status, "status": status}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11865)
}

func (s *ProfileService) GetExtra(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/extra", 11864, map[string]any{}, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/updatelang", 11289, map[string]any{"language": language}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11289)
}

func (s *ProfileService) Ping(ctx context.Context) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/ping", 11142, map[string]any{}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11142)
}

func (s *ProfileService) Deactive(ctx context.Context) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/deactive", 11143, map[string]any{}, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/lastOnline", 12090, map[string]any{"uid": uid, "conv_type": convType}, nil)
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
	uid := s.client.SelfID().String()
	if uid == "" {
		uid = "0"
	}
	return s.GetProfilesV2(ctx, []string{uid + "_0"}, 0)
}

func (s *ProfileService) GetActivePCWeb(ctx context.Context) (json.RawMessage, error) {
	return s.GetOnlineFriends(ctx)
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
		"incInvalid": 1, "page": page, "count": count, "avatar_size": 120,
		"actiontime": 0, "version": version, "imei": imei,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/friend/getfriends", 11137, payload, nil)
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
		"fid":                 uid,
		"phonebook_version":   0,
		"friend_pversion_map": []string{uid.String()},
		"avatar_size":         120,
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
	return s.GetPhonebookV2(ctx, map[string]any{"phonebook_version": 0})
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
		"phonebook_version":  phonebookVersion,
		"friend_pversion_map": friendVersionMap,
		"avatar_size":        120,
		"language":           language,
		"show_online_status": 1,
		"imei":               imei,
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
		"friend_ids": model.StringsFromIDs(uids),
		"listUserId": model.StringsFromIDs(uids),
		"avatar_size": 120,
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/friend/phonebook", 11862, payload, nil)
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
	if len(payload) == 0 {
		payload = map[string]any{"phonebook_version": 0}
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/friend/phonebook/v2", 12428, payload, nil)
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
	}
	payload := map[string]any{
		"toid": req.TargetID, "duration": req.Duration, "action": req.Action,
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/getrank", 12012, map[string]any{"imei": identityIMEI(s.client)}, nil)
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
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainProfile, "/api/social/profile/changefgtobg", map[string]any{"type": statusType, "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12135)
}

func (s *ProfileService) GetVerificationStatus(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: profile service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/profile/verification/status", 12150, map[string]any{}, nil)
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
	payload := map[string]any{"oaid": oaID, "oa_ids": []string{oaID.String()}}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainProfile, "/api/social/oa/convertid", 11863, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11863); err != nil {
		return nil, err
	}
	return env.Data, nil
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
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainProfile, "/api/social/profile/biz-off-remind", 12131, map[string]any{}, nil)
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
		"uids":      model.StringsFromIDs(uids),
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
	payload := map[string]any{
		"gids":       gids,
		"globalUids": gids,
	}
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
