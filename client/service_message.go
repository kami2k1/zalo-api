package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

var lastClientIDMillis atomic.Int64

func nextClientID() int64 {
	now := time.Now().UnixMilli()
	for {
		prev := lastClientIDMillis.Load()
		next := now
		if next <= prev {
			next = prev + 1
		}
		if lastClientIDMillis.CompareAndSwap(prev, next) {
			return next
		}
	}
}

func resolveClientID(raw string) (any, string) {
	if raw == "" {
		id := nextClientID()
		return id, strconv.FormatInt(id, 10)
	}
	if id, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return id, raw
	}
	return raw, raw
}

func reactionTypeForIcon(icon model.ReactionIcon, explicit int) int {
	if explicit != 0 {
		return explicit
	}
	switch icon {
	case model.ReactClear:
		return -1
	case model.ReactHaha:
		return 0
	case model.ReactCry:
		return 2
	case model.ReactLike:
		return 3
	case model.ReactHeart:
		return 5
	case model.ReactAngry:
		return 20
	case model.ReactWow:
		return 32
	default:
		return 0
	}
}

func parseCliMsgIDInt(raw string) any {
	if id, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return id
	}
	return raw
}

type SendTextReq struct {
	ToUID        model.ID
	Text         string
	Styles       []model.StyleSpan
	Urgency      model.Urgency
	TTL          int64
	ClientID     string
	TextProperty string
}

type SendQuoteReq struct {
	ToUID        model.ID
	Text         string
	Quote        model.QuoteRef
	Styles       []model.StyleSpan
	TextProperty string
	Urgency      model.Urgency
	TTL          int64
	ClientID     string
}

type SendLinkReq struct {
	ToUID       model.ID
	Text        string
	URL         string
	Title       string
	Description string
	Source      string
	Thumbnail   string
	Media       any
	Type        int
	TTL         int64
	ClientID    string
}

type SendStickerReq struct {
	ToUID     model.ID
	StickerID int
	CateID    int
	Type      int
	ZSource   int
	TTL       int64
	ClientID  string
}

type SendGIFReq struct {
	ToUID model.ID
	// ContentID is the optional provider's original JSON id (string or number).
	ContentID json.RawMessage
	ThumbURL  string
	HDURL     string
	SmallURL  string
	Width     int
	Height    int
	Type      int
	ZSource   int
	TTL       int64
	ClientID  string
}

type SendContactReq struct {
	ToUID       model.ID
	ContactUID  model.ID
	Phone       string
	QRCodeURL   string
	IsOA        bool
	OAShortLink string
	TTL         int64
	ClientID    string
}

type ForwardReq struct {
	ToUID    model.ID
	ToUIDs   []any
	MsgType  int
	MsgInfo  string
	TTL      int64
	ClientID string
}

type MultiForwardReq struct {
	ToUIDs   []any
	MsgType  string
	MsgInfo  string
	MsgInfos string
	TTL      int64
}

type UndoReq struct {
	ToUID    model.ID
	MsgID    model.ID
	CliMsgID string
	ClientID int64
}

type MultiUndoReq struct {
	ToUID    model.ID
	Msgs     any
	ClientID int64
}

// DeleteMsgItem matches a single entry in Zalo PC's infoMsgsDel array
// for /api/message/delete (11779) and /api/group/deletemsg (11834).
type DeleteMsgItem struct {
	CliMsgID    string   `json:"cliMsgId"`
	GlobalMsgID model.ID `json:"globalMsgId"`
	OwnerID     model.ID `json:"ownerId"`
	DestID      model.ID `json:"destId,omitempty"`
}

type DeleteMsgReq struct {
	Encrypted bool
	ToUID     model.ID
	MsgID     model.ID
	CliMsgID  string
	OnlyMe    int
	OwnerID   model.ID
	DestID    model.ID
	ClientID  string
	Msgs      []DeleteMsgItem
}

type ReceiptReq struct {
	MsgInfos any
}

