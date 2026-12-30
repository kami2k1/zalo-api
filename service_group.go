package zalo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/model"
)

type GroupService struct {
	client *Client
}

type GroupTextReq struct {
	GroupID      model.ID
	Text         string
	Styles       []model.StyleSpan
	Urgency      model.Urgency
	TTL          int64
	ClientID     string
	Visibility   any
	TextProperty string
}

type GroupQuoteReq struct {
	GroupID      model.ID
	Text         string
	Quote        model.QuoteRef
	Mentions     []model.Mention
	MentionInfo  string
	Styles       []model.StyleSpan
	TextProperty string
	Urgency      model.Urgency
	TTL          int64
	ClientID     string
	Visibility   any
}

type GroupMentionReq struct {
	GroupID     model.ID
	Text        string
	Mentions    []model.Mention
	MentionInfo string
	Styles      []model.StyleSpan
	Urgency     model.Urgency
	TTL         int64
	ClientID    string
	Visibility  any
}

type GroupLinkReq struct {
	GroupID     model.ID
	Text        string
	URL         string
	Title       string
	Description string
	Source      string
	Thumbnail   string
	Media       any
	Type        int
	MentionInfo string
	TTL         int64
	ClientID    string
}

type GroupStickerReq struct {
	GroupID   model.ID
	StickerID int
	CateID    int
	Type      int
	ZSource   int
	TTL       int64
	ClientID  string
}

type GroupGIFReq struct {
	GroupID model.ID
	// ContentID is the optional provider's original JSON id (string or number).
	ContentID  json.RawMessage
	ThumbURL   string
	HDURL      string
	SmallURL   string
	Width      int
	Height     int
	Type       int
	ZSource    int
	Visibility int
	TTL        int64
	ClientID   string
}

type GroupContactReq struct {
	GroupID     model.ID
	ContactUID  model.ID
	Phone       string
	QRCodeURL   string
	IsOA        bool
	OAShortLink string
	Visibility  int
	TTL         int64
	ClientID    string
}

type GroupForwardReq struct {
	GroupID    model.ID
	Grids      []any
	MsgType    int
	MsgInfo    string
	Visibility int
	TTL        int64
	ClientID   string
}

type GroupMultiForwardReq struct {
	Grids    []any
	MsgType  string
	MsgInfo  string
	MsgInfos string
	TTL      int64
}

type GroupUndoReq struct {
	GroupID    model.ID
	MsgID      model.ID
	CliMsgID   string
	Visibility int
	ClientID   int64
}

type GroupMultiUndoReq struct {
	GroupID  model.ID
	Msgs     any
	ClientID int64
}

type GroupDeleteMsgReq struct {
	Encrypted bool
	GroupID   model.ID
	MsgID     model.ID
	CliMsgID  string
	OnlyMe    int
	OwnerID   model.ID
	ClientID  string
	Msgs      []DeleteMsgItem
}

type GroupReactReq struct {
	GroupID  model.ID
	MsgID    model.ID
	CliMsgID string
	MsgType  int
	Icon     model.ReactionIcon
	RType    int
	Source   int
	TTL      int
	ClientID int64
}

// ReactInfos contains reaction envelope IDs, not target message IDs.
type GroupReactReceiptReq struct {
	GroupID    model.ID
	ReactInfos any
}

type CreateGroupReq struct {
	Name        string
	MemberIDs   []model.ID
	MemberTypes []int
	ClientID    string
	NameChanged bool
	GroupType   int
}

type UpdateGroupInfoReq struct {
	GroupID model.ID
	Name    string
	Desc    string
}

type GroupAvatarUploadReq struct {
	GroupID    model.ID
	FileName   string
	Content    []byte
	AvatarSize int
	ClientID   string
}

type GroupInviteReq struct {
	GroupID     model.ID
	UIDs        []model.ID
	MemberTypes []int
}

// GroupBatchMemberResult holds per-UID partial failure details returned by
// Zalo PC group batch member operations even when outer error_code == 0.
type GroupBatchMemberResult struct {
	ErrorMembers []model.ID            `json:"errorMembers,omitempty"`
	ErrorData    map[string][]model.ID `json:"error_data,omitempty"`
	MemberErrors map[model.ID]int      `json:"member_errors,omitempty"`
	Raw          json.RawMessage       `json:"raw,omitempty"`
}

// HasErrors reports whether any member failed in the batch operation.
func (r *GroupBatchMemberResult) HasErrors() bool {
	return r != nil && (len(r.ErrorMembers) > 0 || len(r.ErrorData) > 0 || len(r.MemberErrors) > 0)
}

// BatchMemberError is returned by error-only group member batch methods when
// the server returns error_code == 0 with per-UID errorMembers or error_data.
type BatchMemberError struct {
	ServiceCode  int
	ErrorMembers []model.ID
	ErrorData    map[string][]model.ID
	MemberErrors map[model.ID]int
	Raw          json.RawMessage
}

func (e *BatchMemberError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("zalo group batch member partial error (service=%d, failed=%d)", e.ServiceCode, len(e.ErrorMembers))
}

type GroupInviteBoxListReq struct {
	MPage      int
	Page       int
	InvPerPage int
	MCount     int
	LastGroup  string
}

