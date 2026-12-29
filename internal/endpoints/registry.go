package endpoints

import (
	"strings"
	"sync"
	"time"
)

const (
	DomainAuth             = "auth"
	DomainAlias            = "alias"
	DomainChat             = "chat"
	DomainConversation     = "conversation"
	DomainFile             = "file"
	DomainPhoto            = "up_file"
	DomainPhotoOriginal    = "zcloud_up_file"
	DomainFriend           = "friend"
	DomainFriendBoard      = "friend_board"
	DomainGroup            = "group"
	DomainGroupBoard       = "group_board"
	DomainGroupPoll        = "group_poll"
	DomainLabel            = "label"
	DomainMediaStore       = "media_store"
	DomainMediaStoreSendMe = "media_store_send2me"
	DomainProfile          = "profile"
	DomainMobileID         = "zwid"
	DomainSticker          = "sticker"
	DomainVoiceCall        = "voice_call"
	DomainFriendLAN        = "friendLan"
	DomainBoard            = "boards"
	DomainReaction         = "reaction"
	DomainAutoReply        = "auto_reply"
	DomainQuickMessage     = "quick_message"
	DomainRecentSearch     = "recent_search"
	DomainCatalog          = "catalog"
	DomainGroupCloud       = "group_cloud_message"
	DomainChatE2EE         = "chat_e2e"
	DomainGroupE2EE        = "group_e2e"
	DomainSyncAction       = "sync_action"
	DomainPushAction       = "push_act"
	DomainCloudAPI         = "zcloud"
	DomainCloudFamily      = "zfamily"
	DomainFallbackLP       = "fallback_LP"
	DomainZInstantMsg      = "zimsg"
	DomainConsent          = "consent"
	DomainAuthExtra        = "aext"
	DomainMaintenance      = "maintenance"
	DomainBackupPCMobile   = "backuppcmobile"
	DomainEmojiStatus      = "emoji_stt"
	DomainAIFeatures       = "ai_features"
	DomainBanner           = "banner"
)

const (
	DefaultZPWVer     = 694
	DefaultZPWType    = 24
	DefaultLoginType  = 24
	LegacyWebZPWType  = 30
	DefaultBaseDomain = "zalo.me"
	DefaultAuthDomain = "https://wpa.chat.zalo.me"
	DefaultUINDomain  = "https://chat.zalo.me"
)

var defaultFallbacks = map[string]string{
	DomainAuth:             "https://wpa.chat.zalo.me",
	DomainChat:             "https://chat-wpa.chat.zalo.me",
	DomainGroup:            "https://group-wpa.chat.zalo.me",
	DomainFile:             "https://files-wpa.chat.zalo.me",
	DomainPhoto:            "https://files-wpa.chat.zalo.me",
	DomainPhotoOriginal:    "https://files-wpa.chat.zalo.me",
	DomainFriend:           "https://friend-wpa.chat.zalo.me",
	DomainProfile:          "https://profile-wpa.chat.zalo.me",
	DomainMobileID:         "https://zwid.api.zalo.me",
	DomainSticker:          "https://sticker-wpa.chat.zalo.me",
	DomainVoiceCall:        "https://voicecall-wpa.chat.zalo.me",
	DomainConversation:     "https://convers-wpa.chat.zalo.me",
	DomainLabel:            "https://label-wpa.chat.zalo.me",
	DomainAlias:            "https://alias-wpa.chat.zalo.me",
	DomainBoard:            "https://board-wpa.chat.zalo.me",
	DomainGroupBoard:       "https://groupboard-wpa.chat.zalo.me",
	DomainFriendBoard:      "https://friendboard-wpa.chat.zalo.me",
	DomainGroupPoll:        "https://grouppoll-wpa.chat.zalo.me",
	DomainMediaStore:       "https://mediastore-wpa.chat.zalo.me",
	DomainMediaStoreSendMe: "https://mediastore-wpa.chat.zalo.me",
	DomainFriendLAN:        "https://friendlan-wpa.chat.zalo.me",
	DomainReaction:         "https://reaction-wpa.chat.zalo.me",
	DomainAutoReply:        "https://autoreply-wpa.chat.zalo.me",
	DomainQuickMessage:     "https://quickmsg-wpa.chat.zalo.me",
	DomainRecentSearch:     "https://recentsearch-wpa.chat.zalo.me",
	DomainCatalog:          "https://catalog-wpa.chat.zalo.me",
	DomainGroupCloud:       "https://group-cm.chat.zalo.me",
	DomainChatE2EE:         "https://e2ee-wpa.chat.zalo.me",
	DomainGroupE2EE:        "https://groupe2ee-wpa.chat.zalo.me",
	DomainSyncAction:       "https://sync-wpa.chat.zalo.me",
	DomainPushAction:       "https://zinstant-wpa.chat.zalo.me",
	DomainCloudAPI:         "https://zcld.chat.zalo.me",
	DomainCloudFamily:      "https://zfml.chat.zalo.me",
	DomainFallbackLP:       "https://flp-wpa.chat.zalo.me",
	DomainZInstantMsg:      "https://zimsg.chat.zalo.me",
	DomainConsent:          "https://consent.zalo.me",
	DomainAuthExtra:        "https://aextra-wpa.chat.zalo.me",
	DomainMaintenance:      "https://maint.chat.zalo.me",
	DomainBackupPCMobile:   "https://bkpc2mb.zaloapp.com",
	DomainEmojiStatus:      "https://profile-wpa.chat.zalo.me",
	DomainAIFeatures:       "https://aifeatures-wpa.chat.zalo.me",
	DomainBanner:           "https://banner-wpa.chat.zalo.me",
}

