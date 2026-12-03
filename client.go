package zalo

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

type Client struct {
	mu            sync.RWMutex
	config        Config
	logger        *slog.Logger
	output        io.Writer
	registry      *endpoints.Registry
	jar           *httpclient.SessionJar
	http          *httpclient.Client
	Auth          *AuthService
	Handle        *Dispatcher
	Message       *MessageService
	File          *FileService
	Group         *GroupService
	Friend        *FriendService
	Profile       *ProfileService
	Conv          *ConvService
	Board         *BoardService
	Poll          *PollService
	Label         *LabelService
	Alias         *AliasService
	QuickMsg      *QuickMsgService
	AutoReply     *AutoReplyService
	Catalog       *CatalogService
	Transfer      *TransferService
	Sticker       *StickerService
	Cloud         *CloudService
	Translate     *TranslateService
	Call          *CallService
	E2EE          *E2EEService
	Setting       *SettingService
	Raw           *RawService
	socket        *ws.Conn
	socketCancel  context.CancelFunc
	eventCtx      context.Context
	asyncFiles    sync.Map
	session       SessionSnapshot
	authenticated bool
	closed        bool
}

func NewClient(cfg Config) (*Client, error) {
	snapshot, err := readSessionSnapshot(cfg.SessionFile)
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
	zpwVer, _, loginType := registry.Versions()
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
	client.Auth = &AuthService{client: client}
	client.Handle = NewDispatcher(cfg.HandlerWorkers)
	client.ensureCoreServices()
	if snapshot.DecryptKey != "" {
		if err := httpClient.SetDecryptKey(snapshot.DecryptKey); err != nil {
			return nil, fmt.Errorf("zalo: invalid saved decrypt key: %w", err)
		}
	}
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

func (c *Client) SendToMeID() model.ID {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session.Send2MeID
}

func (c *Client) Session() SessionSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	snapshot := c.session
	snapshot.Cookies = append([]httpclient.StoredCookie(nil), c.session.Cookies...)
	snapshot.WSEndpoints = append([]string(nil), c.session.WSEndpoints...)
	if c.session.ServiceDomains != nil {
		snapshot.ServiceDomains = make(map[string]string, len(c.session.ServiceDomains))
		for key, value := range c.session.ServiceDomains {
			snapshot.ServiceDomains[key] = value
		}
	}
	return snapshot
}

func (c *Client) Close() error {
	c.mu.Lock()
	c.closed = true
	socket := c.socket
	cancelSocket := c.socketCancel
	handle := c.Handle
	c.mu.Unlock()
	if cancelSocket != nil {
		cancelSocket()
	}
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
	return c.session
}

func (c *Client) persistSession() error {
	c.mu.Lock()
	snapshot := c.snapshotLocked()
	c.mu.Unlock()
	if err := writeSessionSnapshot(c.config.SessionFile, snapshot); err != nil {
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