func (s *GroupService) SendText(ctx context.Context, req GroupTextReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	if req.Text == "" {
		return nil, errors.New("zalo: message text is required")
	}
	imei, _, _, _ := s.client.http.Identity()
	visibility := req.Visibility
	if visibility == nil {
		visibility = 0
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	payload := map[string]any{
		"message":    req.Text,
		"grid":       req.GroupID.StripGroupPrefix(),
		"imei":       imei,
		"visibility": visibility,
		"clientId":   cidVal,
		"ttl":        req.TTL,
	}
	if req.Urgency != model.UrgencyNormal {
		payload["metaData"] = map[string]any{"urgency": int(req.Urgency)}
	}
	if len(req.Styles) > 0 {
		encoded, err := json.Marshal(map[string]any{"styles": req.Styles, "ver": 0})
		if err != nil {
			return nil, err
		}
		payload["textProperties"] = string(encoded)
	} else if req.TextProperty != "" {
		payload["textProperties"] = req.TextProperty
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/sendmsg", 11163, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11163); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *GroupService) Quote(ctx context.Context, req GroupQuoteReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	if req.Quote.MsgID.IsEmpty() {
		return nil, errors.New("zalo: quoted message ID is required")
	}
	imei, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	visibility := req.Visibility
	if visibility == nil {
		visibility = 0
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	qOwner := req.Quote.OwnerUID
	if qOwner.IsEmpty() || qOwner == "0" {
		qOwner = s.client.SelfID()
	}
	qType := req.Quote.CliMsgType
	if qType == 0 {
		qType = 1
	}
	qTs := req.Quote.Timestamp
	if qTs == 0 {
		qTs = time.Now().UnixMilli()
	}
	payload := map[string]any{
		"grid":       req.GroupID.StripGroupPrefix(),
		"message":    req.Text,
		"clientId":   cidVal,
		"language":   language,
		"qmsgOwner":  qOwner.String(),
		"qmsgId":     req.Quote.MsgID.String(),
		"qmsgCliId":  req.Quote.CliMsgID,
		"qmsgType":   qType,
		"qmsgTs":     qTs,
		"qmsg":       req.Quote.Text,
		"visibility": visibility,
		"imei":       imei,
		"qmsgTTL":    req.Quote.TTL,
		"ttl":        req.TTL,
	}
	if req.Quote.AttachJSON != "" {
		payload["qmsgAttach"] = req.Quote.AttachJSON
	}
	if len(req.Mentions) > 0 {
		encoded, err := json.Marshal(req.Mentions)
		if err != nil {
			return nil, err
		}
		payload["mentionInfo"] = string(encoded)
	} else if req.MentionInfo != "" {
		payload["mentionInfo"] = req.MentionInfo
	}
	if req.Urgency != model.UrgencyNormal {
		payload["metaData"] = map[string]any{"urgency": int(req.Urgency)}
	}
	if len(req.Styles) > 0 {
		encoded, err := json.Marshal(map[string]any{"styles": req.Styles, "ver": 0})
		if err != nil {
			return nil, err
		}
		payload["textProperties"] = string(encoded)
	} else if req.TextProperty != "" {
		payload["textProperties"] = req.TextProperty
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/quote", 11197, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11197); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *GroupService) Mention(ctx context.Context, req GroupMentionReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	if req.Text == "" {
		return nil, errors.New("zalo: message text is required")
	}
	imei, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	visibility := req.Visibility
	if visibility == nil {
		visibility = 0
	}
	mentionInfo := req.MentionInfo
	if len(req.Mentions) > 0 {
		encoded, err := json.Marshal(req.Mentions)
		if err != nil {
			return nil, err
		}
		mentionInfo = string(encoded)
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	payload := map[string]any{
		"grid": req.GroupID.StripGroupPrefix(), "message": req.Text,
		"mentionInfo": mentionInfo, "clientId": cidVal,
		"visibility": visibility, "language": language, "imei": imei, "ttl": req.TTL,
	}
	if req.Urgency != model.UrgencyNormal {
		payload["metaData"] = map[string]any{"urgency": int(req.Urgency)}
	}
	if len(req.Styles) > 0 {
		encoded, err := json.Marshal(map[string]any{"styles": req.Styles, "ver": 0})
		if err != nil {
			return nil, err
		}
		payload["textProperties"] = string(encoded)
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/mention", 11198, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11198); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *GroupService) SendLink(ctx context.Context, req GroupLinkReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	if req.URL == "" {
		return nil, errors.New("zalo: URL is required")
	}
	imei, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	var media any = req.Media
	if object, ok := req.Media.(map[string]any); ok {
		encoded, err := json.Marshal(object)
		if err != nil {
			return nil, err
		}
		media = string(encoded)
	}
	msgText := req.Text
	if msgText == "" {
		msgText = req.URL
	}
	title := req.Title
	if title == "" {
		title = req.URL
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	payload := map[string]any{
		"msg": msgText, "href": req.URL, "src": req.Source, "title": title,
		"desc": req.Description, "language": language, "thumb": req.Thumbnail,
		"type": req.Type, "media": media, "grid": req.GroupID.StripGroupPrefix(),
		"imei": imei, "mentionInfo": req.MentionInfo, "clientId": cidVal, "ttl": req.TTL,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/sendlink", 11193, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11193); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *GroupService) SendSticker(ctx context.Context, req GroupStickerReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	if req.StickerID == 0 {
		return nil, errors.New("zalo: sticker ID is required")
	}
	imei, _, _, _ := s.client.http.Identity()
	zsource := req.ZSource
	if zsource == 0 {
		zsource = 101
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	payload := map[string]any{
		"grid": req.GroupID.StripGroupPrefix(), "stickerId": req.StickerID,
		"cateId": req.CateID, "type": req.Type, "clientId": cidVal,
		"imei": imei, "zsource": zsource, "ttl": req.TTL,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/sticker", 11165, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11165); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *GroupService) SendGIF(ctx context.Context, req GroupGIFReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	if req.HDURL == "" {
		return nil, errors.New("zalo: GIF URL is required")
	}
	// The URL variant uses type 0 and a decimal string clientId.
	// Type 1 belongs to the separate multipart upload flow.
	_, cidStr := resolveClientID(req.ClientID)
	payload := map[string]any{
		"grid": req.GroupID.StripGroupPrefix(), "visibility": req.Visibility,
		"clientId": cidStr, "thumb": req.ThumbURL, "href": req.HDURL, "width": req.Width, "height": req.Height,
		"msg": "", "src": req.ZSource, "type": 0, "ttl": req.TTL,
	}
	addGIFContentID(payload, req.ContentID)
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainFile, "/api/group/gif", payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11194); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *GroupService) SendContact(ctx context.Context, req GroupContactReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	if req.ContactUID.IsEmpty() {
		return nil, errors.New("zalo: contact UID is required")
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	payload := map[string]any{
		"grid": req.GroupID.StripGroupPrefix(), "contactId": req.ContactUID.String(),
		"clientId": cidVal, "ttl": req.TTL, "qrCodeUrl": req.QRCodeURL,
	}
	if req.IsOA || req.OAShortLink != "" {
		payload["oaShortLink"], payload["visibility"] = req.OAShortLink, req.Visibility
	} else {
		payload["phone"], payload["vCard"] = req.Phone, req.ContactUID.String()
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/contact", 11827, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11827); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *GroupService) Forward(ctx context.Context, req GroupForwardReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	target := req.GroupID
	if target.IsEmpty() && len(req.Grids) > 0 {
		target = model.ID(fmt.Sprint(req.Grids[0]))
	}
	if req.MsgType == 0 || req.MsgType >= 8 || isMultiForwardMsgInfo(req.MsgInfo) {
		grids := req.Grids
		if len(grids) == 0 && !target.IsEmpty() {
			cidVal, _ := resolveClientID(req.ClientID)
			grids = []any{map[string]any{
				"grid":     target.StripGroupPrefix(),
				"clientId": cidVal,
				"ttl":      req.TTL,
			}}
		}
		return s.MultiForward(ctx, GroupMultiForwardReq{
			Grids:   grids,
			MsgType: multiForwardMsgType(req.MsgType, req.MsgInfo),
			MsgInfo: req.MsgInfo,
			TTL:     req.TTL,
		})
	}
	cidVal, _ := resolveClientID(req.ClientID)
	payload := map[string]any{
		"grid":       target.StripGroupPrefix(),
		"visibility": req.Visibility,
		"msgType":    req.MsgType,
		"msgInfo":    req.MsgInfo,
		"clientId":   cidVal,
		"ttl":        req.TTL,
		"zsource":    -1,
	}
	if req.MsgType == 6 {
		delete(payload, "zsource")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, "/api/group/forward", 11818, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11818); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) MultiForward(ctx context.Context, req GroupMultiForwardReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	grids := make([]any, 0, len(req.Grids))
	for _, item := range req.Grids {
		if m, ok := item.(map[string]any); ok {
			grids = append(grids, m)
			continue
		}
		grid := model.ID(fmt.Sprint(item)).StripGroupPrefix()
		grids = append(grids, map[string]any{
			"grid":     grid,
			"clientId": nextClientID(),
			"ttl":      req.TTL,
		})
	}
	msgInfo := req.MsgInfo
	if msgInfo == "" {
		msgInfo = req.MsgInfos
	}
	msgType := req.MsgType
	if msgType == "" {
		msgType = "1"
	}
	payload := map[string]any{
		"grids":    grids,
		"ttl":      req.TTL,
		"zsource":  -1,
		"msgType":  msgType,
		"totalIds": len(grids),
		"msgInfo":  msgInfo,
	}
	if req.MsgInfos != "" && req.MsgInfo == "" {
		payload["msgInfos"] = req.MsgInfos
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, "/api/group/mforward", 12442, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12442); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) Undo(ctx context.Context, req GroupUndoReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	imei, _, _, _ := s.client.http.Identity()
	cid := req.ClientID
	if cid == 0 {
		cid = nextClientID()
	}
	payload := map[string]any{
		"msgId": req.MsgID.String(), "clientId": cid, "cliMsgIdUndo": req.CliMsgID,
		"grid": req.GroupID.StripGroupPrefix(), "visibility": req.Visibility, "imei": imei,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/undomsg", 11192, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11192); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) MultiUndo(ctx context.Context, req GroupMultiUndoReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	imei, _, _, _ := s.client.http.Identity()
	cid := req.ClientID
	if cid == 0 {
		cid = nextClientID()
	}
	payload := map[string]any{
		"msgs": req.Msgs, "grid": req.GroupID.StripGroupPrefix(), "clientId": cid, "imei": imei,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/multi_undomsg", 12116, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12116); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) DeleteMsg(ctx context.Context, req GroupDeleteMsgReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	grid := req.GroupID.StripGroupPrefix()
	selfID := s.client.SelfID()
	onlyMe := 0
	if req.OnlyMe == 1 {
		onlyMe = 1
	}
	outerCliMsgID := req.ClientID
	if outerCliMsgID == "" {
		outerCliMsgID = strconv.FormatInt(nextClientID(), 10)
	}
	msgs := buildGroupDeleteItems(req, model.ID(grid), selfID)
	payload := map[string]any{
		"grid":     grid,
		"cliMsgId": outerCliMsgID,
		"msgs":     msgs,
		"onlyMe":   onlyMe,
	}
	if req.Encrypted {
		return s.client.E2EE.GroupDelete(ctx, payload)
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/deletemsg", 11834, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11834); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func buildGroupDeleteItems(req GroupDeleteMsgReq, grid model.ID, selfID model.ID) []DeleteMsgItem {
	normalize := func(item DeleteMsgItem) DeleteMsgItem {
		if item.OwnerID.IsEmpty() || item.OwnerID == "0" {
			item.OwnerID = selfID
		}
		if item.DestID.IsEmpty() {
			item.DestID = grid
		} else {
			item.DestID = model.ID(item.DestID.StripGroupPrefix())
		}
		return item
	}
	if len(req.Msgs) > 0 {
		out := make([]DeleteMsgItem, len(req.Msgs))
		for i, item := range req.Msgs {
			out[i] = normalize(item)
		}
		return out
	}
	ownerID := req.OwnerID
	if ownerID.IsEmpty() || ownerID == "0" {
		ownerID = selfID
	}
	return []DeleteMsgItem{normalize(DeleteMsgItem{
		CliMsgID:    req.CliMsgID,
		GlobalMsgID: req.MsgID,
		OwnerID:     ownerID,
		DestID:      grid,
	})}
}

// DeleteConversation preserves the old single-ID API for an outgoing message
// whose client and server IDs are identical. Only deletion for this account
// is supported. Use DeleteConversationAt for an actual conversation preview.
func (s *GroupService) DeleteConversation(ctx context.Context, groupID model.ID, lastMsgID string, onlyMe int) (json.RawMessage, error) {
	return s.DeleteConversationWithIDs(ctx, groupID, lastMsgID, lastMsgID, onlyMe)
}

// DeleteConversationWithIDs is for a last message sent by this account.
// Use DeleteConversationAt to specify the actual author and encryption mode.
func (s *GroupService) DeleteConversationWithIDs(ctx context.Context, groupID model.ID, cliMsgID, globalMsgID string, onlyMe int) (json.RawMessage, error) {
	return s.DeleteConversationAt(ctx, groupID, ConversationWatermark{OwnerID: "0", CliMsgID: cliMsgID, GlobalMsgID: model.ID(globalMsgID)}, false)
}

// DeleteConversationAt deletes this account's history through last, inclusive.
func (s *GroupService) DeleteConversationAt(ctx context.Context, groupID model.ID, last ConversationWatermark, encrypted bool) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	return s.client.deleteConversationAt(ctx, groupID, last, true, encrypted)
}

func (s *GroupService) MarkDelivered(ctx context.Context, req ReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	payload, err := legacyReceiptPayload(req, true, false)
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/delivered", 11166, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11166); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) MarkDeliveredV2(ctx context.Context, req ReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	msgInfos, err := normalizeReceiptMsgInfos(req.MsgInfos)
	if err != nil {
		return nil, err
	}
	imei, _, _, _ := s.client.http.Identity()
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/deliveredv2", 12119, map[string]any{"msgInfos": msgInfos, "imei": imei}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12119); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) MarkSeen(ctx context.Context, req ReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	payload, err := legacyReceiptPayload(req, true, true)
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/seen", 11167, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11167); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) MarkSeenV2(ctx context.Context, req ReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	msgInfos, err := normalizeReceiptMsgInfos(req.MsgInfos)
	if err != nil {
		return nil, err
	}
	imei, _, _, _ := s.client.http.Identity()
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/seenv2", 12124, map[string]any{"msgInfos": msgInfos, "imei": imei}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12124); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) Typing(ctx context.Context, groupID model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return err
	}
	imei, _, _, _ := s.client.http.Identity()
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/typing", 11196, map[string]any{"grid": groupID.StripGroupPrefix(), "imei": imei}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11196)
}

func (s *GroupService) React(ctx context.Context, req GroupReactReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	if req.MsgID.IsEmpty() {
		return nil, errors.New("zalo: message ID is required")
	}
	imei, _, _, _ := s.client.http.Identity()
	source := req.Source
	if source == 0 {
		source = 6
	}
	msgType := req.MsgType
	if msgType == 0 {
		msgType = 1
	}
	cid := req.ClientID
	if cid == 0 {
		cid = nextClientID()
	}
	rType := reactionTypeForIcon(req.Icon, req.RType)
	innerMsg, err := json.Marshal(map[string]any{
		"rMsg":   []map[string]any{{"gMsgID": req.MsgID.String(), "cMsgID": parseCliMsgIDInt(req.CliMsgID), "msgType": msgType}},
		"rIcon":  req.Icon,
		"rType":  rType,
		"source": source,
	})
	if err != nil {
		return nil, err
	}
	payload := map[string]any{
		"react_list": []map[string]any{{"message": string(innerMsg), "clientId": cid}},
		"grid":       req.GroupID.StripGroupPrefix(),
		"imei":       imei,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainReaction, "/api/group/reaction", 12411, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12411); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) ReactDelivered(ctx context.Context, req GroupReactReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	ids, err := reactionEnvelopeIDs(req.ReactInfos)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"msg_ids": ids, "grid": req.GroupID.StripGroupPrefix(), "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainReaction, "/api/group/react_delivered", 12424, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12424); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) ReactSeen(ctx context.Context, req GroupReactReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	ids, err := reactionEnvelopeIDs(req.ReactInfos)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"seenInfos": []map[string]any{{"groupId": req.GroupID.StripGroupPrefix(), "msgIds": ids}}, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainReaction, "/api/group/react_seen", 12449, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12449); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetStatus fetches group receipt cursors for known members. The message
// identifiers are only for correlating the result on the caller's side.
// Call GetMemberStatus directly when a roster is already available.
func (s *GroupService) GetStatus(ctx context.Context, groupID model.ID, msgID model.ID, cliMsgID string) (*model.MsgStatus, error) {
	info, err := s.GetInfo(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if info == nil || info.GroupID.StripGroupPrefix() != groupID.StripGroupPrefix() {
		return nil, errors.New("zalo: missing or mismatched group roster")
	}
	ids := receiptRoster(info, s.client.SelfID())
	if len(ids) == 0 {
		return nil, errors.New("zalo: no other members available for group receipts")
	}
	var data json.RawMessage
	var all []json.RawMessage
	for part := range slices.Chunk(ids, 100) {
		data, err = s.GetMemberStatus(ctx, groupID, part)
		if err != nil {
			return nil, err
		}
		if len(ids) > 100 {
			var page struct {
				StatusInfos []json.RawMessage `json:"statusInfos"`
			}
			if err = json.Unmarshal(data, &page); err != nil {
				return nil, err
			}
			all = append(all, page.StatusInfos...)
		}
	}
	if len(ids) > 100 {
		data, err = json.Marshal(map[string]any{"statusInfos": all})
		if err != nil {
			return nil, err
		}
	}
	return &model.MsgStatus{MsgID: msgID, Raw: data}, nil
}

func (s *GroupService) GetHistory(ctx context.Context, groupID model.ID, lastMsgID string, num int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	if num <= 0 {
		num = 50
	}
	payload := map[string]any{"grid": groupID.StripGroupPrefix(), "count": num}
	if lastMsgID != "" {
		payload["lastMsgId"] = lastMsgID
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/history", 11240, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11240); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) ListV3(ctx context.Context, version int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	payload := map[string]any{
		"page":               version,
		"count":              100,
		"avatar_size":        profileAvatarSize,
		"member_avatar_size": profileAvatarSize,
		"imei":               identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/getlg/v3", 11161, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11161); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) ListV4(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainGroup, "/api/group/getlg/v4", 12027, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12027); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) ListE2EE(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainGroup, "/api/group/getlg/e2ee", 12146, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12146); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) GetInfo(ctx context.Context, groupID model.ID) (*model.GroupInfo, error) {
	return s.GetInfoPage(ctx, groupID, 1, 100)
}

// GetInfoPage fetches group metadata and a specific member page from /api/group/getgi/v2.
func (s *GroupService) GetInfoPage(ctx context.Context, groupID model.ID, mpage int, mcount int) (*model.GroupInfo, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	if mpage <= 0 {
		mpage = 1
	}
	if mcount <= 0 {
		mcount = 100
	}
	imei, _, _, _ := s.client.http.Identity()
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(), "avatar_size": profileAvatarSize, "member_avatar_size": profileAvatarSize,
		"mpage": mpage, "mcount": mcount, "imei": imei,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/getgi/v2", 11162, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11162); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var info model.GroupInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("zalo: decode group info: %w", err)
	}
	if info.GroupID.IsEmpty() {
		info.GroupID = groupID.WithGroupPrefix()
	}
	info.Raw = append(json.RawMessage(nil), data...)
	return &info, nil
}

func (s *GroupService) GetMultiInfo(ctx context.Context, gridVerMap map[string]string) (map[string]model.GroupInfo, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	// Only getmg-v2 uses the serialized version map. The original
	// getmg endpoint accepts a JSON array of raw group IDs.
	grids := make([]string, 0, len(gridVerMap))
	for id := range gridVerMap {
		grids = append(grids, model.ID(id).StripGroupPrefix())
	}
	slices.Sort(grids)
	grids = slices.Compact(grids)
	payload := map[string]any{
		"grids":              grids,
		"avatar_size":        profileAvatarSize,
		"member_avatar_size": profileAvatarSize,
		"mpage":              1,
		"mcount":             50,
		"imei":               identityIMEI(s.client),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/getmg", 12604, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12604); err != nil {
		return nil, err
	}
	return decodeMultiGroupInfo(env.Data)
}

func (s *GroupService) GetMultiInfoV2(ctx context.Context, gridVerMap map[string]string) (map[string]model.GroupInfo, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	rawMap, err := encodeStringOrMap(gridVerMap)
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/getmg-v2", 12028, map[string]any{"gridVerMap": rawMap}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12028); err != nil {
		return nil, err
	}
	return decodeMultiGroupInfo(env.Data)
}

func (s *GroupService) GetUserContexts(ctx context.Context, groupIDs []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/userctx/multiget", 12607, map[string]any{"grids": model.StripGroupIDs(groupIDs)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12607); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) Create(ctx context.Context, req CreateGroupReq) (*model.GroupInfo, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if len(req.MemberIDs) == 0 {
		return nil, errors.New("zalo: at least one member is required")
	}
	nameChanged := 0
	if req.NameChanged && strings.TrimSpace(req.Name) != "" {
		nameChanged = 1
	}
	language := s.client.Session().Language
	if language == "" {
		language = "vi"
	}
	imei, _, _, _ := s.client.http.Identity()
	payload := map[string]any{
		"clientId": req.ClientID, "gname": req.Name, "gdesc": nil,
		"members": model.StringsFromIDs(req.MemberIDs), "memberTypes": req.MemberTypes,
		"nameChanged": nameChanged, "createLink": 1, "clientLang": language,
		"imei": imei, "groupType": req.GroupType,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/create/v2", 12443, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12443); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var info model.GroupInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("zalo: decode created group: %w", err)
	}
	info.Raw = append(json.RawMessage(nil), data...)
	return &info, nil
}

func (s *GroupService) UpdateInfo(ctx context.Context, req UpdateGroupInfoReq) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return err
	}
	payload := map[string]any{"grid": req.GroupID.StripGroupPrefix()}
	if req.Name != "" {
		payload["gname"] = req.Name
	}
	if req.Desc != "" {
		payload["gdesc"] = req.Desc
	}
	imei, _, _, _ := s.client.http.Identity()
	payload["imei"] = imei
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/updateinfo", 11188, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11188)
}

func (s *GroupService) UpdateSetting(ctx context.Context, groupID model.ID, setting model.GroupSetting) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return err
	}
	payload := map[string]any{"grid": groupID.StripGroupPrefix(), "imei": identityIMEI(s.client)}
	settingData, err := json.Marshal(setting)
	if err != nil {
		return err
	}
	var fields map[string]any
	if err := json.Unmarshal(settingData, &fields); err != nil {
		return err
	}
	for key, value := range fields {
		payload[key] = value
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/setting/update", 11816, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11816)
}

func (s *GroupService) UpdateAvatar(ctx context.Context, req GroupAvatarUploadReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	avSize := req.AvatarSize
	if avSize <= 0 {
		avSize = 120
	}
	cid := req.ClientID
	if cid == "" {
		cid = fmt.Sprintf("g%s%d", req.GroupID.StripGroupPrefix(), time.Now().UnixMilli())
	}
	payload := map[string]any{
		"grid":       req.GroupID.StripGroupPrefix(),
		"avatarSize": avSize,
		"clientId":   cid,
		"imei":       identityIMEI(s.client),
	}
	env, err := s.client.http.SessionPostMultipart(ctx, endpoints.DomainFile, "/api/group/upavatar", payload, nil, httpclient.MultipartFile{
		FieldName: "fileContent",
		FileName:  req.FileName,
		Content:   req.Content,
	})
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11195); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) Invite(ctx context.Context, req GroupInviteReq) error {
	res, err := s.InviteWithResult(ctx, req)
	if err != nil {
		return err
	}
	return batchMemberErrorFromResult(12444, res)
}

func (s *GroupService) InviteWithResult(ctx context.Context, req GroupInviteReq) (*GroupBatchMemberResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	if len(req.UIDs) == 0 {
		return nil, errors.New("zalo: no members to invite")
	}
	language := s.client.Session().Language
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"grid": req.GroupID.StripGroupPrefix(), "members": model.StringsFromIDs(req.UIDs),
		"memberTypes": req.MemberTypes, "imei": identityIMEI(s.client), "clientLang": language,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/invite/v2", 12444, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12444); err != nil {
		return nil, err
	}
	return decodeGroupBatchMemberResult(env.Data, false), nil
}

func (s *GroupService) MultiInvite(ctx context.Context, groupIDs []model.ID, uid model.ID, memberType int, src int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if len(groupIDs) == 0 || uid.IsEmpty() || uid == "0" {
		return nil, errors.New("zalo: missing groups or member")
	}
	for _, groupID := range groupIDs {
		if err := requireGroupID(groupID); err != nil {
			return nil, err
		}
	}
	_, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{"grids": model.StripGroupIDs(groupIDs), "member": uid, "memberType": memberType, "srcInteraction": src, "clientLang": language}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/invite/multi", 12605, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12605); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) Kick(ctx context.Context, groupID model.ID, uids []model.ID) error {
	res, err := s.KickWithResult(ctx, groupID, uids)
	if err != nil {
		return err
	}
	return batchMemberErrorFromResult(11187, res)
}

func (s *GroupService) KickWithResult(ctx context.Context, groupID model.ID, uids []model.ID) (*GroupBatchMemberResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	if len(uids) == 0 {
		return nil, errors.New("zalo: no members to remove")
	}
	payload := map[string]any{"grid": groupID.StripGroupPrefix(), "members": model.StringsFromIDs(uids), "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/kickout", 11187, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11187); err != nil {
		return nil, err
	}
	return decodeGroupBatchMemberResult(env.Data, false), nil
}

func (s *GroupService) MultiKick(ctx context.Context, groupIDs []model.ID, uids []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if len(groupIDs) == 0 || len(uids) != 1 || uids[0].IsEmpty() || uids[0] == "0" {
		return nil, errors.New("zalo: multi-group removal requires groups and exactly one member")
	}
	for _, groupID := range groupIDs {
		if err := requireGroupID(groupID); err != nil {
			return nil, err
		}
	}
	payload := map[string]any{"grids": model.StripGroupIDs(groupIDs), "member": uids[0], "srcInteraction": 0}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/kickout/multi", 12606, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12606); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) Leave(ctx context.Context, groupID model.ID, silent bool) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return err
	}
	silentValue := 0
	if silent {
		silentValue = 1
	}
	language := s.client.Session().Language
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"grids": []string{groupID.StripGroupPrefix()}, "imei": identityIMEI(s.client),
		"silent": silentValue, "language": language,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/leave", 11189, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11189)
}

func (s *GroupService) Disperse(ctx context.Context, groupID model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return err
	}
	payload := map[string]any{"grid": groupID.StripGroupPrefix(), "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/disperse", 11832, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11832)
}

