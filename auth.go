package zalo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/kami2k1/zalo-api/internal/crypto"
	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/internal/qr"
	"github.com/kami2k1/zalo-api/model"
)

type AuthService struct {
	mu     sync.Mutex
	client *Client
}

type QRState string

const (
	QRStateRequesting     QRState = "requesting"
	QRStateWaitingScan    QRState = "waiting_scan"
	QRStateWaitingConfirm QRState = "waiting_confirm"
	QRStateAuthenticated  QRState = "authenticated"
)

// QRScanInfo contains the scanned account metadata returned by chk_wait_scan
// before the mobile device confirms login.
type QRScanInfo struct {
	Avatar      string          `json:"avatar,omitempty"`
	DisplayName string          `json:"display_name,omitempty"`
	UID         model.ID        `json:"uid,omitempty"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

type LoginQROptions struct {
	PrintTerminal bool
	SavePNGPath   string
	Force         bool
	OnState       func(QRState)
	// OnQRImage delivers a new PNG to the local UI, including renewals.
	// The caller can omit SavePNGPath to keep the image in memory.
	OnQRImage func([]byte)
	// OnScanned delivers scanned account avatar & display name from chk_wait_scan
	// while waiting for confirmation on the mobile device.
	OnScanned func(QRScanInfo)
}

type qrLoginData struct {
	Base64QR       string   `json:"base64_qr"`
	Base64QRAlt    string   `json:"base64Qr"`
	QRCount        string   `json:"qr_cnt"`
	QRCountAlt     string   `json:"qrCnt"`
	WaitScan       string   `json:"chk_wait_scan"`
	WaitScanAlt    string   `json:"chkWaitScan"`
	WaitConfirm    string   `json:"chk_wait_cfirm"`
	WaitConfirmAlt string   `json:"chkWaitCfirm"`
	Retry          int      `json:"qr_retry"`
	Timeout        int      `json:"qr_timeout"`
	TokenID        string   `json:"token_id"`
	TokenIDAlt     string   `json:"tokenId"`
	NTK            string   `json:"ntk"`
	UID            model.ID `json:"uid"`
	MasterID       model.ID `json:"master_id"`
}

type pollResult struct {
	Data         json.RawMessage
	ErrorCode    int
	ErrorMessage string
}

func (d qrLoginData) image() string {
	if d.Base64QR != "" {
		return d.Base64QR
	}
	return d.Base64QRAlt
}

func (d qrLoginData) waitScan() string {
	if d.WaitScan != "" {
		return d.WaitScan
	}
	return d.WaitScanAlt
}

func (d qrLoginData) waitConfirm() string {
	if d.WaitConfirm != "" {
		return d.WaitConfirm
	}
	return d.WaitConfirmAlt
}

func (d qrLoginData) qrText() string {
	if d.NTK != "" {
		return d.NTK
	}
	if d.QRCount != "" {
		return d.QRCount
	}
	if d.QRCountAlt != "" {
		return d.QRCountAlt
	}
	if d.TokenID != "" {
		return d.TokenID
	}
	return d.TokenIDAlt
}

func (d qrLoginData) retryCount() int {
	if d.Retry < 1 || d.Retry > 20 {
		return 3
	}
	return d.Retry
}

func (d qrLoginData) timeout() time.Duration {
	if d.Timeout < 1 || d.Timeout > 600 {
		return 180 * time.Second
	}
	return time.Duration(d.Timeout) * time.Second
}

func (a *AuthService) LoginQR(ctx context.Context, options LoginQROptions) error {
	if a == nil || a.client == nil {
		return errors.New("zalo: auth service is unavailable")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client.isAuthenticated() && !options.Force {
		refreshCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		err := a.refreshSessionLocked(refreshCtx)
		cancel()
		if err != nil {
			return fmt.Errorf("zalo: refresh saved session: %w", err)
		}
		a.notifyState(options, QRStateAuthenticated)
		return nil
	}
	if options.OnState == nil && options.OnQRImage == nil && !options.PrintTerminal && options.SavePNGPath == "" {
		return errors.New("zalo: QR output is required; set OnQRImage, PrintTerminal or SavePNGPath")
	}
	if options.PrintTerminal && a.client.output == nil {
		return errors.New("zalo: terminal output is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	a.client.mu.Lock()
	a.client.authenticated = false
	a.client.mu.Unlock()
	if options.Force || a.client.http.DecryptKey() != "" {
		a.resetSession()
	}
	a.notifyState(options, QRStateRequesting)
	if _, err := a.GetServerInfo(ctx); err != nil {
		return fmt.Errorf("zalo: get server info: %w", err)
	}

	imei, computerName, language, _ := a.client.http.Identity()
	payload := map[string]any{
		"language":      language,
		"client_time":   time.Now().Unix(),
		"imei":          imei,
		"computer_name": computerName,
		"logged_uids":   "",
		"self_g":        0,
		"qr_form":       0,
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/login/reqqr", "reqqr", payload, false)
	if err != nil {
		return fmt.Errorf("zalo: request login QR: %w", err)
	}
	if err := checkEnvelope(env, 11133); err != nil {
		return err
	}
	qrData, err := decodeQRLoginData(env.Data)
	if err != nil {
		return fmt.Errorf("zalo: decode login QR response: %w", err)
	}
	if qrData.waitScan() == "" {
		return errors.New("zalo: QR response is missing scan polling URL")
	}
	if err := a.validatePollURL(qrData.waitScan()); err != nil {
		return err
	}
	if err := a.presentQR(qrData, options); err != nil {
		return err
	}
	a.notifyState(options, QRStateWaitingScan)

	scanData, err := a.pollQR(ctx, &qrData, options)
	if err != nil {
		return err
	}
	if confirmURL := fieldString(scanData, "chk_wait_cfirm", "chkWaitCfirm"); confirmURL != "" {
		qrData.WaitConfirm = confirmURL
	}
	if qrData.waitConfirm() == "" {
		return errors.New("zalo: QR response is missing confirmation polling URL")
	}
	if err := a.validatePollURL(qrData.waitConfirm()); err != nil {
		return err
	}
	if options.OnScanned != nil {
		options.OnScanned(parseQRScanInfo(scanData))
	}
	a.notifyState(options, QRStateWaitingConfirm)

	loginData, err := a.pollLoginConfirmation(ctx, qrData)
	if err != nil {
		return err
	}
	var confirmed struct {
		UID     model.ID `json:"uid"`
		DKey    string   `json:"dkey"`
		ZPWSek  string   `json:"zpw_sek"`
		ZPWKT   string   `json:"zpw_kt"`
		Profile struct {
			PhoneNumber string `json:"phonenum"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(loginData, &confirmed); err != nil {
		return fmt.Errorf("zalo: decode QR confirmation: %w", err)
	}
	if confirmed.ZPWSek == "" {
		return errors.New("zalo: QR confirmation did not include zpw_sek")
	}
	if err := a.client.jar.SetAppCookie(confirmed.ZPWSek); err != nil {
		return fmt.Errorf("zalo: store login cookie: %w", err)
	}
	if !confirmed.UID.IsEmpty() || confirmed.DKey != "" {
		a.client.mu.Lock()
		if !confirmed.UID.IsEmpty() {
			a.client.session.SelfID = confirmed.UID
		}
		if dkey := strings.TrimSpace(confirmed.DKey); dkey != "" {
			a.client.session.RawUIN = model.ID(dkey)
		}
		a.client.mu.Unlock()
	}
	if err := a.loadLoginInfo(ctx); err != nil {
		return err
	}
	if err := a.client.persistSession(); err != nil {
		return fmt.Errorf("zalo: save session: %w", err)
	}
	a.notifyState(options, QRStateAuthenticated)
	return nil
}