type domainPool struct {
	domainType     string
	mainDomain     string
	activeDomain   string
	fallbackDomain string
	candidates     []string
	lastSwitch     time.Time
}

func trimURL(u string) string {
	return strings.TrimRight(strings.TrimSpace(u), "/")
}

type Registry struct {
	mu          sync.RWMutex
	pools       map[string]*domainPool
	wsEndpoints []string
	wsIdx       int
	lpMsg       []string
	lpCtrl      []string
	zpwVer      int
	zpwType     int
	loginType   int
}

func NewRegistry() *Registry {
	pools := make(map[string]*domainPool, len(defaultFallbacks))
	for k, fb := range defaultFallbacks {
		pools[k] = &domainPool{
			domainType:     k,
			mainDomain:     fb,
			activeDomain:   fb,
			fallbackDomain: fb,
			candidates:     []string{fb},
		}
	}
	return &Registry{
		pools:     pools,
		zpwVer:    DefaultZPWVer,
		zpwType:   DefaultZPWType,
		loginType: DefaultLoginType,
	}
}

func (r *Registry) Versions() (zpwVer int, zpwType int, loginType int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.zpwVer, r.zpwType, r.loginType
}

func (r *Registry) SetVersions(zpwVer int, zpwType int, loginType int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if zpwVer > 0 {
		r.zpwVer = zpwVer
	}
	if zpwType > 0 {
		r.zpwType = zpwType
	}
	if loginType > 0 {
		r.loginType = loginType
	}
}

// RestoreVersions restores persisted protocol versions from a saved session
// snapshot, auto-migrating legacy Desktop PC snapshots that saved zpw_type=30
// (Web) with login_type=24 (or unset default PC) to zpw_type=24.
func (r *Registry) RestoreVersions(zpwVer int, zpwType int, loginType int) {
	effectiveLoginType := loginType
	if effectiveLoginType <= 0 {
		r.mu.RLock()
		effectiveLoginType = r.loginType
		r.mu.RUnlock()
	}
	if effectiveLoginType <= 0 {
		effectiveLoginType = DefaultLoginType
	}
	if zpwType == LegacyWebZPWType && effectiveLoginType == DefaultLoginType {
		zpwType = DefaultZPWType
	}
	r.SetVersions(zpwVer, zpwType, loginType)
}

func (r *Registry) SetAuthDomain(urlStr string) {
	cleaned := trimURL(urlStr)
	if cleaned == "" {
		return
	}
	r.mu.Lock()
	r.pools[DomainAuth] = &domainPool{
		domainType:     DomainAuth,
		mainDomain:     cleaned,
		activeDomain:   cleaned,
		fallbackDomain: cleaned,
		candidates:     []string{cleaned},
	}
	r.mu.Unlock()
}