func (s *GroupService) ChangeOwner(ctx context.Context, groupID model.ID, newOwnerID model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return err
	}
	language := s.client.Session().Language
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(), "newAdminId": newOwnerID,
		"imei": identityIMEI(s.client), "language": language,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/change-owner", 10063, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 10063)
}

func (s *GroupService) AddAdmins(ctx context.Context, groupID model.ID, uids []model.ID) error {
	res, err := s.AddAdminsWithResult(ctx, groupID, uids)
	if err != nil {
		return err
	}
	return batchMemberErrorFromResult(11814, res)
}

func (s *GroupService) AddAdminsWithResult(ctx context.Context, groupID model.ID, uids []model.ID) (*GroupBatchMemberResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(), "members": model.StringsFromIDs(uids),
		"imei": identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/admins/add", 11814, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11814); err != nil {
		return nil, err
	}
	return decodeGroupBatchMemberResult(env.Data, false), nil
}

func (s *GroupService) RemoveAdmins(ctx context.Context, groupID model.ID, uids []model.ID) error {
	res, err := s.RemoveAdminsWithResult(ctx, groupID, uids)
	if err != nil {
		return err
	}
	return batchMemberErrorFromResult(11815, res)
}

func (s *GroupService) RemoveAdminsWithResult(ctx context.Context, groupID model.ID, uids []model.ID) (*GroupBatchMemberResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(), "members": model.StringsFromIDs(uids),
		"imei": identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/admins/remove", 11815, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11815); err != nil {
		return nil, err
	}
	return decodeGroupBatchMemberResult(env.Data, false), nil
}