func parseQRScanInfo(raw json.RawMessage) QRScanInfo {
	info := QRScanInfo{
		Avatar:      fieldString(raw, "avatar", "avatar_url"),
		DisplayName: fieldString(raw, "display_name", "displayName"),
		UID:         model.ID(fieldString(raw, "uid")),
	}
	if len(raw) > 0 {
		info.Raw = append(json.RawMessage(nil), raw...)
	}
	return info
}

func (a *AuthService) GetServerInfo(ctx context.Context) (json.RawMessage, error) {
	imei, computerName, _, _ := a.client.http.Identity()
	zpwVer, _, loginType := a.client.registry.Versions()
	params := map[string]string{
		"imei":           imei,
		"type":           fmt.Sprint(loginType),
		"client_version": fmt.Sprint(zpwVer),
		"computer_name":  computerName,
		"sp_mtn":         "-1",
		"bkt":            "-1",
	}
	env, err := a.client.http.GetPlainSigned(ctx, endpoints.DomainAuth, "/api/login/getServerInfo", "getserverinfo", params)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11323); err != nil {
		return nil, err
	}
	if len(env.Data) > 0 && string(env.Data) != "null" {
		var config map[string]any
		if err := json.Unmarshal(env.Data, &config); err != nil {
			return nil, fmt.Errorf("zalo: decode server info: %w", err)
		}
		a.client.registry.IngestServerConfig(config)
		a.client.ingestServerInfoConfig(config)
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) LoginSession(ctx context.Context, snapshot SessionSnapshot) error {
	if a == nil || a.client == nil {
		return errors.New("zalo: auth service is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if snapshot.Version != 0 && snapshot.Version != sessionSnapshotVersion {
		return ErrUnsupportedSessionVersion
	}
	if len(snapshot.Cookies) == 0 {
		return errors.New("zalo: session snapshot has no cookies")
	}
	if snapshot.DecryptKey == "" {
		return ErrMissingDecryptKey
	}
	if err := crypto.ValidateSessionKey(snapshot.DecryptKey); err != nil {
		return err
	}
	jar, err := httpclient.NewSessionJar()
	if err != nil {
		return err
	}
	if err := jar.Import(snapshot.Cookies); err != nil {
		return err
	}
	if jar.ZPWSek() == "" {
		return ErrNotAuthenticated
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	a.resetSession()
	if err := a.client.jar.Import(jar.Export()); err != nil {
		return err
	}
	if err := a.client.http.SetDecryptKey(snapshot.DecryptKey); err != nil {
		return err
	}
	a.client.http.SetIdentity(snapshot.IMEI, snapshot.ComputerName, snapshot.FirstLaunchTime)
	if snapshot.Language != "" {
		a.client.http.SetLanguage(snapshot.Language)
	}
	// Persist the effective device identity even for partial session imports.
	snapshot.IMEI, snapshot.ComputerName, snapshot.Language, snapshot.FirstLaunchTime = a.client.http.Identity()
	a.client.registry.RestoreVersions(snapshot.ZPWVersion, snapshot.ZPWType, snapshot.LoginType)
	snapshot.ZPWVersion, snapshot.ZPWType, snapshot.LoginType = a.client.registry.Versions()
	a.client.registry.RestoreServiceMap(snapshot.WSEndpoints, snapshot.ServiceDomains)
	snapshot.Send2MeName = cloneStringMap(snapshot.Send2MeName)
	snapshot.Send2MeLegacyName = cloneStringMap(snapshot.Send2MeLegacyName)
	snapshot.PhoneSync = clonePhoneSyncConfig(snapshot.PhoneSync)
	snapshot.Receipts = snapshot.Receipts.clone()
	a.client.mu.Lock()
	a.client.session = snapshot
	a.client.authenticated = a.client.jar.ZPWSek() != ""
	a.client.mu.Unlock()
	if !a.client.isAuthenticated() {
		return ErrNotAuthenticated
	}
	return a.client.persistSession()
}

func (a *AuthService) pollQR(ctx context.Context, current *qrLoginData, options LoginQROptions) (json.RawMessage, error) {
	_, _, language, _ := a.client.http.Identity()
	for restart := 0; restart < 4; restart++ {
		data, err := a.poll(ctx, withPollLang(current.waitScan(), language), current.retryCount(), current.timeout(), true)
		if err != nil {
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.ErrorCode != CodeScanRenewQR {
				return nil, err
			}
			var renewed qrLoginData
			if err := json.Unmarshal(apiErr.Data, &renewed); err != nil {
				return nil, fmt.Errorf("zalo: decode replacement QR: %w", err)
			}
			mergeQRLoginData(current, renewed)
			if current.image() == "" && current.qrText() == "" {
				return nil, errors.New("zalo: server requested a new QR but returned no QR data")
			}
			if current.waitScan() == "" {
				return nil, errors.New("zalo: replacement QR has no scan polling URL")
			}
			if err := a.validatePollURL(current.waitScan()); err != nil {
				return nil, err
			}
			if err := a.presentQR(*current, options); err != nil {
				return nil, err
			}
			a.notifyState(options, QRStateWaitingScan)
			continue
		}
		return data, nil
	}
	return nil, errors.New("zalo: QR was renewed too many times")
}

func (a *AuthService) pollLoginConfirmation(ctx context.Context, qrData qrLoginData) (json.RawMessage, error) {
	return a.poll(ctx, qrData.waitConfirm(), qrData.retryCount(), qrData.timeout(), false)
}

func (a *AuthService) poll(ctx context.Context, pollURL string, attempts int, timeout time.Duration, allowRenew bool) (json.RawMessage, error) {
	if err := a.validatePollURL(pollURL); err != nil {
		return nil, err
	}
	if attempts < 1 {
		attempts = 1
	}
	if timeout <= 0 {
		timeout = 180 * time.Second
	}
	var last pollResult
	for attempt := 0; attempt < attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		requestCtx, cancel := context.WithTimeout(ctx, timeout+5*time.Second)
		env, err := a.client.http.GetRawURL(requestCtx, pollURL, timeout+5*time.Second)
		cancel()
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if isPollTimeout(err) {
				last = pollResult{ErrorCode: CodeQRExpired, ErrorMessage: err.Error()}
				if attempt+1 == attempts {
					return nil, &APIError{ServiceCode: 11133, ErrorCode: CodeQRExpired, Message: err.Error()}
				}
				continue
			}
			if attempt+1 == attempts {
				return nil, err
			}
			continue
		}
		last = pollResult{Data: append(json.RawMessage(nil), env.Data...), ErrorCode: env.ErrorCode, ErrorMessage: env.ErrorMessage}
		if env.ErrorCode == 0 && len(env.Data) > 0 && string(env.Data) != "null" {
			return append(json.RawMessage(nil), env.Data...), nil
		}
		if allowRenew && env.ErrorCode == CodeScanRenewQR {
			return nil, &APIError{ServiceCode: 11133, ErrorCode: env.ErrorCode, Message: env.ErrorMessage, Data: append(json.RawMessage(nil), env.Data...)}
		}
		if env.ErrorCode == CodeQRExpired {
			if attempt+1 == attempts {
				return nil, &APIError{ServiceCode: 11133, ErrorCode: env.ErrorCode, Message: env.ErrorMessage, Data: append(json.RawMessage(nil), env.Data...)}
			}
			continue
		}
		if env.ErrorCode != 0 {
			return nil, &APIError{ServiceCode: 11133, ErrorCode: env.ErrorCode, Message: env.ErrorMessage, Data: append(json.RawMessage(nil), env.Data...)}
		}
	}
	if last.ErrorCode != 0 {
		return nil, &APIError{ServiceCode: 11133, ErrorCode: last.ErrorCode, Message: last.ErrorMessage, Data: last.Data}
	}
	return nil, ErrQRExpired
}

func isPollTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var httpErr *httpclient.HTTPError
	return errors.As(err, &httpErr) && httpErr.StatusCode == http.StatusRequestTimeout
}

func withPollLang(rawURL, lang string) string {
	if lang == "" {
		lang = "vi"
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	q := u.Query()
	if q.Get("lang") == "" {
		q.Set("lang", lang)
		u.RawQuery = q.Encode()
	}
	return u.String()
}

func (a *AuthService) presentQR(data qrLoginData, options LoginQROptions) error {
	if encoded := data.image(); encoded != "" {
		pngBytes, err := qr.DecodeDataURL(encoded)
		if err != nil {
			return fmt.Errorf("zalo: decode QR image: %w", err)
		}
		pngBytes, err = qr.NormalizePNG(pngBytes)
		if err != nil {
			return fmt.Errorf("zalo: normalize QR image: %w", err)
		}
		if options.SavePNGPath != "" {
			if err := qr.SavePNG(options.SavePNGPath, pngBytes); err != nil {
				return fmt.Errorf("zalo: save QR image: %w", err)
			}
		}
		if options.OnQRImage != nil {
			options.OnQRImage(pngBytes)
		}
		if options.PrintTerminal {
			return qr.RenderPNGTerminal(a.client.output, pngBytes)
		}
		return nil
	}
	qrText := data.qrText()
	if qrText == "" {
		return errors.New("zalo: QR response has neither QR image nor QR text")
	}
	if options.SavePNGPath != "" || options.OnQRImage != nil {
		pngBytes, err := qr.EncodeTextPNG(qrText, 512)
		if err != nil {
			return err
		}
		if options.SavePNGPath != "" {
			if err := qr.SavePNG(options.SavePNGPath, pngBytes); err != nil {
				return err
			}
		}
		if options.OnQRImage != nil {
			options.OnQRImage(pngBytes)
		}
	}
	if options.PrintTerminal {
		return qr.RenderTextTerminal(a.client.output, qrText)
	}
	return nil
}

func (a *AuthService) validatePollURL(raw string) error {
	pollURL, err := url.Parse(raw)
	if err != nil || pollURL.Host == "" || pollURL.User != nil || pollURL.Fragment != "" {
		return errors.New("zalo: server returned an invalid QR polling URL")
	}
	if pollURL.Scheme != "https" {
		return errors.New("zalo: QR polling URL must use HTTPS")
	}
	authURL, err := url.Parse(a.client.registry.Resolve(endpoints.DomainAuth))
	if err != nil {
		return err
	}
	if strings.EqualFold(pollURL.Host, authURL.Host) {
		return nil
	}
	if trustedZaloHost(authURL.Hostname()) && trustedZaloHost(pollURL.Hostname()) && (pollURL.Port() == "" || pollURL.Port() == "443") {
		return nil
	}
	return fmt.Errorf("zalo: untrusted QR polling host %q", pollURL.Hostname())
}

func trustedZaloHost(host string) bool {
	host = strings.ToLower(host)
	return host == "zalo.me" || strings.HasSuffix(host, ".zalo.me") || host == "zaloapp.com" || strings.HasSuffix(host, ".zaloapp.com")
}

func (a *AuthService) loadLoginInfo(ctx context.Context) error {
	_, err := a.getLoginInfo(ctx)
	return err
}

// RefreshSession refreshes the authenticated session from Zalo's server
// (updating server endpoints, session decrypt key zpw_enk, and synced cookies)
// and persists the refreshed snapshot to SessionFile.
func (a *AuthService) RefreshSession(ctx context.Context) error {
	if a == nil || a.client == nil {
		return errors.New("zalo: auth service is unavailable")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.refreshSessionLocked(ctx)
}

func (a *AuthService) refreshSessionLocked(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if a.client.jar.ZPWSek() == "" {
		a.invalidateSession()
		return ErrNotAuthenticated
	}
	if err := a.client.jar.SyncAppCookies(); err != nil {
		return err
	}
	if _, err := a.GetServerInfo(ctx); err != nil {
		return fmt.Errorf("zalo: refresh server info: %w", err)
	}
	if _, err := a.getLoginInfo(ctx); err != nil {
		return err
	}
	if err := a.client.jar.SyncAppCookies(); err != nil {
		return err
	}
	return a.client.persistSession()
}

func (a *AuthService) GetLoginInfo(ctx context.Context) (json.RawMessage, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.getLoginInfo(ctx)
}

func (a *AuthService) getLoginInfo(ctx context.Context) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	payload := map[string]any{
		"imei": imei, "computer_name": computerName, "language": language, "ts": time.Now().UnixMilli(), "info": `{"cpu":{},"memory":{}}`,
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/login/getLoginInfo", "getlogininfo", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11134); err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && !errors.Is(err, ErrRateLimited) {
			a.invalidateSession()
		}
		return nil, err
	}
	if a.client.jar.ZPWSek() == "" {
		a.invalidateSession()
		return nil, ErrNotAuthenticated
	}
	var info struct {
		UID        model.ID        `json:"uid"`
		UIN        model.ID        `json:"UIN"`
		DKey       model.ID        `json:"dkey"`
		Send2MeID  model.ID        `json:"send2me_id"`
		DecryptKey string          `json:"decryptKey"`
		ZPWEnk     string          `json:"zpw_enk"`
		Config     json.RawMessage `json:"config"`
	}
	if err := json.Unmarshal(env.Data, &info); err != nil {
		return nil, fmt.Errorf("zalo: decode login info: %w", err)
	}
	decryptKey := info.DecryptKey
	if decryptKey == "" {
		decryptKey = info.ZPWEnk
	}
	if decryptKey == "" {
		return nil, ErrMissingDecryptKey
	}
	selfID := info.UID
	if selfID.IsEmpty() {
		selfID = info.UIN
	}
	if selfID.IsEmpty() {
		selfID = info.DKey
	}
	rawUIN := info.DKey
	if rawUIN.IsEmpty() {
		rawUIN = info.UIN
	}
	if len(info.Config) > 0 && string(info.Config) != "null" {
		var config map[string]any
		if err := json.Unmarshal(info.Config, &config); err != nil {
			return nil, fmt.Errorf("zalo: decode login server config: %w", err)
		}
		a.client.registry.IngestServerConfig(config)
		a.client.ingestServerInfoConfig(config)
		if rawUIN.IsEmpty() {
			if v := strings.TrimSpace(fmt.Sprint(config["dkey"])); v != "" && v != "<nil>" {
				rawUIN = model.ID(v)
			} else if v := strings.TrimSpace(fmt.Sprint(config["UIN"])); v != "" && v != "<nil>" {
				rawUIN = model.ID(v)
			}
		}
	}
	var topConfig map[string]any
	if json.Unmarshal(env.Data, &topConfig) == nil {
		a.client.ingestServerInfoConfig(topConfig)
	}
	if err := a.client.http.SetDecryptKey(decryptKey); err != nil {
		return nil, err
	}
	version, zpwType, loginType := a.client.registry.Versions()
	wsEndpoints, serviceDomains := a.client.registry.SnapshotServiceMap()
	a.client.mu.Lock()
	if !selfID.IsEmpty() {
		a.client.session.SelfID = selfID
	}
	if !rawUIN.IsEmpty() {
		a.client.session.RawUIN = rawUIN
	}
	if !info.Send2MeID.IsEmpty() {
		a.client.session.Send2MeID = info.Send2MeID
	}
	a.client.session.DecryptKey = decryptKey
	a.client.session.Cookies = a.client.jar.Export()
	a.client.session.WSEndpoints = wsEndpoints
	a.client.session.ServiceDomains = serviceDomains
	a.client.session.ZPWVersion = version
	a.client.session.ZPWType = zpwType
	a.client.session.LoginType = loginType
	a.client.authenticated = true
	a.client.mu.Unlock()
	return append(json.RawMessage(nil), env.Data...), nil
}

