package zalo

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

type Client struct {
	mu             sync.RWMutex
	config         Config
	logger         *slog.Logger
	output         io.Writer
	registry       *endpoints.Registry
	jar            *httpclient.SessionJar
	http           *httpclient.Client
	Auth           *AuthService
	Handle         *Dispatcher
	Message        *MessageService
	File           *FileService
	Group          *GroupService
	Friend         *FriendService
	Profile        *ProfileService
	Conv           *ConvService
	Board          *BoardService
	Poll           *PollService
	Label          *LabelService
	Alias          *AliasService
	QuickMsg       *QuickMsgService
	AutoReply      *AutoReplyService
	Catalog        *CatalogService
	Transfer       *TransferService
	Sticker        *StickerService
	Cloud          *CloudService
	Translate      *TranslateService
	Call           *CallService
	E2EE           *E2EEService
	Setting        *SettingService
	Raw            *RawService
	socket         *ws.Conn
	socketCancel   context.CancelFunc
	eventCtx       context.Context
	uploads        uploadTracker
	requests       socketRequests
	queueCursors   queueCursorState
	broadcast      broadcastSettings
	sendSocketHook func(cmd uint16, subCmd uint8, data any)
	session        SessionSnapshot
	authenticated  bool
	closed         bool
}

func NewClient(cfg Config) (*Client, error) {
	snapshot, err := loadSessionFile(cfg.SessionFile, cfg.SessionCodec)
	if err != nil {
		return nil, fmt.Errorf("zalo: read session: %w", err)
	}

	registry := endpoints.NewRegistry()
	registry.RestoreVersions(snapshot.ZPWVersion, snapshot.ZPWType, snapshot.LoginType)
	if cfg.AuthDomain != "" {
		registry.SetAuthDomain(cfg.AuthDomain)
	}
	registry.RestoreServiceMap(snapshot.WSEndpoints, snapshot.ServiceDomains)

	jar, err := httpclient.NewSessionJar()
	if err != nil {
		return nil, err
	}
	if err := jar.Import(snapshot.Cookies); err != nil {
		return nil, err
	}

	language := cfg.Language
	if language == "" {
		language = snapshot.Language
	}
	if language == "" {
		language = "vi"
	}
	zpwVer, zpwType, loginType := registry.Versions()
	userAgent := httpclient.BuildUserAgent(loginType, zpwVer)
	computerName := cfg.DeviceName
	if computerName == "" {
		computerName = snapshot.ComputerName
	}
	if computerName == "" {
		computerName, _ = os.Hostname()
	}
	firstLaunchTime := snapshot.FirstLaunchTime
	if firstLaunchTime <= 0 {
		firstLaunchTime = time.Now().UnixMilli()
	}
	imei := snapshot.IMEI
	if imei == "" {
		imei, err = newDeviceIMEI(userAgent)
		if err != nil {
			return nil, err
		}
	}

	httpClient, err := httpclient.New(httpclient.Options{
		HTTPClient:      cfg.HTTPClient,
		ProxyURL:        cfg.ProxyURL,
		Jar:             jar,
		Registry:        registry,
		UserAgent:       userAgent,
		IMEI:            imei,
		ComputerName:    computerName,
		Language:        language,
		FirstLaunchTime: firstLaunchTime,
		Timeout:         65 * time.Second,
	})
	if err != nil {
		return nil, err
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	output := cfg.Output
	if output == nil {
		output = os.Stdout
	}

	client := &Client{
		config:   cfg,
		logger:   logger,
		output:   output,
		registry: registry,
		jar:      jar,
		http:     httpClient,
		session:  snapshot,
	}
	client.session.IMEI = imei
	client.session.ComputerName = computerName
	client.session.Language = language
	client.session.FirstLaunchTime = firstLaunchTime
	client.session.ZPWVersion = zpwVer
	client.session.ZPWType = zpwType
	client.session.LoginType = loginType
	client.queueCursors.setStore(cfg.QueueCursorStore)
	client.Auth = &AuthService{client: client}
	client.ensureCoreServices()
	if snapshot.DecryptKey != "" {
		if err := httpClient.SetDecryptKey(snapshot.DecryptKey); err != nil {
			httpClient.Close()
			return nil, fmt.Errorf("zalo: invalid saved decrypt key: %w", err)
		}
	}
	client.Handle = NewDispatcher(cfg.HandlerWorkers)
	client.authenticated = jar.ZPWSek() != "" && snapshot.DecryptKey != ""
	return client, nil
}

func newDeviceIMEI(userAgent string) (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80
	uuid := fmt.Sprintf("%x-%x-%x-%x-%x", id[0:4], id[4:6], id[6:8], id[8:10], id[10:16])
	sum := md5.Sum([]byte(userAgent))
	return uuid + "-" + hex.EncodeToString(sum[:]), nil
}

func (c *Client) SelfID() model.ID {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session.SelfID
}

// UIN returns the session UIN (mapped from getLoginInfo's `dkey` field in Real
// Zalo PC, compact-app-pc.pretty.js:19623306, falling back to explicit `UIN`
// when present). May be empty if the session snapshot predates RawUIN persistence.
func (c *Client) UIN() model.ID {
	if c == nil {
		return ""
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session.RawUIN
}

func (c *Client) SendToMeID() model.ID {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session.Send2MeID
}

// UseMyDocumentIcon reports whether Zalo server config enables the modern
// My Documents icon (my_document_new_icon != 0). Defaults to true when the
// server flag has not been explicitly set to 0/false.
func (c *Client) UseMyDocumentIcon() bool {
	if c == nil {
		return true
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.session.MyDocumentNewIconSet {
		return c.session.MyDocumentNewIcon
	}
	if c.session.MyDocumentNewIcon || len(c.session.Send2MeName) > 0 {
		return true
	}
	return true
}

// Send2MeDisplayName returns the server-configured display name for the
// send-to-me thread ("My Documents" in modern Zalo PC), honoring send2me_name
// for the requested language ("VI"/"EN"/etc.) and falling back to
// "My Documents" when my_document_new_icon is enabled, or send2me_legacyName
// when explicitly disabled.
func (c *Client) Send2MeDisplayName(lang string) string {
	const defaultModernName = "My Documents"
	if c == nil {
		return defaultModernName
	}
	c.mu.RLock()
	sessionLang := c.session.Language
	useNewIcon := !c.session.MyDocumentNewIconSet || c.session.MyDocumentNewIcon
	names := c.session.Send2MeName
	legacyNames := c.session.Send2MeLegacyName
	c.mu.RUnlock()

	key := normalizeServerLangKey(lang, sessionLang)
	if v := lookupLocalizedMap(names, key); v != "" {
		return v
	}
	if useNewIcon {
		return defaultModernName
	}
	if v := lookupLocalizedMap(legacyNames, key); v != "" {
		return v
	}
	return defaultModernName
}

// Send2MeLegacyDisplayName returns the legacy search-alias name configured by
// send2me_legacyName (e.g. "Cloud của tôi" for VI, "My Cloud" for EN).
func (c *Client) Send2MeLegacyDisplayName(lang string) string {
	var sessionLang string
	var legacyNames map[string]string
	if c != nil {
		c.mu.RLock()
		sessionLang = c.session.Language
		legacyNames = c.session.Send2MeLegacyName
		c.mu.RUnlock()
	}
	key := normalizeServerLangKey(lang, sessionLang)
	if v := lookupLocalizedMap(legacyNames, key); v != "" {
		return v
	}
	if key == "EN" {
		return "My Cloud"
	}
	return "Cloud của tôi"
}

// Send2MeNames returns defensive copies of the parsed send2me_name and
// send2me_legacyName language maps from /api/login/getServerInfo.
func (c *Client) Send2MeNames() (name map[string]string, legacyName map[string]string) {
	if c == nil {
		return nil, nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return cloneStringMap(c.session.Send2MeName), cloneStringMap(c.session.Send2MeLegacyName)
}

func (c *Client) ingestServerInfoConfig(config map[string]any) {
	if c == nil || len(config) == 0 {
		return
	}
	c.ingestPhoneSyncConfig(config)
	c.ingestReceiptConfig(config)
	c.ingestMediaStoreConfig(config)
	c.ingestImageLoadConfig(config)
	c.ingestBroadcastConfig(config)
	c.ingestForwardConfig(config)
	c.ingestChatDisplayConfig(config)
	iconVal, hasIcon := parseServerConfigBool(config["my_document_new_icon"])
	send2MeName := parseLocalizedStringMap(config["send2me_name"])
	legacyName := parseLocalizedStringMap(config["send2me_legacyName"])
	if len(legacyName) == 0 {
		legacyName = parseLocalizedStringMap(config["send2me_legacy_name"])
	}
	if !hasIcon && len(send2MeName) == 0 && len(legacyName) == 0 {
		return
	}
	c.mu.Lock()
	if hasIcon {
		c.session.MyDocumentNewIcon = iconVal
		c.session.MyDocumentNewIconSet = true
	}
	if len(send2MeName) > 0 {
		c.session.Send2MeName = send2MeName
	}
	if len(legacyName) > 0 {
		c.session.Send2MeLegacyName = legacyName
	}
	c.mu.Unlock()
}

func parseServerConfigBool(v any) (bool, bool) {
	if v == nil {
		return false, false
	}
	switch val := v.(type) {
	case bool:
		return val, true
	case int:
		return val != 0, true
	case int64:
		return val != 0, true
	case uint:
		return val != 0, true
	case uint64:
		return val != 0, true
	case float64:
		return val != 0, true
	case json.Number:
		if n, err := val.Int64(); err == nil {
			return n != 0, true
		}
		if f, err := val.Float64(); err == nil {
			return f != 0, true
		}
		return false, false
	case string:
		s := strings.TrimSpace(strings.ToLower(val))
		switch s {
		case "1", "true", "yes", "on":
			return true, true
		case "0", "false", "no", "off":
			return false, true
		default:
			return false, false
		}
	default:
		return false, false
	}
}

func parseLocalizedStringMap(v any) map[string]string {
	if v == nil {
		return nil
	}
	switch raw := v.(type) {
	case map[string]string:
		if len(raw) == 0 {
			return nil
		}
		out := make(map[string]string, len(raw))
		for k, val := range raw {
			key := strings.ToUpper(strings.TrimSpace(k))
			val = strings.TrimSpace(val)
			if key != "" && val != "" {
				out[key] = val
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	case map[string]any:
		if len(raw) == 0 {
			return nil
		}
		out := make(map[string]string, len(raw))
		for k, val := range raw {
			s, ok := val.(string)
			if !ok {
				continue
			}
			key := strings.ToUpper(strings.TrimSpace(k))
			s = strings.TrimSpace(s)
			if key != "" && s != "" {
				out[key] = s
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	case string:
		s := strings.TrimSpace(raw)
		if s == "" {
			return nil
		}
		if strings.HasPrefix(s, "{") {
			var decoded map[string]any
			if json.Unmarshal([]byte(s), &decoded) == nil {
				return parseLocalizedStringMap(decoded)
			}
		}
		return map[string]string{"VI": s, "EN": s}
	default:
		return nil
	}
}

func normalizeServerLangKey(lang string, fallback string) string {
	s := strings.TrimSpace(lang)
	if s == "" {
		s = strings.TrimSpace(fallback)
	}
	if s == "" {
		return "VI"
	}
	s = strings.ToUpper(s)
	if idx := strings.IndexAny(s, "-_"); idx > 0 {
		s = s[:idx]
	}
	return s
}

func lookupLocalizedMap(m map[string]string, key string) string {
	if len(m) == 0 {
		return ""
	}
	if v := strings.TrimSpace(m[key]); v != "" {
		return v
	}
	for _, fb := range []string{"VI", "EN"} {
		if v := strings.TrimSpace(m[fb]); v != "" {
			return v
		}
	}
	for _, v := range m {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func cloneStringMap(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// SetQueueCursorStore attaches or replaces the persistent WebSocket offline
// queue cursor store (e.g. SQLite ws_queue_cursors) after NewClient.
func (c *Client) SetQueueCursorStore(store QueueCursorStore) {
	if c == nil {
		return
	}
	c.queueCursors.setStore(store)
}

// QueueCursor returns the active WebSocket offline queue cursor for queueKey
// (for example, "510_0", "511_0", "603_0", "610_0", or "611_0").
func (c *Client) QueueCursor(queueKey string) (QueueCursor, bool) {
	if c == nil {
		return QueueCursor{}, false
	}
	return c.queueCursors.load(queueKey)
}

func (c *Client) Session() SessionSnapshot {
	c.mu.RLock()
	snapshot := c.session
	snapshot.PhoneSync = clonePhoneSyncConfig(snapshot.PhoneSync)
	snapshot.Receipts = snapshot.Receipts.clone()
	jar := c.jar
	c.mu.RUnlock()
	if jar != nil {
		snapshot.Cookies = jar.Export()
	} else {
		snapshot.Cookies = append([]httpclient.StoredCookie(nil), snapshot.Cookies...)
	}
	snapshot.WSEndpoints = append([]string(nil), snapshot.WSEndpoints...)
	snapshot.Send2MeName = cloneStringMap(snapshot.Send2MeName)
	snapshot.Send2MeLegacyName = cloneStringMap(snapshot.Send2MeLegacyName)
	if snapshot.ServiceDomains != nil {
		clonedDomains := make(map[string]string, len(snapshot.ServiceDomains))
		for key, value := range snapshot.ServiceDomains {
			clonedDomains[key] = value
		}
		snapshot.ServiceDomains = clonedDomains
	}
	return snapshot
}

func (c *Client) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	socket := c.socket
	cancelSocket := c.socketCancel
	handle := c.Handle
	c.mu.Unlock()
	if cancelSocket != nil {
		cancelSocket()
	}
	c.requests.disconnect()
	c.uploads.reset()
	if socket != nil {
		_ = socket.Close()
	}
	if handle != nil {
		handle.Close()
	}
	if c.http != nil {
		c.http.Close()
	}
	return nil
}

func (c *Client) snapshotLocked() SessionSnapshot {
	ws, services := c.registry.SnapshotServiceMap()
	c.session.Cookies = c.jar.Export()
	c.session.WSEndpoints = ws
	c.session.ServiceDomains = services
	c.session.ZPWVersion, c.session.ZPWType, c.session.LoginType = c.registry.Versions()
	c.session.SavedAt = time.Now().UTC()
	snapshot := c.session
	snapshot.PhoneSync = clonePhoneSyncConfig(snapshot.PhoneSync)
	snapshot.Receipts = snapshot.Receipts.clone()
	return snapshot
}

func (c *Client) persistSession() error {
	c.mu.Lock()
	snapshot := c.snapshotLocked()
	c.mu.Unlock()
	if err := saveSessionFile(c.config.SessionFile, snapshot, c.config.SessionCodec); err != nil {
		return err
	}
	if c.config.OnSessionChange != nil {
		c.config.OnSessionChange(snapshot)
	}
	return nil
}

func (c *Client) setAuthenticated(selfID model.ID, decryptKey string) error {
	if decryptKey != "" {
		if err := c.http.SetDecryptKey(decryptKey); err != nil {
			return err
		}
	}
	c.mu.Lock()
	if !selfID.IsEmpty() {
		c.session.SelfID = selfID
	}
	if decryptKey != "" {
		c.session.DecryptKey = decryptKey
	}
	c.authenticated = c.jar.ZPWSek() != "" && c.session.DecryptKey != ""
	c.mu.Unlock()
	return nil
}

func (c *Client) isAuthenticated() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.authenticated
}

func (c *Client) ensureCoreServices() {
	if c.Auth == nil {
		c.Auth = &AuthService{client: c}
	}
	if c.Message == nil {
		c.Message = &MessageService{client: c}
	}
	if c.File == nil {
		c.File = &FileService{client: c}
	}
	if c.Group == nil {
		c.Group = &GroupService{client: c}
	}
	if c.Friend == nil {
		c.Friend = &FriendService{client: c}
	}
	if c.Profile == nil {
		c.Profile = &ProfileService{client: c}
	}
	if c.Conv == nil {
		c.Conv = &ConvService{client: c}
	}
	if c.Board == nil {
		c.Board = &BoardService{client: c}
	}
	if c.Poll == nil {
		c.Poll = &PollService{client: c}
	}
	if c.Label == nil {
		c.Label = &LabelService{client: c}
	}
	if c.Alias == nil {
		c.Alias = &AliasService{client: c}
	}
	if c.QuickMsg == nil {
		c.QuickMsg = &QuickMsgService{client: c}
	}
	if c.AutoReply == nil {
		c.AutoReply = &AutoReplyService{client: c}
	}
	if c.Catalog == nil {
		c.Catalog = &CatalogService{client: c}
	}
	if c.Transfer == nil {
		c.Transfer = &TransferService{client: c}
	}
	if c.Sticker == nil {
		c.Sticker = &StickerService{client: c}
	}
	if c.Cloud == nil {
		c.Cloud = &CloudService{client: c}
	}
	if c.Translate == nil {
		c.Translate = &TranslateService{client: c}
	}
	if c.Call == nil {
		c.Call = &CallService{client: c}
	}
	if c.E2EE == nil {
		c.E2EE = &E2EEService{client: c}
	}
	if c.Setting == nil {
		c.Setting = &SettingService{client: c}
	}
	if c.Raw == nil {
		c.Raw = &RawService{client: c}
	}
}

func serverConfigInt(raw any, minimum, maximum int) (int, bool) {
	var n int
	switch v := raw.(type) {
	case int:
		n = v
	case float64:
		n = int(v)
		if float64(n) != v {
			return 0, false
		}
	case json.Number:
		return serverConfigInt(v.String(), minimum, maximum)
	case string:
		var err error
		n, err = strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	return n, n >= minimum && n <= maximum
}