func (s *GroupService) ListBlockedMembers(ctx context.Context, groupID model.ID, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	if page <= 0 {
		page = 1
	}
	if count <= 0 {
		count = 50
	}
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(), "page": page, "count": count,
		"imei": identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/blockedmems/list", 11811, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11811); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) AddBlockedMembers(ctx context.Context, groupID model.ID, uids []model.ID) error {
	res, err := s.AddBlockedMembersWithResult(ctx, groupID, uids)
	if err != nil {
		return err
	}
	return batchMemberErrorFromResult(11812, res)
}

func (s *GroupService) AddBlockedMembersWithResult(ctx context.Context, groupID model.ID, uids []model.ID) (*GroupBatchMemberResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(), "members": model.StringsFromIDs(uids),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/blockedmems/add", 11812, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11812); err != nil {
		return nil, err
	}
	return decodeGroupBatchMemberResult(env.Data, false), nil
}

func (s *GroupService) RemoveBlockedMembers(ctx context.Context, groupID model.ID, uids []model.ID) error {
	res, err := s.RemoveBlockedMembersWithResult(ctx, groupID, uids)
	if err != nil {
		return err
	}
	return batchMemberErrorFromResult(11813, res)
}

func (s *GroupService) RemoveBlockedMembersWithResult(ctx context.Context, groupID model.ID, uids []model.ID) (*GroupBatchMemberResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(), "members": model.StringsFromIDs(uids),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/blockedmems/remove", 11813, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11813); err != nil {
		return nil, err
	}
	return decodeGroupBatchMemberResult(env.Data, false), nil
}