type LoginPasswordReq struct {
	PhoneNumber    string
	ISOCountryCode string
	Password       string
	CaptchaToken   string
	CaptchaAnswer  string
	CaptchaCert    string
	QuestionCert   string
	MakeAnswer     bool
	QuestionType   int
	AnswerType     int
	Answers        any
	LoggedUIDs     string
	LastUID        string
	ViewerKey      string
}

type LoginEnterpriseReq struct {
	Email         string
	Password      string
	CaptchaToken  string
	CaptchaAnswer string
	LoggedUIDs    string
	LastUID       string
	ViewerKey     string
}

type VerifyPhoneReq struct {
	PhoneNumber   string
	ISOCode       string
	ActiveType    int
	Context       int
	CaptchaToken  string
	CaptchaAnswer string
}

type ActiveCodeReq struct {
	PhoneNumber   string
	ISOCode       string
	ActiveType    int
	Context       int
	CaptchaToken  string
	CaptchaAnswer string
	CaptchaCert   string
}

type ValidateActiveCodeReq struct {
	PhoneNumber   string
	ISOCode       string
	OTPCode       string
	TimeZone      string
	ResetPassword bool
	ActiveType    int
}

type SignUpPasswordReq struct {
	PhoneNumber string
	ISOCode     string
	Password    string
	RePassword  string
	SignUpToken string
	TimeZone    string
}