func (r *Registry) Resolve(domainType string) string {
	if strings.HasPrefix(domainType, "https://") || strings.HasPrefix(domainType, "http://") {
		return trimURL(domainType)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.pools[domainType]
	if !ok {
		return DefaultAuthDomain
	}
	if p.activeDomain != p.mainDomain && time.Since(p.lastSwitch) > 5*time.Minute {
		p.activeDomain = p.mainDomain
		p.lastSwitch = time.Now()
	}
	if p.activeDomain != "" {
		return p.activeDomain
	}
	return p.fallbackDomain
}

func (r *Registry) RotateDomain(failedDomainType string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.pools[failedDomainType]
	if !ok || len(p.candidates) <= 1 {
		if ok {
			return p.activeDomain
		}
		return DefaultAuthDomain
	}
	if time.Since(p.lastSwitch) < 5*time.Second {
		return p.activeDomain
	}
	idx := 0
	for i, c := range p.candidates {
		if c == p.activeDomain {
			idx = (i + 1) % len(p.candidates)
			break
		}
	}
	p.activeDomain = p.candidates[idx]
	p.lastSwitch = time.Now()
	return p.activeDomain
}

func (r *Registry) IngestServerConfig(raw map[string]any) {
	if raw == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	if ver, ok := toInt(raw["zpw_ver"]); ok && ver > 0 {
		r.zpwVer = ver
	}
	if tp, ok := toInt(raw["zpw_type"]); ok && tp > 0 {
		r.zpwType = tp
	}
	if loginType, ok := toInt(raw["type"]); ok && loginType > 0 {
		r.loginType = loginType
	}
	if ws := extractURLList(raw["zpw_ws"], "wss://"); len(ws) > 0 {
		r.wsEndpoints = ws
		r.wsIdx = 0
	}
	if lp := extractURLList(raw["zpw_chts_new"], "https://", "http://"); len(lp) > 0 {
		r.lpMsg = lp
	}
	if lp := extractURLList(raw["zpw_ctrs_new"], "https://", "http://"); len(lp) > 0 {
		r.lpCtrl = lp
	}

	v3, _ := raw["zpw_service_map_v3"].(map[string]any)
	newMap, _ := raw["zpw_service_map_new"].(map[string]any)

	for key, val := range v3 {
		canonical := normalizeDomainKey(key)
		candidates := extractURLList(val, "https://", "http://")
		if len(candidates) == 0 {
			if s, ok := val.(string); ok && strings.HasPrefix(s, "http") {
				candidates = []string{trimURL(s)}
			}
		}
		if len(candidates) == 0 {
			continue
		}
		mainDom := candidates[0]
		if newMap != nil {
			if override, ok := newMap[key].(string); ok && strings.HasPrefix(override, "http") {
				mainDom = trimURL(override)
			}
		}
		fb := defaultFallbacks[canonical]
		if fb == "" {
			fb = mainDom
		}
		r.pools[canonical] = &domainPool{
			domainType:     canonical,
			mainDomain:     mainDom,
			activeDomain:   mainDom,
			fallbackDomain: fb,
			candidates:     candidates,
		}
	}

	for key, val := range newMap {
		canonical := normalizeDomainKey(key)
		s, ok := val.(string)
		if !ok || !strings.HasPrefix(s, "http") {
			continue
		}
		cleaned := trimURL(s)
		if existing, exists := r.pools[canonical]; exists {
			existing.mainDomain = cleaned
			existing.activeDomain = cleaned
		} else {
			r.pools[canonical] = &domainPool{
				domainType:     canonical,
				mainDomain:     cleaned,
				activeDomain:   cleaned,
				fallbackDomain: cleaned,
				candidates:     []string{cleaned},
			}
		}
	}
}

func (r *Registry) CurrentWSURL() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.wsEndpoints) == 0 {
		return ""
	}
	idx := r.wsIdx % len(r.wsEndpoints)
	base := r.wsEndpoints[idx]
	sep := "?"
	if strings.Contains(base, "?") {
		sep = "&"
	}
	return base + sep + CommonQuery(r.zpwVer, r.zpwType)
}

func (r *Registry) RotateWSURL() string {
	r.mu.Lock()
	if len(r.wsEndpoints) > 1 {
		r.wsIdx = (r.wsIdx + 1) % len(r.wsEndpoints)
	}
	r.mu.Unlock()
	return r.CurrentWSURL()
}

func (r *Registry) SnapshotServiceMap() (ws []string, services map[string]string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	wsCopy := append([]string(nil), r.wsEndpoints...)
	svc := make(map[string]string, len(r.pools))
	for k, p := range r.pools {
		svc[k] = p.activeDomain
	}
	return wsCopy, svc
}

func (r *Registry) RestoreServiceMap(ws []string, services map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(ws) > 0 {
		r.wsEndpoints = append([]string(nil), ws...)
		r.wsIdx = 0
	}
	for k, dom := range services {
		cleaned := trimURL(dom)
		if cleaned == "" {
			continue
		}
		if p, ok := r.pools[k]; ok {
			p.mainDomain = cleaned
			p.activeDomain = cleaned
		} else {
			r.pools[k] = &domainPool{
				domainType:     k,
				mainDomain:     cleaned,
				activeDomain:   cleaned,
				fallbackDomain: cleaned,
				candidates:     []string{cleaned},
			}
		}
	}
}