func (s *GroupService) ListPendingMembers(ctx context.Context, groupID model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(), "imei": identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/pending-mems/list", 10064, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 10064); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) ReviewPendingMembers(ctx context.Context, groupID model.ID, uids []model.ID, approve bool) error {
	res, err := s.ReviewPendingMembersWithResult(ctx, groupID, uids, approve)
	if err != nil {
		return err
	}
	return batchMemberErrorFromResult(10065, res)
}

func (s *GroupService) ReviewPendingMembersWithResult(ctx context.Context, groupID model.ID, uids []model.ID, approve bool) (*GroupBatchMemberResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	isApprove := 0
	if approve {
		isApprove = 1
	}
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(), "members": model.StringsFromIDs(uids),
		"isApprove": isApprove,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/pending-mems/review", 10065, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 10065); err != nil {
		return nil, err
	}
	return decodeGroupBatchMemberResult(env.Data, true), nil
}

func batchMemberErrorFromResult(serviceCode int, res *GroupBatchMemberResult) error {
	if !res.HasErrors() {
		return nil
	}
	return &BatchMemberError{
		ServiceCode:  serviceCode,
		ErrorMembers: res.ErrorMembers,
		ErrorData:    res.ErrorData,
		MemberErrors: res.MemberErrors,
		Raw:          res.Raw,
	}
}