func (a *AuthService) GetCaptcha(ctx context.Context) (json.RawMessage, error) {
	imei, computerName, _, _ := a.client.http.Identity()
	payload := map[string]any{
		"client_time":   time.Now().Unix(),
		"imei":          imei,
		"computer_name": computerName,
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/login/getCaptcha", "getcaptcha", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11325); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) LoginPassword(ctx context.Context, req LoginPasswordReq) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	iso := req.ISOCountryCode
	if iso == "" {
		iso = "VN"
	}
	encPass, salt, err := crypto.EncryptPassword(req.PhoneNumber, imei, req.Password, "")
	if err != nil {
		return nil, err
	}
	payload := map[string]any{
		"phone_num":        req.PhoneNumber,
		"iso_country_code": iso,
		"password":         encPass,
		"salt":             salt,
		"cptch_token":      req.CaptchaToken,
		"cptch_answer":     req.CaptchaAnswer,
		"make_answer":      req.MakeAnswer,
		"language":         language,
		"logged_uids":      req.LoggedUIDs,
		"computer_name":    computerName,
		"imei":             imei,
	}
	if req.QuestionCert != "" {
		payload["quest_cert"] = req.QuestionCert
	}
	if req.CaptchaCert != "" {
		payload["cptch_cert"] = req.CaptchaCert
	}
	if req.LastUID != "" {
		payload["last_uid"] = req.LastUID
	}
	if req.ViewerKey != "" {
		payload["viewerkey"] = req.ViewerKey
	}
	if req.MakeAnswer {
		payload["question_type"] = req.QuestionType
		payload["answer_type"] = req.AnswerType
		payload["answers"] = req.Answers
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodPost, "/api/login/loginByPasswv2", "loginbypasswv2", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11176); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) LoginEnterprise(ctx context.Context, req LoginEnterpriseReq) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	payload := map[string]any{
		"email":         req.Email,
		"password":      req.Password,
		"cptch_token":   req.CaptchaToken,
		"cptch_answer":  req.CaptchaAnswer,
		"language":      language,
		"logged_uids":   req.LoggedUIDs,
		"computer_name": computerName,
		"imei":          imei,
	}
	if req.LastUID != "" {
		payload["last_uid"] = req.LastUID
	}
	if req.ViewerKey != "" {
		payload["viewerkey"] = req.ViewerKey
	}
	// Use the URL at the PC call site. The static command table lists a different spelling.
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodPost, "/api/enterprise/loginEmailPassword", "loginemailpassword", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11177); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) invalidateSession() {
	c := a.client
	c.mu.Lock()
	cancel := c.socketCancel
	c.authenticated = false
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *AuthService) resetSession() {
	a.invalidateSession()
	c := a.client
	c.mu.Lock()
	c.session.SelfID = ""
	c.session.RawUIN = ""
	c.session.Send2MeID = ""
	c.session.MyDocumentNewIcon, c.session.MyDocumentNewIconSet = false, false
	c.session.Send2MeName, c.session.Send2MeLegacyName = nil, nil
	c.session.PhoneSync = nil
	c.session.Forward = ForwardConfig{}
	// Login responses can be partial. Clear all account controls here so
	// defaults or a new account's flags win even if a field is omitted.
	c.session.ChatDisplay = ChatDisplayConfig{}
	c.session.MediaStore = MediaStoreConfig{}
	c.session.ImageLoad = ImageLoadConfig{}
	c.session.Receipts = ReceiptConfig{}
	c.broadcast = broadcastSettings{}
	c.session.DecryptKey = ""
	c.session.Cookies = nil
	c.mu.Unlock()
	c.jar.Clear()
	c.http.ClearDecryptKey()
	c.uploads.reset()
	c.queueCursors.resetInMemory()
}