func normalizeDomainKey(key string) string {
	switch strings.ToLower(key) {
	case "chat", "chatdomain", "apichatdomain":
		return DomainChat
	case "group", "groupdomain", "apigroupdomain":
		return DomainGroup
	case "sticker", "stickerdomain", "apistickerdomain", "giphy":
		return DomainSticker
	case "friend", "frienddomain", "apifrienddomain":
		return DomainFriend
	case "profile", "profiledomain", "apiprofiledomain":
		return DomainProfile
	case "file", "filedomain", "apifiledomain":
		return DomainFile
	case "conversation", "convers", "conversationdomain", "apiconversationdomain":
		return DomainConversation
	case "alias", "aliasdomain", "apialiasdomain":
		return DomainAlias
	case "label", "labeldomain", "apilabeldomain":
		return DomainLabel
	case "board", "boards", "boarddomain", "apiboarddomain":
		return DomainBoard
	case "group_board", "groupboard", "groupboarddomain", "apigroupboard":
		return DomainGroupBoard
	case "friend_board", "friendboard", "friendboarddomain", "apifriendboard":
		return DomainFriendBoard
	case "group_poll", "grouppoll", "grouppolldomain", "apigrouppolldomain":
		return DomainGroupPoll
	case "media_store", "mediastore", "mediastoredomain", "apimediastoredomain":
		return DomainMediaStore
	case "media_store_send2me", "mediastoresend2me", "apimediasend2memedia":
		return DomainMediaStoreSendMe
	case "voice_call", "voicecall", "voicecalldomain", "apivoicecalldomain":
		return DomainVoiceCall
	case "friendlan", "friend_lan", "friendlandomain", "apilanfriend":
		return DomainFriendLAN
	case "auto_reply", "autoreply", "autoreplydomain":
		return DomainAutoReply
	case "quick_message", "quickmessage", "quickmessagedomain":
		return DomainQuickMessage
	case "recent_search", "recentsearch":
		return DomainRecentSearch
	case "catalog", "catalogdomain":
		return DomainCatalog
	case "group_cloud_message", "groupcloud", "groupclouddomain":
		return DomainGroupCloud
	case "chat_e2e", "chate2ee":
		return DomainChatE2EE
	case "group_e2e", "groupe2ee":
		return DomainGroupE2EE
	case "sync_action", "syncaction":
		return DomainSyncAction
	case "push_act", "pushaction":
		return DomainPushAction
	case "zcloud", "cloud_api":
		return DomainCloudAPI
	case "zfamily", "cloud_family":
		return DomainCloudFamily
	case "fallback_lp", "fallbacklp":
		return DomainFallbackLP
	case "zimsg", "zinstant_msg":
		return DomainZInstantMsg
	case "aext", "auth_extra":
		return DomainAuthExtra
	case "emoji_stt", "emoji_status":
		return DomainEmojiStatus
	case "ai_features", "aifeatures":
		return DomainAIFeatures
	case "banner":
		return DomainBanner
	case "backuppcmobile", "backup_pc_mobile", "backuppcmobiledomain":
		return DomainBackupPCMobile
	case "reaction", "reactiondomain", "apireactiondomain":
		return DomainReaction
	case "auth", "authdomain":
		return DomainAuth
	default:
		return key
	}
}

func CommonQuery(zpwVer, zpwType int) string {
	return "zpw_ver=" + itoa(zpwVer) + "&zpw_type=" + itoa(zpwType)
}

func extractURLList(raw any, prefixes ...string) []string {
	arr, ok := raw.([]any)
	if !ok {
		if sArr, okStr := raw.([]string); okStr {
			out := make([]string, 0, len(sArr))
			for _, item := range sArr {
				if hasAnyPrefix(item, prefixes) {
					out = append(out, trimURL(item))
				}
			}
			return out
		}
		return nil
	}
	seen := make(map[string]struct{}, len(arr))
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		s, ok := item.(string)
		if !ok || !hasAnyPrefix(s, prefixes) {
			continue
		}
		cleaned := trimURL(s)
		if _, dup := seen[cleaned]; dup {
			continue
		}
		seen[cleaned] = struct{}{}
		out = append(out, cleaned)
	}
	return out
}

func hasAnyPrefix(s string, prefixes []string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return false
}

func toInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	default:
		return 0, false
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