func decodeGroupBatchMemberResult(raw json.RawMessage, perUIDMap bool) *GroupBatchMemberResult {
	res := &GroupBatchMemberResult{}
	if len(raw) == 0 {
		return res
	}
	data, err := responseData(raw)
	if err != nil {
		res.Raw = append(json.RawMessage(nil), raw...)
		return res
	}
	res.Raw = append(json.RawMessage(nil), data...)
	var obj map[string]json.RawMessage
	if json.Unmarshal(data, &obj) != nil || len(obj) == 0 {
		return res
	}
	seen := make(map[model.ID]struct{})
	addMember := func(uid model.ID) {
		if uid.IsEmpty() {
			return
		}
		if _, dup := seen[uid]; dup {
			return
		}
		seen[uid] = struct{}{}
		res.ErrorMembers = append(res.ErrorMembers, uid)
	}
	if rawMembers, ok := obj["errorMembers"]; ok && len(rawMembers) > 0 {
		var ids []model.ID
		if json.Unmarshal(rawMembers, &ids) == nil {
			for _, uid := range ids {
				addMember(uid)
			}
		}
	}
	if rawErrData, ok := obj["error_data"]; ok && len(rawErrData) > 0 {
		var errMap map[string][]model.ID
		if json.Unmarshal(rawErrData, &errMap) == nil {
			for codeKey, ids := range errMap {
				if codeKey == "0" || len(ids) == 0 {
					continue
				}
				if res.ErrorData == nil {
					res.ErrorData = make(map[string][]model.ID)
				}
				res.ErrorData[codeKey] = append([]model.ID(nil), ids...)
				codeNum, codeErr := strconv.Atoi(codeKey)
				for _, uid := range ids {
					addMember(uid)
					if codeErr == nil && codeNum != 0 {
						if res.MemberErrors == nil {
							res.MemberErrors = make(map[model.ID]int)
						}
						res.MemberErrors[uid] = codeNum
					}
				}
			}
		}
	}
	if perUIDMap {
		for key, val := range obj {
			if key == "errorMembers" || key == "error_data" || key == "version" || key == "ok" {
				continue
			}
			var code int
			if json.Unmarshal(val, &code) == nil {
				if code == 0 {
					continue
				}
			} else {
				var nested struct {
					ErrorCode int `json:"error_code"`
					Err       int `json:"err"`
					Code      int `json:"code"`
				}
				if json.Unmarshal(val, &nested) == nil {
					code = nested.ErrorCode
					if code == 0 {
						code = nested.Err
					}
					if code == 0 {
						code = nested.Code
					}
				}
			}
			if code == 0 {
				continue
			}
			uid := model.ID(key)
			addMember(uid)
			if res.MemberErrors == nil {
				res.MemberErrors = make(map[model.ID]int)
			}
			res.MemberErrors[uid] = code
			codeKey := strconv.Itoa(code)
			if res.ErrorData == nil {
				res.ErrorData = make(map[string][]model.ID)
			}
			if !slices.Contains(res.ErrorData[codeKey], uid) {
				res.ErrorData[codeKey] = append(res.ErrorData[codeKey], uid)
			}
		}
	}
	return res
}