func (a *AuthService) Logout(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	imei, computerName, language, _ := a.client.http.Identity()
	payload := map[string]any{
		"time":          time.Now().Unix(),
		"imei":          imei,
		"computer_name": computerName,
		"language":      language,
	}
	env, err := a.client.http.SessionPostCommand(ctx, endpoints.DomainAuth, "/api/v2/login/logOut", 12743, payload, nil)
	if err != nil {
		return err
	}
	if err := checkEnvelope(env, 12743); err != nil {
		return err
	}
	a.resetSession()
	return a.client.persistSession()
}

func (a *AuthService) LogoutV1(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	imei, computerName, _, _ := a.client.http.Identity()
	zpwVer, zpwType, loginType := a.client.registry.Versions()
	params := map[string]string{
		"zpw_ver":        fmt.Sprint(zpwVer),
		"zpw_type":       fmt.Sprint(zpwType),
		"time":           fmt.Sprint(time.Now().Unix()),
		"client_version": fmt.Sprint(zpwVer),
		"type":           fmt.Sprint(loginType),
		"imei":           imei,
		"computer_name":  computerName,
	}
	env, err := a.client.http.GetPlainSigned(ctx, endpoints.DomainAuth, "/api/login/logOut", "", params)
	if err != nil {
		return err
	}
	if err := checkEnvelope(env, 11135); err != nil {
		return err
	}
	a.resetSession()
	return a.client.persistSession()
}

func (a *AuthService) ListActiveDevices(ctx context.Context) ([]model.ActiveDevice, error) {
	imei, _, _, _ := a.client.http.Identity()
	env, err := a.client.http.SessionGetCommand(ctx, endpoints.DomainAuthExtra, "/api/devices/linked", 15302, map[string]any{"imei": imei}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 15302); err != nil {
		return nil, err
	}
	return decodeActiveDevices(env.Data)
}