type ReactReq struct {
	ToUID    model.ID
	MsgID    model.ID
	CliMsgID string
	MsgType  int
	Icon     model.ReactionIcon
	RType    int
	Source   int
	TTL      int
	ClientID int64
}

// ReactInfos contains reaction envelope IDs, never the IDs of the messages
// that received the reactions. SenderID is the peer for ReactSeen.
type ReactReceiptReq struct {
	SenderID   model.ID
	ReactInfos any
}

type LastSeenReactReq struct {
	// Deprecated: use UserIDs. A legacy list still selects direct chats.
	ReactInfos any
	GroupIDs   []model.ID
	UserIDs    []model.ID
}

type MessageService struct {
	client *Client
}

func (s *MessageService) resolveTargetUID(toUID model.ID) string {
	if s != nil && s.client != nil {
		if toUID == "0" || toUID == s.client.SelfID() {
			if send2Me := s.client.SendToMeID(); !send2Me.IsEmpty() {
				return send2Me.String()
			}
		}
	}
	return toUID.String()
}

type requestPayload map[string]any

func (s *MessageService) SendText(ctx context.Context, req SendTextReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	if req.ToUID.IsEmpty() || req.Text == "" {
		return nil, errors.New("zalo: recipient and text are required")
	}
	imei, _, _, _ := s.client.http.Identity()
	cidVal, cidStr := resolveClientID(req.ClientID)
	payload := requestPayload{
		"message":  req.Text,
		"clientId": cidVal,
		"imei":     imei,
		"toid":     s.resolveTargetUID(req.ToUID),
		"ttl":      req.TTL,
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
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/sms", 11151, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11151); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *MessageService) Quote(ctx context.Context, req SendQuoteReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	if req.ToUID.IsEmpty() || req.Quote.MsgID.IsEmpty() {
		return nil, errors.New("zalo: recipient and quoted message ID are required")
	}
	imei, _, _, _ := s.client.http.Identity()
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
	payload := requestPayload{
		"toid":      s.resolveTargetUID(req.ToUID),
		"message":   req.Text,
		"clientId":  cidVal,
		"qmsgOwner": qOwner.String(),
		"qmsgId":    req.Quote.MsgID.String(),
		"qmsgCliId": req.Quote.CliMsgID,
		"qmsgType":  qType,
		"qmsgTs":    qTs,
		"qmsg":      req.Quote.Text,
		"imei":      imei,
		"qmsgTTL":   req.Quote.TTL,
		"ttl":       req.TTL,
	}
	if req.Quote.AttachJSON != "" {
		payload["qmsgAttach"] = req.Quote.AttachJSON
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
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/quote", 11771, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11771); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *MessageService) SendLink(ctx context.Context, req SendLinkReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	if req.ToUID.IsEmpty() || req.URL == "" {
		return nil, errors.New("zalo: recipient and URL are required")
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
	payload := requestPayload{
		"msg": msgText, "href": req.URL, "src": req.Source, "title": title,
		"desc": req.Description, "language": language, "thumb": req.Thumbnail,
		"type": req.Type, "media": media, "toId": s.resolveTargetUID(req.ToUID), "imei": imei, "mentionInfo": "",
		"clientId": cidVal, "ttl": req.TTL,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/link", 11286, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11286); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func isHexDigitByte(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func isEncodeURIUnescaped(b byte) bool {
	if (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') {
		return true
	}
	switch b {
	case ';', ',', '/', '?', ':', '@', '&', '=', '+', '$', '-', '_', '.', '!', '~', '*', '\'', '(', ')', '#':
		return true
	}
	return false
}

// encodeURIForParseLink mirrors Real Zalo PC fBUP.getLinkInformation
// (compact-app-pc.pretty.js:598817, 848466-848472): applies ECMAScript
// encodeURI semantics without double-encoding valid %XX escape sequences.
func encodeURIForParseLink(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	// If already validly percent-encoded and contains no raw characters that
	// require encodeURI escaping, return as-is (matching isURIEncoded(e)).
	hasValidEscape := false
	needsEscape := false
	for i := 0; i < len(trimmed); i++ {
		b := trimmed[i]
		if b == '%' {
			if i+2 < len(trimmed) && isHexDigitByte(trimmed[i+1]) && isHexDigitByte(trimmed[i+2]) {
				hasValidEscape = true
				i += 2
				continue
			}
			needsEscape = true
			continue
		}
		if !isEncodeURIUnescaped(b) {
			needsEscape = true
		}
	}
	if !needsEscape {
		return trimmed
	}
	if hasValidEscape {
		if decoded, err := url.PathUnescape(trimmed); err == nil && decoded != trimmed {
			// Preserve existing valid %XX sequences while still encoding raw
			// non-ASCII / space characters so mixed URLs don't double-encode.
			var out strings.Builder
			out.Grow(len(trimmed) + 16)
			const hexDigits = "0123456789ABCDEF"
			for i := 0; i < len(trimmed); i++ {
				b := trimmed[i]
				if b == '%' && i+2 < len(trimmed) && isHexDigitByte(trimmed[i+1]) && isHexDigitByte(trimmed[i+2]) {
					out.WriteString(trimmed[i : i+3])
					i += 2
					continue
				}
				if isEncodeURIUnescaped(b) {
					out.WriteByte(b)
				} else {
					out.WriteByte('%')
					out.WriteByte(hexDigits[b>>4])
					out.WriteByte(hexDigits[b&0x0f])
				}
			}
			return out.String()
		}
	}
	var out strings.Builder
	out.Grow(len(trimmed) + 16)
	const hexDigits = "0123456789ABCDEF"
	for i := 0; i < len(trimmed); i++ {
		b := trimmed[i]
		if isEncodeURIUnescaped(b) {
			out.WriteByte(b)
		} else {
			out.WriteByte('%')
			out.WriteByte(hexDigits[b>>4])
			out.WriteByte(hexDigits[b&0x0f])
		}
	}
	return out.String()
}

func (s *MessageService) ParseLink(ctx context.Context, rawURL string) (*model.LinkCard, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	encodedURL := encodeURIForParseLink(rawURL)
	if encodedURL == "" {
		return nil, errors.New("zalo: link URL is required")
	}
	imei, _, _, _ := s.client.http.Identity()
	payload := requestPayload{"link": encodedURL, "version": 1, "imei": imei}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFile, "/api/message/parselink", 11285, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11285); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var card model.LinkCard
	if err := json.Unmarshal(data, &card); err != nil {
		return nil, fmt.Errorf("zalo: decode link card: %w", err)
	}
	card.Raw = append(json.RawMessage(nil), data...)
	return &card, nil
}

// RenewMediaLinkReq configures POST /api/message/renewlink (cmd 12094) matching
// Real Zalo PC fBUP.renewLink (compact-app-pc.pretty.js:599980-600003) for
// refreshing expired media CDN URLs.
type RenewMediaLinkReq struct {
	ToID            model.ID
	MsgType         any
	MsgInfo         map[string]any
	MsgInfoRaw      string
	ClientID        string
	IsGroup         bool
	IsE2EE          bool
	IsPhotoOriginal bool
}

// RenewMediaLink sends Real Zalo PC's exact POST /api/message/renewlink (cmd 12094)
// request ({toId, msgType, msgInfo, clientId, imei, isGroup}) to refresh expired
// media CDN links.
func (s *MessageService) RenewMediaLink(ctx context.Context, req RenewMediaLinkReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	if req.ToID.IsEmpty() {
		return nil, errors.New("zalo: recipient toId is required")
	}
	isGroup := req.IsGroup ||
		strings.HasPrefix(req.ToID.String(), model.GroupIDPrefix) ||
		(!s.client.SendToMeID().IsEmpty() && req.ToID == s.client.SendToMeID())
	isGroupInt := 0
	if isGroup {
		isGroupInt = 1
	}
	msgInfoStr := req.MsgInfoRaw
	if msgInfoStr == "" {
		info := make(map[string]any, len(req.MsgInfo)+2)
		maps.Copy(info, req.MsgInfo)
		if ori, ok := info["oriUrl"].(string); ok && ori != "" {
			if _, hasURL := info["url"]; !hasURL {
				info["url"] = ori
			}
		}
		if _, ok := info["isE2EE"]; !ok {
			if req.IsE2EE {
				info["isE2EE"] = 1
			} else {
				info["isE2EE"] = 0
			}
		}
		if _, ok := info["isOriginal"]; !ok {
			if req.IsPhotoOriginal {
				info["isOriginal"] = 1
			} else {
				info["isOriginal"] = 0
			}
		}
		encoded, err := json.Marshal(info)
		if err != nil {
			return nil, fmt.Errorf("zalo: encode renew media msgInfo: %w", err)
		}
		msgInfoStr = string(encoded)
	}
	cidVal, _ := resolveClientID(req.ClientID)
	payload := requestPayload{
		"toId":     req.ToID.StripGroupPrefix(),
		"msgType":  req.MsgType,
		"msgInfo":  msgInfoStr,
		"clientId": cidVal,
		"imei":     identityIMEI(s.client),
		"isGroup":  isGroupInt,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, "/api/message/renewlink", 12094, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12094); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// RenewLink refreshes web link card metadata by delegating to ParseLink
// (/api/message/parselink, cmd 11285), matching Real Zalo PC. Use
// RenewMediaLink for refreshing expired media CDN links via /api/message/renewlink (12094).
func (s *MessageService) RenewLink(ctx context.Context, rawURL string) (*model.LinkCard, error) {
	return s.ParseLink(ctx, rawURL)
}

func (s *MessageService) ScanURL(ctx context.Context, rawURL string) (*model.URLSafety, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	if rawURL == "" {
		return nil, errors.New("zalo: URL is required")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, "/api/message/scanurl", 12400, requestPayload{"url": rawURL}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12400); err != nil {
		return nil, err
	}
	data, err := responseData(env.Data)
	if err != nil {
		return nil, err
	}
	var safety model.URLSafety
	if err := json.Unmarshal(data, &safety); err != nil {
		return nil, fmt.Errorf("zalo: decode scanurl response: %w", err)
	}
	safety.Raw = append(json.RawMessage(nil), data...)
	return &safety, nil
}

func (s *MessageService) SendSticker(ctx context.Context, req SendStickerReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	if req.ToUID.IsEmpty() || req.StickerID == 0 {
		return nil, errors.New("zalo: recipient and sticker ID are required")
	}
	imei, _, _, _ := s.client.http.Identity()
	zsource := req.ZSource
	if zsource == 0 {
		zsource = 101
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	payload := requestPayload{
		"toid": s.resolveTargetUID(req.ToUID), "stickerId": req.StickerID, "cateId": req.CateID,
		"type": req.Type, "clientId": cidVal, "imei": imei, "zsource": zsource, "ttl": req.TTL,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/sticker", 11154, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11154); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

// The PC sender forwards a truthy gif.id without converting its JSON type.
// A URL-only send must omit contentId, including on the group route.
func addGIFContentID(payload map[string]any, raw json.RawMessage) {
	if len(raw) == 0 {
		return
	}
	var id string
	if json.Unmarshal(raw, &id) == nil {
		if id != "" {
			payload["contentId"] = id
		}
		return
	}
	var number json.Number
	if json.Unmarshal(raw, &number) == nil {
		if n, err := number.Float64(); err == nil && n != 0 {
			payload["contentId"] = number
		}
	}
}

func (s *MessageService) SendGIF(ctx context.Context, req SendGIFReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	if req.ToUID.IsEmpty() || req.HDURL == "" {
		return nil, errors.New("zalo: recipient and GIF URL are required")
	}
	// The URL variant uses type 0 and a decimal string clientId.
	// Type 1 belongs to the separate multipart upload flow.
	_, cidStr := resolveClientID(req.ClientID)
	payload := map[string]any{
		"toid":     s.resolveTargetUID(req.ToUID),
		"clientId": cidStr, "thumb": req.ThumbURL, "href": req.HDURL, "width": req.Width, "height": req.Height,
		"msg": "", "src": req.ZSource, "type": 0, "ttl": req.TTL,
	}
	addGIFContentID(payload, req.ContentID)
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainFile, "/api/message/gif", payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11292); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func (s *MessageService) SendContact(ctx context.Context, req SendContactReq) (*model.SendResult, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	if req.ToUID.IsEmpty() || req.ContactUID.IsEmpty() {
		return nil, errors.New("zalo: recipient and contact UID are required")
	}
	cidVal, cidStr := resolveClientID(req.ClientID)
	payload := requestPayload{
		"toId": s.resolveTargetUID(req.ToUID), "contactId": req.ContactUID.String(), "clientId": cidVal,
		"ttl": req.TTL, "qrCodeUrl": req.QRCodeURL,
	}
	if req.IsOA || req.OAShortLink != "" {
		payload["oaShortLink"] = req.OAShortLink
	} else {
		payload["phone"], payload["vCard"] = req.Phone, req.ContactUID.String()
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/contact", 11774, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11774); err != nil {
		return nil, err
	}
	return decodeSendResult(env.Data, cidStr)
}

func isMultiForwardMsgInfo(msgInfo string) bool {
	if msgInfo == "" {
		return false
	}
	var m map[string]any
	if json.Unmarshal([]byte(msgInfo), &m) != nil {
		return false
	}
	for _, mediaKey := range []string{"url", "oriUrl", "voiceUrl", "videoUrl", "href", "contactUid", "lat"} {
		if _, ok := m[mediaKey]; ok {
			return false
		}
	}
	for _, multiKey := range []string{"message", "emoId", "link"} {
		if _, ok := m[multiKey]; ok {
			return true
		}
	}
	return false
}

func multiForwardMsgType(msgType int, msgInfo string) string {
	var m map[string]any
	if json.Unmarshal([]byte(msgInfo), &m) == nil {
		if _, ok := m["emoId"]; ok {
			return "2"
		}
		if _, ok := m["link"]; ok {
			return "3"
		}
	}
	switch msgType {
	case 2, 9:
		return "2"
	case 3, 10:
		return "3"
	default:
		return "1"
	}
}

func (s *MessageService) Forward(ctx context.Context, req ForwardReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	target := req.ToUID
	if target.IsEmpty() && len(req.ToUIDs) > 0 {
		target = model.ID(fmt.Sprint(req.ToUIDs[0]))
	}
	if req.MsgType == 0 || req.MsgType >= 8 || isMultiForwardMsgInfo(req.MsgInfo) {
		targets := req.ToUIDs
		if len(targets) == 0 && !target.IsEmpty() {
			cidVal, _ := resolveClientID(req.ClientID)
			targets = []any{map[string]any{
				"toUid":    s.resolveTargetUID(target),
				"clientId": cidVal,
				"ttl":      req.TTL,
			}}
		}
		return s.MultiForward(ctx, MultiForwardReq{
			ToUIDs:  targets,
			MsgType: multiForwardMsgType(req.MsgType, req.MsgInfo),
			MsgInfo: req.MsgInfo,
			TTL:     req.TTL,
		})
	}
	imei, _, _, _ := s.client.http.Identity()
	cidVal, _ := resolveClientID(req.ClientID)
	payload := requestPayload{
		"toId":     s.resolveTargetUID(target),
		"msgType":  req.MsgType,
		"msgInfo":  req.MsgInfo,
		"clientId": cidVal,
		"imei":     imei,
		"ttl":      req.TTL,
		"zsource":  -1,
	}
	if req.MsgType == 6 {
		delete(payload, "zsource")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, "/api/message/forward", 11199, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11199); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) MultiForward(ctx context.Context, req MultiForwardReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	imei, _, _, _ := s.client.http.Identity()
	toIds := make([]any, 0, len(req.ToUIDs))
	for _, item := range req.ToUIDs {
		if m, ok := item.(map[string]any); ok {
			toIds = append(toIds, m)
			continue
		}
		uid := s.resolveTargetUID(model.ID(fmt.Sprint(item)))
		toIds = append(toIds, map[string]any{
			"toUid":    uid,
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
	payload := requestPayload{
		"toIds":    toIds,
		"imei":     imei,
		"ttl":      req.TTL,
		"zsource":  -1,
		"msgType":  msgType,
		"totalIds": len(toIds),
		"msgInfo":  msgInfo,
	}
	if req.MsgInfos != "" && req.MsgInfo == "" {
		payload["msgInfos"] = req.MsgInfos
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainFile, "/api/message/mforward", 12440, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12440); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) Undo(ctx context.Context, req UndoReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	cid := req.ClientID
	if cid == 0 {
		cid = nextClientID()
	}
	payload := requestPayload{
		"msgId": req.MsgID.String(), "clientId": cid, "cliMsgIdUndo": req.CliMsgID,
		"toid": s.resolveTargetUID(req.ToUID),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/undo", 11281, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11281); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) MultiUndo(ctx context.Context, req MultiUndoReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	imei, _, _, _ := s.client.http.Identity()
	cid := req.ClientID
	if cid == 0 {
		cid = nextClientID()
	}
	payload := requestPayload{
		"msgs": req.Msgs, "toid": s.resolveTargetUID(req.ToUID), "clientId": cid, "imei": imei,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/multi_undo", 12115, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12115); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) Delete(ctx context.Context, req DeleteMsgReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	imei, _, _, _ := s.client.http.Identity()
	target := s.resolveTargetUID(req.ToUID)
	selfID := s.client.SelfID()
	onlyMe := 0
	if req.OnlyMe == 1 {
		onlyMe = 1
	}
	outerCliMsgID := req.ClientID
	if outerCliMsgID == "" {
		outerCliMsgID = strconv.FormatInt(nextClientID(), 10)
	}
	msgs := buildDirectDeleteItems(req, model.ID(target), selfID)
	payload := requestPayload{
		"toid":     target,
		"cliMsgId": outerCliMsgID,
		"msgs":     msgs,
		"onlyMe":   onlyMe,
		"imei":     imei,
	}
	if req.Encrypted {
		payload["destType"] = 3
		return s.client.E2EE.Delete(ctx, payload)
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/delete", 11779, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11779); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func buildDirectDeleteItems(req DeleteMsgReq, target model.ID, selfID model.ID) []DeleteMsgItem {
	normalize := func(item DeleteMsgItem) DeleteMsgItem {
		if item.OwnerID.IsEmpty() || item.OwnerID == "0" {
			item.OwnerID = selfID
		}
		if item.DestID.IsEmpty() {
			item.DestID = target
		}
		if !item.DestID.IsEmpty() && !selfID.IsEmpty() && !item.OwnerID.IsEmpty() && item.OwnerID != selfID {
			item.DestID = selfID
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
	destID := req.DestID
	if destID.IsEmpty() {
		destID = target
	}
	return []DeleteMsgItem{normalize(DeleteMsgItem{
		CliMsgID:    req.CliMsgID,
		GlobalMsgID: req.MsgID,
		OwnerID:     ownerID,
		DestID:      destID,
	})}
}

// DeleteConversation preserves the old single-ID API for an outgoing message
// whose client and server IDs are identical. Only deletion for this account
// is supported. Use DeleteConversationAt for an actual conversation preview.
func (s *MessageService) DeleteConversation(ctx context.Context, toUID model.ID, lastMsgID string, onlyMe int) (json.RawMessage, error) {
	return s.DeleteConversationWithIDs(ctx, toUID, lastMsgID, lastMsgID, onlyMe)
}

// DeleteConversationWithIDs is for a last message sent by this account.
// Use DeleteConversationAt to specify the actual author and encryption mode.
func (s *MessageService) DeleteConversationWithIDs(ctx context.Context, toUID model.ID, cliMsgID, globalMsgID string, onlyMe int) (json.RawMessage, error) {
	return s.DeleteConversationAt(ctx, toUID, ConversationWatermark{OwnerID: "0", CliMsgID: cliMsgID, GlobalMsgID: model.ID(globalMsgID)}, false)
}

// DeleteConversationAt deletes this account's history through last, inclusive.
func (s *MessageService) DeleteConversationAt(ctx context.Context, toUID model.ID, last ConversationWatermark, encrypted bool) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	return s.client.deleteConversationAt(ctx, toUID, last, false, encrypted)
}

func (s *MessageService) MarkDelivered(ctx context.Context, req ReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	payload, err := legacyReceiptPayload(req, false, false)
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/delivered", 11153, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11153); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) MarkDeliveredV2(ctx context.Context, req ReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	msgInfos, err := normalizeReceiptMsgInfos(req.MsgInfos)
	if err != nil {
		return nil, err
	}
	imei, _, _, _ := s.client.http.Identity()
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/deliveredv2", 12117, requestPayload{"msgInfos": msgInfos, "imei": imei}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12117); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) MarkSeen(ctx context.Context, req ReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	payload, err := legacyReceiptPayload(req, false, true)
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/seen", 11150, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11150); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func normalizeReceiptMsgInfos(raw any) (any, error) {
	if raw == nil {
		return "", nil
	}
	switch v := raw.(type) {
	case string:
		return v, nil
	case json.RawMessage:
		return string(v), nil
	case []byte:
		return string(v), nil
	default:
		encoded, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		return string(encoded), nil
	}
}

func (s *MessageService) MarkSeenV2(ctx context.Context, req ReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	msgInfos, err := normalizeReceiptMsgInfos(req.MsgInfos)
	if err != nil {
		return nil, err
	}
	imei, _, _, _ := s.client.http.Identity()
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/seenv2", 12118, requestPayload{"msgInfos": msgInfos, "imei": imei}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12118); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) Typing(ctx context.Context, toUID model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: message service is unavailable")
	}
	if toUID.IsEmpty() {
		return errors.New("zalo: recipient is required")
	}
	imei, _, _, _ := s.client.http.Identity()
	env, err := s.client.http.SessionPost(ctx, endpoints.DomainChat, "/api/message/typing", requestPayload{"toid": s.resolveTargetUID(toUID), "destType": 3, "imei": imei}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11144)
}

func (s *MessageService) GetStatus(ctx context.Context, toUID model.ID, msgID model.ID, cliMsgID string) (*model.MsgStatus, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	paramJSON, err := json.Marshal(map[string]any{
		"data": []map[string]any{{"tId": s.resolveTargetUID(toUID)}},
	})
	if err != nil {
		return nil, err
	}
	payload := requestPayload{"param": string(paramJSON)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainChat, "/api/message/getStatusMsg", 12016, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12016); err != nil {
		return nil, err
	}
	return &model.MsgStatus{MsgID: msgID, Raw: append(json.RawMessage(nil), env.Data...)}, nil
}

func (s *MessageService) FetchImportant(ctx context.Context, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	if count <= 0 {
		count = 50
	}
	uid := s.client.SelfID().String()
	payload := requestPayload{"limit": count, "uid": uid}
	if page > 1 {
		payload["newestId"] = fmt.Sprint(page)
	} else {
		payload["lastId"] = "-1"
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainChat, "/api/message/fetchImportant", 12114, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12114); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) React(ctx context.Context, req ReactReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	if req.ToUID.IsEmpty() || req.MsgID.IsEmpty() {
		return nil, errors.New("zalo: recipient and message ID are required")
	}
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
	payload := requestPayload{
		"react_list": []map[string]any{{"message": string(innerMsg), "clientId": cid}},
		"toid":       s.resolveTargetUID(req.ToUID),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainReaction, "/api/message/reaction", 12410, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12410); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) ReactDelivered(ctx context.Context, req ReactReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	ids, err := reactionEnvelopeIDs(req.ReactInfos)
	if err != nil {
		return nil, err
	}
	payload := requestPayload{"msg_ids": ids, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainReaction, "/api/message/react_delivered", 12423, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12423); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) ReactSeen(ctx context.Context, req ReactReceiptReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	ids, err := reactionEnvelopeIDs(req.ReactInfos)
	if err != nil {
		return nil, err
	}
	if req.SenderID.IsEmpty() || req.SenderID == "0" {
		return nil, errors.New("zalo: missing reaction peer")
	}
	payload := requestPayload{"seenInfos": []map[string]any{{"uid": req.SenderID, "msgIds": ids}}, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainReaction, "/api/message/react_seen", 12448, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12448); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) GetLastSeenReact(ctx context.Context, req LastSeenReactReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: message service is unavailable")
	}
	users := req.UserIDs
	if req.ReactInfos != nil {
		if len(users) != 0 {
			return nil, errors.New("zalo: specify one list of direct chats")
		}
		var err error
		if users, err = reactionEnvelopeIDs(req.ReactInfos); err != nil {
			return nil, err
		}
	}
	for _, id := range req.GroupIDs {
		if err := requireGroupID(id); err != nil {
			return nil, err
		}
	}
	for _, id := range users {
		if id.IsEmpty() || id == "0" {
			return nil, errors.New("zalo: invalid reaction peer")
		}
	}
	payload := requestPayload{"group": model.StripGroupIDs(req.GroupIDs), "oneone": model.StringsFromIDs(users)}
	// The renderer uses 614 while connected and falls back to the HTTP
	// endpoint if the socket cannot resolve the request.
	if raw, err := s.client.requestSocket(ctx, ws.CmdGetLastSeenReact, payload, 3*time.Second); err == nil {
		if data, err := preloadResponse(raw, int(ws.CmdGetLastSeenReact)); err == nil {
			var wire struct {
				Clear []json.RawMessage `json:"clearUnreadInfo"`
			}
			if json.Unmarshal(data, &wire) == nil && wire.Clear != nil {
				return data, nil
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainReaction, "/api/react/gLastSn", 12450, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12450); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *MessageService) KeepAlive(ctx context.Context) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: message service is unavailable")
	}
	payload := map[string]any{"imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainChat, "/keepalive", 11770, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11770)
}

func decodeSendResult(raw json.RawMessage, clientID string) (*model.SendResult, error) {
	var response struct {
		ClientID model.ID        `json:"clientId"`
		MsgID    model.ID        `json:"msgId"`
		Data     json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return nil, fmt.Errorf("zalo: decode send response: %w", err)
	}
	if len(response.Data) > 0 {
		var nested struct {
			ClientID model.ID `json:"clientId"`
			MsgID    model.ID `json:"msgId"`
		}
		if err := json.Unmarshal(response.Data, &nested); err == nil {
			if response.ClientID.IsEmpty() {
				response.ClientID = nested.ClientID
			}
			if response.MsgID.IsEmpty() {
				response.MsgID = nested.MsgID
			}
		}
	}
	cid := response.ClientID.String()
	if cid == "" {
		cid = clientID
	}
	return &model.SendResult{ClientID: cid, MsgID: response.MsgID, Raw: append(json.RawMessage(nil), raw...)}, nil
}

var _ *httpclient.Envelope