func (s *GroupService) Analyse(ctx context.Context, groupIDs []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	grid := ""
	if len(groupIDs) > 0 {
		grid = groupIDs[0].StripGroupPrefix()
	}
	payload := map[string]any{"grid": grid, "grids": model.StripGroupIDs(groupIDs)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/analyse", 12407, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12407); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) GetLinkDetail(ctx context.Context, groupID model.ID) (*model.GroupLink, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	payload := map[string]any{"grid": groupID.StripGroupPrefix(), "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/link/detail", 11821, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11821); err != nil {
		return nil, err
	}
	return decodeGroupLink(env.Data)
}

func (s *GroupService) ResetLink(ctx context.Context, groupID model.ID) (*model.GroupLink, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	payload := map[string]any{"grid": groupID.StripGroupPrefix(), "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/link/new", 11822, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11822); err != nil {
		return nil, err
	}
	return decodeGroupLink(env.Data)
}

func (s *GroupService) DisableLink(ctx context.Context, groupID model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return err
	}
	payload := map[string]any{"grid": groupID.StripGroupPrefix(), "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/link/disable", 11823, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11823)
}

const maxGroupLinkPages = 20

// NormalizeGroupInviteLink normalizes Zalo group invite deep links to the
// canonical HTTPS form expected by /api/group/link/ginfo (11824) and
// /api/group/link/join (11825):
//   - zalo://... -> https://...
//   - http(s)://chat.zalo.me/g/... -> https://zalo.me/g/...
//   - http(s)://chat.zaloapp.com/g/... -> https://zaloapp.com/g/...
//
// Non-URL strings are returned trimmed unchanged.
func NormalizeGroupInviteLink(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "zalo://") {
		s = "https://" + s[len("zalo://"):]
	} else if strings.HasPrefix(lower, "chat.zalo.me/g/") || strings.HasPrefix(lower, "chat.zaloapp.com/g/") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return s
	}
	hostLower := strings.ToLower(u.Hostname())
	pathLower := strings.ToLower(u.Path)
	if strings.HasPrefix(pathLower, "/g/") {
		switch hostLower {
		case "chat.zalo.me":
			u.Scheme = "https"
			u.Host = "zalo.me"
			return u.String()
		case "chat.zaloapp.com":
			u.Scheme = "https"
			u.Host = "zaloapp.com"
			return u.String()
		}
	}
	return s
}

func mergeGroupLinkMembers(existing []model.MiniProfile, seen map[model.ID]struct{}, add ...[]model.MiniProfile) []model.MiniProfile {
	for _, list := range add {
		for _, m := range list {
			if !m.UID.IsEmpty() {
				if _, dup := seen[m.UID]; dup {
					continue
				}
				seen[m.UID] = struct{}{}
			}
			existing = append(existing, m)
		}
	}
	return existing
}

// GetInfoByLinkPage fetches a single mpage from /api/group/link/ginfo (cmd 11824)
// without multi-page pagination or admin merging.
func (s *GroupService) GetInfoByLinkPage(ctx context.Context, link string, mpage int) (*model.GroupInfo, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if mpage <= 0 {
		mpage = 1
	}
	normalized := NormalizeGroupInviteLink(link)
	payload := map[string]any{
		"link": normalized, "avatar_size": profileAvatarSize, "member_avatar_size": profileAvatarSize, "mpage": mpage,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/link/ginfo", 11824, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11824); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var info model.GroupInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("zalo: decode group info by link: %w", err)
	}
	info.Raw = append(json.RawMessage(nil), data...)
	return &info, nil
}

// GetInfoByLinkAll mirrors Real Zalo PC dThN.getGroupInfoByLink
// (compact-app-pc.pretty.js:574103-574131): normalizes the link, fetches
// mpage=1..N (capped at 20 pages) while hasMoreMember is non-zero, and merges
// page-1 admins ahead of currentMems with UID deduplication.
func (s *GroupService) GetInfoByLinkAll(ctx context.Context, link string) (*model.GroupInfo, error) {
	first, err := s.GetInfoByLinkPage(ctx, link, 1)
	if err != nil {
		return nil, err
	}
	seen := make(map[model.ID]struct{}, len(first.Admins)+len(first.CurrentMems))
	merged := mergeGroupLinkMembers(nil, seen, first.Admins, first.CurrentMems)
	first.CurrentMems = merged

	hasMore := first.HasMoreMember
	for page := 2; hasMore != 0 && page <= maxGroupLinkPages; page++ {
		next, err := s.GetInfoByLinkPage(ctx, link, page)
		if err != nil {
			return nil, err
		}
		if len(next.CurrentMems) == 0 {
			first.HasMoreMember = 0
			break
		}
		first.CurrentMems = mergeGroupLinkMembers(first.CurrentMems, seen, next.CurrentMems)
		first.HasMoreMember = next.HasMoreMember
		hasMore = next.HasMoreMember
	}
	return first, nil
}