func decodeActiveDevices(raw json.RawMessage) ([]model.ActiveDevice, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	if trimmed[0] == '[' {
		var list []model.ActiveDevice
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, err
		}
		return list, nil
	}
	var wrapper struct {
		Devices json.RawMessage `json:"devices"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(trimmed, &wrapper); err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(wrapper.Devices)) > 0 {
		return decodeActiveDevicesPayload(wrapper.Devices)
	}
	if len(bytes.TrimSpace(wrapper.Data)) > 0 {
		return decodeActiveDevicesPayload(wrapper.Data)
	}
	return nil, nil
}

func decodeActiveDevicesPayload(raw json.RawMessage) ([]model.ActiveDevice, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	if trimmed[0] == '[' {
		var list []model.ActiveDevice
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, err
		}
		return list, nil
	}
	var linked struct {
		MasterID     json.RawMessage   `json:"masterId"`
		LastUpdateTs int64             `json:"lastUpdateTs"`
		Companions   []json.RawMessage `json:"companions"`
	}
	if err := json.Unmarshal(trimmed, &linked); err != nil {
		return nil, err
	}
	out := make([]model.ActiveDevice, 0, len(linked.Companions))
	for _, entry := range linked.Companions {
		out = append(out, decodeCompanionDevice(entry, linked.LastUpdateTs))
	}
	return out, nil
}

func decodeCompanionDevice(raw json.RawMessage, fallbackTS int64) model.ActiveDevice {
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(raw, &fields)
	strField := func(keys ...string) string {
		for _, k := range keys {
			v := bytes.TrimSpace(fields[k])
			if len(v) == 0 || bytes.Equal(v, []byte("null")) {
				continue
			}
			var s string
			if json.Unmarshal(v, &s) == nil {
				if s != "" {
					return s
				}
				continue
			}
			return string(v)
		}
		return ""
	}
	intField := func(keys ...string) int64 {
		for _, k := range keys {
			v := bytes.TrimSpace(fields[k])
			if len(v) == 0 || bytes.Equal(v, []byte("null")) {
				continue
			}
			var n int64
			if json.Unmarshal(v, &n) == nil && n != 0 {
				return n
			}
			var s string
			if json.Unmarshal(v, &s) == nil && s != "" {
				var parsed int64
				if _, err := fmt.Sscan(s, &parsed); err == nil && parsed != 0 {
					return parsed
				}
			}
		}
		return 0
	}
	dev := model.ActiveDevice{
		DeviceName:  strField("deviceName", "name", "id"),
		Platform:    strField("platform"),
		LoginTime:   intField("loginTime", "lastUpdateTs", "expireTs"),
		SessionInfo: strField("sessionInfo", "linkId"),
		Raw:         append(json.RawMessage(nil), raw...),
	}
	if dev.LoginTime == 0 {
		dev.LoginTime = fallbackTS
	}
	return dev
}

func (a *AuthService) RequestLoginPopupV2(ctx context.Context, phoneNumber, isoCountryCode string) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	if isoCountryCode == "" {
		isoCountryCode = "VN"
	}
	payload := map[string]any{
		"imei":             imei,
		"phone_num":        phoneNumber,
		"iso_country_code": isoCountryCode,
		"language":         language,
		"logged_uids":      "",
		"computer_name":    computerName,
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/login/actlistv2", "actlistv2", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11346); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) HasNewMsg(ctx context.Context, viewerKey string) (json.RawMessage, error) {
	env, err := a.client.http.SessionGet(ctx, endpoints.DomainAuth, "/api/login/hasNewMsg", nil, map[string]string{"viewerkey": viewerKey})
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12382); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) ConfirmSyncMsg(ctx context.Context, payload any) error {
	if payload == nil {
		payload = map[string]any{"imei": identityIMEI(a.client)}
	}
	env, err := a.client.http.SessionPostCommand(ctx, endpoints.DomainAuth, "/api/syncmsg/confirm", 12111, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12111)
}

func (a *AuthService) CheckHasPassword(ctx context.Context) (bool, error) {
	zpwVer, _, loginType := a.client.registry.Versions()
	params := map[string]string{
		"type":           fmt.Sprint(loginType),
		"client_version": fmt.Sprint(zpwVer),
	}
	env, err := a.client.http.GetPlainSigned(ctx, endpoints.DomainAuth, "/api/update/checkHasPassword", "checkhaspassword", params)
	if err != nil {
		return false, err
	}
	if err := checkEnvelope(env, 12019); err != nil {
		return false, err
	}
	decoded, err := a.client.http.DecodeSessionData(env.Data)
	if err != nil {
		return false, err
	}
	var resp struct {
		HasPassword int `json:"has_password"`
	}
	if err := json.Unmarshal(decoded, &resp); err != nil {
		return false, err
	}
	return resp.HasPassword == 1, nil
}

func (a *AuthService) UpdatePassword(ctx context.Context, currentPwd, newPwd string) error {
	imei, computerName, language, _ := a.client.http.Identity()
	zpwVer, _, loginType := a.client.registry.Versions()
	params := map[string]string{
		"type":           fmt.Sprint(loginType),
		"client_version": fmt.Sprint(zpwVer),
		"imei":           imei,
		"computer_name":  computerName,
		"curpassw":       currentPwd,
		"newpassw":       newPwd,
		"re_newpassw":    newPwd,
		"language":       language,
	}
	env, err := a.client.http.GetPlainSigned(ctx, endpoints.DomainAuth, "/api/update/password", "password", params)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 11335)
}

func (a *AuthService) Update2FA(ctx context.Context, settings map[string]any) (json.RawMessage, error) {
	payload := make(map[string]any, len(settings)+1)
	for k, v := range settings {
		payload[k] = v
	}
	if payload["imei"] == nil {
		payload["imei"] = identityIMEI(a.client)
	}
	env, err := a.client.http.SessionGetCommand(ctx, endpoints.DomainAuth, "/api/update/setting/2FA", 12066, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12066); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) CompleteRemoveData(ctx context.Context, sk string) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	payload := map[string]any{
		"imei":          imei,
		"language":      language,
		"computer_name": computerName,
		"sk":            sk,
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/login/completeRemoveData", "completeremovedata", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11179); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) VerifyPhone(ctx context.Context, req VerifyPhoneReq) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	ctxVal := req.Context
	if ctxVal == 0 {
		ctxVal = 2
	}
	payload := map[string]any{
		"imei":          imei,
		"phone_num":     req.PhoneNumber,
		"iso_code":      req.ISOCode,
		"active_type":   req.ActiveType,
		"computer_name": computerName,
		"language":      language,
		"context":       ctxVal,
		"cptch_token":   nil,
		"cptch_answer":  nil,
	}
	if req.CaptchaToken != "" {
		payload["cptch_token"] = req.CaptchaToken
	}
	if req.CaptchaAnswer != "" {
		payload["cptch_answer"] = req.CaptchaAnswer
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/register/verifyPhone", "verifyphone", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11330); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) GetActiveCodeSMS(ctx context.Context, req ActiveCodeReq) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	ctxVal := req.Context
	if ctxVal == 0 {
		ctxVal = 2
	}
	payload := map[string]any{
		"imei":          imei,
		"phone_num":     req.PhoneNumber,
		"iso_code":      req.ISOCode,
		"active_type":   req.ActiveType,
		"cptch_cert":    req.CaptchaCert,
		"computer_name": computerName,
		"language":      language,
		"context":       ctxVal,
	}
	if req.CaptchaToken != "" && req.CaptchaAnswer != "" {
		payload["cptch_token"] = req.CaptchaToken
		payload["cptch_answer"] = req.CaptchaAnswer
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/register/getActiveCodeBySms", "getactivecodebysms", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11331); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) GetActiveCodeVoice(ctx context.Context, req ActiveCodeReq) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	ctxVal := req.Context
	if ctxVal == 0 {
		ctxVal = 2
	}
	payload := map[string]any{
		"imei":          imei,
		"phone_num":     req.PhoneNumber,
		"iso_code":      req.ISOCode,
		"active_type":   req.ActiveType,
		"computer_name": computerName,
		"language":      language,
		"context":       ctxVal,
	}
	if req.CaptchaToken != "" && req.CaptchaAnswer != "" {
		payload["cptch_token"] = req.CaptchaToken
		payload["cptch_answer"] = req.CaptchaAnswer
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/register/getActiveCodeByVoice", "getactivecodebyvoice", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11332); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) GetActiveCodeZalo(ctx context.Context, req ActiveCodeReq) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	payload := map[string]any{
		"imei":          imei,
		"phone_num":     req.PhoneNumber,
		"iso_code":      req.ISOCode,
		"active_type":   req.ActiveType,
		"cptch_cert":    req.CaptchaCert,
		"computer_name": computerName,
		"language":      language,
	}
	if req.CaptchaToken != "" && req.CaptchaAnswer != "" {
		payload["cptch_token"] = req.CaptchaToken
		payload["cptch_answer"] = req.CaptchaAnswer
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/login/getActiveCodeByZalo", "getactivecodebyzalo", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11337); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) ValidateActiveCode(ctx context.Context, req ValidateActiveCodeReq) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	resetPwd := 0
	if req.ResetPassword {
		resetPwd = 1
	}
	tz := req.TimeZone
	if tz == "" {
		tz = "+07:00"
	}
	payload := map[string]any{
		"imei":          imei,
		"computer_name": computerName,
		"phone_num":     req.PhoneNumber,
		"iso_code":      req.ISOCode,
		"otp_code":      req.OTPCode,
		"time_zone":     tz,
		"reset_passw":   resetPwd,
		"active_type":   req.ActiveType,
		"language":      language,
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/register/validateActiveCode", "validateactivecode", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11333); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) SignUpWithPassword(ctx context.Context, req SignUpPasswordReq) (json.RawMessage, error) {
	imei, computerName, language, _ := a.client.http.Identity()
	rePass := req.RePassword
	if rePass == "" {
		rePass = req.Password
	}
	tz := req.TimeZone
	if tz == "" {
		tz = "+07:00"
	}
	payload := map[string]any{
		"phone_num":     req.PhoneNumber,
		"iso_code":      req.ISOCode,
		"passwd":        req.Password,
		"re_passwd":     rePass,
		"imei":          imei,
		"signup_token":  req.SignUpToken,
		"time_zone":     tz,
		"language":      language,
		"computer_name": computerName,
	}
	env, err := a.client.http.PreAuthRequest(ctx, http.MethodGet, "/api/register/signUpWithPwd", "signupwithpwd", payload, false)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12018); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), env.Data...), nil
}

func (a *AuthService) notifyState(options LoginQROptions, state QRState) {
	if options.OnState != nil {
		options.OnState(state)
	}
}

func decodeQRLoginData(raw json.RawMessage) (qrLoginData, error) {
	var data qrLoginData
	if err := json.Unmarshal(raw, &data); err != nil {
		return data, err
	}
	if data.image() == "" && data.qrText() == "" {
		return data, errors.New("QR data is empty")
	}
	return data, nil
}

func checkEnvelope(env *httpclient.Envelope, serviceCode int) error {
	if env == nil {
		return errors.New("zalo: empty API response")
	}
	if env.ErrorCode == 0 {
		return nil
	}
	return &APIError{ServiceCode: serviceCode, ErrorCode: env.ErrorCode, Message: env.ErrorMessage, Data: append(json.RawMessage(nil), env.Data...)}
}

func fieldString(raw json.RawMessage, keys ...string) string {
	var values map[string]json.RawMessage
	if json.Unmarshal(raw, &values) != nil {
		return ""
	}
	for _, key := range keys {
		var value string
		if json.Unmarshal(values[key], &value) == nil && value != "" {
			return value
		}
	}
	return ""
}

func mergeQRLoginData(current *qrLoginData, next qrLoginData) {
	if next.image() != "" {
		current.Base64QR = next.image()
		current.Base64QRAlt = ""
		current.NTK = ""
		current.QRCount = ""
		current.QRCountAlt = ""
		current.TokenID = ""
		current.TokenIDAlt = ""
	} else if next.qrText() != "" {
		current.Base64QR = ""
		current.Base64QRAlt = ""
		current.NTK = next.NTK
		current.QRCount = next.QRCount
		current.QRCountAlt = next.QRCountAlt
		current.TokenID = next.TokenID
		current.TokenIDAlt = next.TokenIDAlt
	}
	if next.waitScan() != "" {
		current.WaitScan = next.waitScan()
		current.WaitScanAlt = ""
	}
	if next.waitConfirm() != "" {
		current.WaitConfirm = next.waitConfirm()
		current.WaitConfirmAlt = ""
	}
	if next.Retry > 0 {
		current.Retry = next.Retry
	}
	if next.Timeout > 0 {
		current.Timeout = next.Timeout
	}
}