// GetInfoByLink resolves a Zalo group invite link via /api/group/link/ginfo
// (cmd 11824). When mpage <= 1, it mirrors Real Zalo PC by normalizing the link,
// merging admins into currentMems (deduplicated), and paginating while
// hasMoreMember is non-zero (bounded to 20 pages). When mpage > 1, it fetches
// only that explicit page.
func (s *GroupService) GetInfoByLink(ctx context.Context, link string, mpage int) (*model.GroupInfo, error) {
	if mpage > 1 {
		return s.GetInfoByLinkPage(ctx, link, mpage)
	}
	return s.GetInfoByLinkAll(ctx, link)
}

func (s *GroupService) JoinByLink(ctx context.Context, link string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	language := s.client.Session().Language
	if language == "" {
		language = "vi"
	}
	normalized := NormalizeGroupInviteLink(link)
	payload := map[string]any{"link": normalized, "clientLang": language}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/link/join", 11825, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11825); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) ListInviteBox(ctx context.Context, req GroupInviteBoxListReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	mpage := req.MPage
	if mpage <= 0 {
		mpage = 1
	}
	invPerPage := req.InvPerPage
	if invPerPage <= 0 {
		invPerPage = 10
	}
	mcount := req.MCount
	if mcount <= 0 {
		mcount = 10
	}
	var lastGroup any = nil
	if req.LastGroup != "" {
		lastGroup = req.LastGroup
	}
	payload := map[string]any{
		"mpage": mpage, "page": req.Page, "invPerPage": invPerPage,
		"mcount": mcount, "lastGroupId": lastGroup,
		"avatar_size": profileAvatarSize, "member_avatar_size": profileAvatarSize,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/inv-box/list", 12170, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12170); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) DeleteInviteBox(ctx context.Context, groupIDs []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	invitations := make([]map[string]string, 0, len(groupIDs))
	for _, gid := range groupIDs {
		invitations = append(invitations, map[string]string{"grid": gid.StripGroupPrefix()})
	}
	invJSON, err := json.Marshal(invitations)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"invitations": string(invJSON), "block": 0}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/inv-box/mdel-inv", 12171, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12171); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) JoinInviteBox(ctx context.Context, groupID model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	language := s.client.Session().Language
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{"grid": groupID.StripGroupPrefix(), "lang": language}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/inv-box/join", 12172, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12172); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) GetInviteBoxInfo(ctx context.Context, groupID model.ID, mcount int, mpage int) (*model.GroupInfo, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	if mcount <= 0 {
		mcount = 10
	}
	if mpage <= 0 {
		mpage = 1
	}
	payload := map[string]any{"grId": groupID.StripGroupPrefix(), "mcount": mcount, "mpage": mpage}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/inv-box/inv-info", 12173, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12173); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var info model.GroupInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("zalo: decode invite box group info: %w", err)
	}
	info.Raw = append(json.RawMessage(nil), data...)
	return &info, nil
}

func (s *GroupService) UpgradeCommunity(ctx context.Context, groupID model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	language := s.client.Session().Language
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"grId": groupID.StripGroupPrefix(), "grid": groupID.StripGroupPrefix(),
		"language": language, "lang": language, "imei": identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/upgrade/community", 12180, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12180); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) GetCommunityQuota(ctx context.Context, groupID model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	language := s.client.Session().Language
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"grId": groupID.StripGroupPrefix(), "grid": groupID.StripGroupPrefix(),
		"language": language, "imei": identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/quota/community", 12181, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12181); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) GetCommunityMemberQuota(ctx context.Context, groupIDs []model.ID) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: group service is unavailable")
	}
	language := s.client.Session().Language
	if language == "" {
		language = "vi"
	}
	grID := ""
	if len(groupIDs) > 0 {
		grID = groupIDs[0].StripGroupPrefix()
	}
	payload := map[string]any{"grId": grID, "grids": model.StripGroupIDs(groupIDs), "language": language}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroup, "/api/group/quota/members-comm", 12182, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12182); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *GroupService) RemoveTopic(ctx context.Context, groupID model.ID, topicID model.ID, boardType int) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: group service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return err
	}
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(), "topicId": topicID,
		"boardType": boardType, "imei": identityIMEI(s.client),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroup, "/api/group/topic/remove", 11829, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11829)
}

func decodeGroupLink(raw json.RawMessage) (*model.GroupLink, error) {
	data, err := responseData(raw)
	if err != nil {
		return nil, err
	}
	var link model.GroupLink
	if err := json.Unmarshal(data, &link); err != nil {
		return nil, fmt.Errorf("zalo: decode group link: %w", err)
	}
	link.Raw = append(json.RawMessage(nil), data...)
	return &link, nil
}

func decodeMultiGroupInfo(raw json.RawMessage) (map[string]model.GroupInfo, error) {
	data, err := responseData(raw)
	if err != nil {
		return nil, err
	}
	var rows map[string]json.RawMessage
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("zalo: decode multi group info: %w", err)
	}
	if wrapped, ok := rows["gridInfoMap"]; ok {
		rows = nil
		if err := json.Unmarshal(wrapped, &rows); err != nil {
			return nil, fmt.Errorf("zalo: decode gridInfoMap: %w", err)
		}
	}
	// Keep the full row just as GetInfoPage does. The PC role and avatar
	// lookup needs topMember, visibility and the presence of setting.
	groups := make(map[string]model.GroupInfo, len(rows))
	for key, row := range rows {
		if len(row) == 0 || string(row) == "null" {
			continue
		}
		var g model.GroupInfo
		if err := json.Unmarshal(row, &g); err != nil {
			return nil, fmt.Errorf("zalo: decode multi group row: %w", err)
		}
		g.Raw = row
		groups[key] = g
	}
	return groups, nil
}

func encodeStringOrMap(m map[string]string) (string, error) {
	clean := make(map[string]string, len(m))
	for k, v := range m {
		clean[model.ID(k).StripGroupPrefix()] = v
	}
	encoded, err := json.Marshal(clean)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func requireGroupID(groupID model.ID) error {
	if groupID.IsEmpty() {
		return errors.New("zalo: group ID is required")
	}
	return nil
}

func responseData(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, errors.New("zalo: API response is empty")
	}
	var nested struct {
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(raw, &nested) == nil && len(nested.Data) > 0 {
		return nested.Data, nil
	}
	return raw, nil
}

func identityIMEI(client *Client) string {
	imei, _, _, _ := client.http.Identity()
	return imei
}
