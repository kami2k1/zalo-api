package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	fhttp "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
	"github.com/kami2k1/zalo-api/internal/crypto"
	"github.com/kami2k1/zalo-api/internal/endpoints"
	"golang.org/x/net/proxy"
)

const (
	CodeInvalidEncryptionProtocol = 19000
	CodeDecryptFailure            = 18060
)

type Envelope struct {
	ErrorCode    int             `json:"error_code"`
	ErrorMessage string          `json:"error_message"`
	Data         json.RawMessage `json:"data"`
}

type HTTPError struct {
	StatusCode int
	Path       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("http %d from %s", e.StatusCode, e.Path)
}

func (e *HTTPError) HTTPStatus() int {
	return e.StatusCode
}

type requestOptions struct {
	commandID int
	timeout   time.Duration
	headers   map[string]string
}

type MultipartFile struct {
	// AcceptChunkAck is specific to the PC media upload protocol, not backups.
	AcceptChunkAck bool
	FieldName      string
	FileName       string
	Content        []byte
}

type Client struct {
	mu              sync.RWMutex
	hc              *http.Client
	tlsHC           tls_client.HttpClient
	defaultTimeout  time.Duration
	jar             *SessionJar
	registry        *endpoints.Registry
	userAgent       string
	imei            string
	computerName    string
	language        string
	firstLaunchTime int64
	zpwEnk          string
	maxRetries      int
	disableRetries  bool
}

type Options struct {
	HTTPClient      *http.Client
	ProxyURL        string
	Jar             *SessionJar
	Registry        *endpoints.Registry
	UserAgent       string
	IMEI            string
	ComputerName    string
	Language        string
	FirstLaunchTime int64
	Timeout         time.Duration
	MaxRetries      int
	DisableRetries  bool
}

func DefaultPlatformName() string {
	switch runtime.GOOS {
	case "windows":
		return "win32"
	case "darwin":
		return "darwin"
	default:
		return "linux"
	}
}

func BuildUserAgent(clientType, zpwVer int) string {
	return fmt.Sprintf("ZaloPC-%s-%dv%d", DefaultPlatformName(), clientType, zpwVer)
}

func BuildTransport(proxyURL string) (*http.Transport, error) {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if proxyURL == "" {
		return tr, nil
	}
	u, err := url.Parse(proxyURL)
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(u.Scheme) {
	case "socks5", "socks5h":
		var auth *proxy.Auth
		if u.User != nil {
			pwd, _ := u.User.Password()
			auth = &proxy.Auth{User: u.User.Username(), Password: pwd}
		}
		dialer, err := proxy.SOCKS5("tcp", u.Host, auth, proxy.Direct)
		if err != nil {
			return nil, err
		}
		tr.Proxy = nil
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			if cd, ok := dialer.(proxy.ContextDialer); ok {
				return cd.DialContext(ctx, network, addr)
			}
			return dialer.Dial(network, addr)
		}
	default:
		tr.Proxy = http.ProxyURL(u)
	}
	return tr, nil
}

func New(opts Options) (*Client, error) {
	jar := opts.Jar
	if jar == nil {
		var err error
		jar, err = NewSessionJar()
		if err != nil {
			return nil, err
		}
	}
	reg := opts.Registry
	if reg == nil {
		reg = endpoints.NewRegistry()
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	hc := opts.HTTPClient
	var tlsHC tls_client.HttpClient
	if hc == nil {
		tlsOpts := []tls_client.HttpClientOption{
			tls_client.WithClientProfile(profiles.Chrome_108),
			tls_client.WithCookieJar(jar.AsFHTTP()),
			tls_client.WithTimeoutMilliseconds(0),
		}
		if opts.ProxyURL != "" {
			tlsOpts = append(tlsOpts, tls_client.WithProxyUrl(opts.ProxyURL))
		}
		var err error
		tlsHC, err = tls_client.NewHttpClient(tls_client.NewNoopLogger(), tlsOpts...)
		if err != nil {
			return nil, fmt.Errorf("httpclient: init tls-client: %w", err)
		}
		wsTr := http.DefaultTransport.(*http.Transport).Clone()
		wsTr.Proxy = nil
		wsTr.DialContext = tlsHC.GetDialer().DialContext
		wsTr.DialTLSContext = tlsHC.GetTLSDialer()
		hc = &http.Client{
			Transport: wsTr,
			Jar:       jar,
			Timeout:   timeout,
		}
	} else {
		clone := *hc
		clone.Jar = jar
		if clone.Timeout < 0 {
			return nil, errors.New("httpclient: negative HTTP timeout is invalid")
		}
		hc = &clone
	}
	zpwVer, _, loginType := reg.Versions()
	ua := opts.UserAgent
	if ua == "" {
		ua = BuildUserAgent(loginType, zpwVer)
	}
	lang := opts.Language
	if lang == "" {
		lang = "vi"
	}
	retries := opts.MaxRetries
	if retries <= 0 {
		retries = 2
	}
	flt := opts.FirstLaunchTime
	if flt <= 0 {
		flt = time.Now().UnixMilli()
	}
	return &Client{
		hc:              hc,
		tlsHC:           tlsHC,
		defaultTimeout:  timeout,
		jar:             jar,
		registry:        reg,
		userAgent:       ua,
		imei:            opts.IMEI,
		computerName:    opts.ComputerName,
		language:        lang,
		firstLaunchTime: flt,
		maxRetries:      retries,
		disableRetries:  opts.DisableRetries,
	}, nil
}

func (c *Client) Jar() *SessionJar              { return c.jar }
func (c *Client) Registry() *endpoints.Registry { return c.registry }
func (c *Client) HTTPClient() *http.Client      { return c.hc }
func (c *Client) UserAgent() string             { return c.userAgent }

func (c *Client) Close() {
	if c.tlsHC != nil {
		c.tlsHC.Close()
	}
	if c.hc != nil {
		c.hc.CloseIdleConnections()
	}
}

func (c *Client) Identity() (imei string, computerName string, language string, firstLaunch int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.imei, c.computerName, c.language, c.firstLaunchTime
}

func (c *Client) SetIdentity(imei string, computerName string, firstLaunch int64) {
	c.mu.Lock()
	if imei != "" {
		c.imei = imei
	}
	if computerName != "" {
		c.computerName = computerName
	}
	if firstLaunch > 0 {
		c.firstLaunchTime = firstLaunch
	}
	c.mu.Unlock()
}

func (c *Client) SetLanguage(lang string) {
	c.mu.Lock()
	c.language = lang
	c.mu.Unlock()
}

func (c *Client) SetDecryptKey(zpwEnk string) error {
	if err := crypto.ValidateSessionKey(zpwEnk); err != nil {
		return err
	}
	c.mu.Lock()
	c.zpwEnk = zpwEnk
	c.mu.Unlock()
	return nil
}

func (c *Client) ClearDecryptKey() {
	c.mu.Lock()
	c.zpwEnk = ""
	c.mu.Unlock()
}

func (c *Client) DecryptKey() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.zpwEnk
}

func EncodeFormQuery(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+crypto.EncodeURIComponent(params[k]))
	}
	return strings.Join(parts, "&")
}

func (c *Client) PreAuthRequest(ctx context.Context, method string, path string, action string, payload map[string]any, plain bool) (*Envelope, error) {
	baseURL := c.registry.Resolve(endpoints.DomainAuth)
	zpwVer, _, loginType := c.registry.Versions()
	imei, _, _, flt := c.Identity()

	queryObj := make(map[string]string)
	var enk string
	if plain {
		for k, v := range payload {
			queryObj[k] = fmt.Sprint(v)
		}
	} else {
		pc, err := crypto.NewParamCipher(loginType, imei, flt, "")
		if err != nil {
			return nil, err
		}
		encoded, err := pc.EncodePayload(payload)
		if err != nil {
			return nil, err
		}
		for k, v := range pc.Params() {
			queryObj[k] = v
		}
		queryObj["params"] = encoded
		enk = pc.EncryptKey
	}
	queryObj["type"] = strconv.Itoa(loginType)
	queryObj["client_version"] = strconv.Itoa(zpwVer)
	if action != "" {
		queryObj["signkey"] = crypto.ComputeSignKey(action, queryObj)
	}

	encodedQuery := EncodeFormQuery(queryObj)
	reqURL := baseURL + path
	var bodyReader io.Reader
	if method == http.MethodGet {
		reqURL += "?" + encodedQuery
	} else {
		bodyReader = strings.NewReader(encodedQuery)
	}

	env, err := c.doJSON(ctx, method, reqURL, "application/x-www-form-urlencoded", bodyReader, requestOptions{})
	if err != nil {
		return nil, err
	}
	if !plain && env.ErrorCode == CodeInvalidEncryptionProtocol {
		return c.PreAuthRequest(ctx, method, path, action, payload, true)
	}
	if enk != "" && env.ErrorCode == 0 && len(env.Data) > 0 {
		var cipherStr string
		if err := json.Unmarshal(env.Data, &cipherStr); err == nil && cipherStr != "" {
			decrypted, decErr := crypto.DecodeParamResponse(enk, cipherStr)
			if decErr != nil {
				return &Envelope{
					ErrorCode:    CodeDecryptFailure,
					ErrorMessage: "INVALID_ENCRYPTION_PROTOCOL",
				}, nil
			}
			env.Data = json.RawMessage(decrypted)
			var inner Envelope
			if err := json.Unmarshal(decrypted, &inner); err == nil && (len(inner.Data) > 0 || inner.ErrorCode != 0) {
				env.ErrorCode = inner.ErrorCode
				env.ErrorMessage = inner.ErrorMessage
				if len(inner.Data) > 0 {
					env.Data = append(json.RawMessage(nil), inner.Data...)
				}
			}
		}
	}
	return env, nil
}

func (c *Client) GetPlainSigned(ctx context.Context, domainType string, path string, signAction string, params map[string]string) (*Envelope, error) {
	baseURL := c.registry.Resolve(domainType)
	cloned := make(map[string]string, len(params)+1)
	for k, v := range params {
		cloned[k] = v
	}
	if signAction != "" {
		cloned["signkey"] = crypto.ComputeSignKey(signAction, cloned)
	}
	fullURL := baseURL + path + "?" + EncodeFormQuery(cloned)
	return c.doJSON(ctx, http.MethodGet, fullURL, "", nil, requestOptions{})
}

func (c *Client) GetRawURL(ctx context.Context, rawURL string, timeout time.Duration) (*Envelope, error) {
	return c.doJSON(ctx, http.MethodGet, rawURL, "", nil, requestOptions{timeout: timeout})
}

// DownloadRaw performs an authenticated GET request using the client's session
// cookie jar and headers, reading at most maxBytes bytes (default 256 MiB when
// maxBytes <= 0). Non-2xx responses return *HTTPError.
func (c *Client) DownloadRaw(ctx context.Context, rawURL string, maxBytes int64, timeout time.Duration) ([]byte, error) {
	return c.DownloadRawProgress(ctx, rawURL, maxBytes, timeout, nil)
}

// DownloadRawProgress counts decoded bytes as they arrive. A compressed
// response's Content-Length describes the wire representation, so the caller
// must treat its decoded length as unknown.
func (c *Client) DownloadRawProgress(ctx context.Context, rawURL string, maxBytes int64, timeout time.Duration, progress func(int64, int64)) ([]byte, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return nil, fmt.Errorf("httpclient: invalid download URL %q", rawURL)
	}
	if maxBytes <= 0 {
		maxBytes = 256 << 20
	}
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	if c.tlsHC != nil {
		return c.downloadRawTLS(ctx, parsed.String(), maxBytes, timeout, progress)
	}
	return c.downloadRawStd(ctx, parsed.String(), maxBytes, timeout, progress)
}

type downloadProgressReader struct {
	io.Reader
	read, total int64
	progress    func(int64, int64)
}

func (r *downloadProgressReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if n > 0 {
		r.read += int64(n)
		r.progress(r.read, r.total)
	}
	return n, err
}

func readDownload(body io.Reader, path string, limit, length int64, encoding string, progress func(int64, int64)) ([]byte, error) {
	if length <= 0 || (encoding != "" && !strings.EqualFold(encoding, "identity")) {
		length = 0
	}
	tooLarge := func() error {
		return fmt.Errorf("httpclient: download from %s exceeded max size %d bytes", path, limit)
	}
	if length > limit {
		return nil, tooLarge()
	}
	if progress != nil {
		body = &downloadProgressReader{Reader: body, total: length, progress: progress}
	}
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, tooLarge()
	}
	return data, nil
}

func (c *Client) downloadRawTLS(ctx context.Context, rawURL string, maxBytes int64, timeout time.Duration, progress func(int64, int64)) ([]byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := fhttp.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header[fhttp.HeaderOrderKey] = []string{
		"accept",
		"user-agent",
		"accept-encoding",
		"cookie",
	}
	resp, err := c.tlsHC.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{StatusCode: resp.StatusCode, Path: req.URL.Path}
	}
	length, encoding := resp.ContentLength, resp.Header.Get("Content-Encoding")
	bodyReader := fhttp.DecompressBody(resp)
	if bodyReader != resp.Body {
		defer bodyReader.Close()
	}
	return readDownload(bodyReader, req.URL.Path, maxBytes, length, encoding, progress)
}

func (c *Client) downloadRawStd(ctx context.Context, rawURL string, maxBytes int64, timeout time.Duration, progress func(int64, int64)) ([]byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	httpClient := cloneHTTPClient(c.hc, timeout)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "*/*")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{StatusCode: resp.StatusCode, Path: req.URL.Path}
	}
	return readDownload(resp.Body, req.URL.Path, maxBytes, resp.ContentLength, resp.Header.Get("Content-Encoding"), progress)
}

func (c *Client) SessionGet(ctx context.Context, domainType string, path string, payload any, extraQuery map[string]string) (*Envelope, error) {
	return c.sessionGet(ctx, domainType, path, payload, extraQuery, requestOptions{})
}

// SessionGetNoParams sends a command with just the common query and per-request headers.
func (c *Client) SessionGetNoParams(ctx context.Context, domainType, path string, commandID int, headers map[string]string) (*Envelope, error) {
	return c.sessionGet(ctx, domainType, path, nil, nil, requestOptions{commandID: commandID, headers: headers})
}

func (c *Client) SessionGetCommandHeaders(ctx context.Context, domainType, path string, commandID int, payload any, headers map[string]string) (*Envelope, error) {
	return c.sessionGet(ctx, domainType, path, payload, nil, requestOptions{commandID: commandID, headers: headers})
}

// PostPlainForm is for endpoints that expect all fields in the form body.
func (c *Client) PostPlainForm(ctx context.Context, domainType, path string, commandID int, fields map[string]string) (*Envelope, error) {
	return c.executeWithRetryCommand(ctx, domainType, http.MethodPost, c.registry.Resolve(domainType)+path,
		"application/x-www-form-urlencoded", []byte(EncodeFormQuery(fields)), requestOptions{commandID: commandID})
}

func (c *Client) sessionGet(ctx context.Context, domainType, path string, payload any, extraQuery map[string]string, opts requestOptions) (*Envelope, error) {
	baseURL := c.registry.Resolve(domainType)
	zpwVer, zpwType, _ := c.registry.Versions()
	common := endpoints.CommonQuery(zpwVer, zpwType)

	var fullURL string
	if payload == nil {
		fullURL = baseURL + path + "?" + common
	} else {
		enc, err := c.encryptPayload(payload)
		if err != nil {
			return nil, err
		}
		fullURL = baseURL + path + "?" + common + "&params=" + crypto.EncodeURIComponent(enc)
	}
	if len(extraQuery) > 0 {
		fullURL += "&" + EncodeFormQuery(extraQuery)
	}
	env, err := c.executeWithRetryCommand(ctx, domainType, http.MethodGet, fullURL, "", nil, opts)
	if err != nil {
		return nil, err
	}
	return c.decodeSessionEnvelope(env)
}

func (c *Client) SessionPost(ctx context.Context, domainType string, path string, payload any, extraQuery map[string]string) (*Envelope, error) {
	baseURL := c.registry.Resolve(domainType)
	zpwVer, zpwType, _ := c.registry.Versions()
	fullURL := baseURL + path + "?" + endpoints.CommonQuery(zpwVer, zpwType)
	if len(extraQuery) > 0 {
		fullURL += "&" + EncodeFormQuery(extraQuery)
	}
	var bodyBytes []byte
	if payload != nil {
		enc, err := c.encryptPayload(payload)
		if err != nil {
			return nil, err
		}
		bodyBytes = []byte("params=" + crypto.EncodeURIComponent(enc))
	}
	env, err := c.executeWithRetry(ctx, domainType, http.MethodPost, fullURL, "application/x-www-form-urlencoded", bodyBytes)
	if err != nil {
		return nil, err
	}
	return c.decodeSessionEnvelope(env)
}

func (c *Client) SessionGetCommand(ctx context.Context, domainType string, path string, commandID int, payload any, extraQuery map[string]string) (*Envelope, error) {
	baseURL := c.registry.Resolve(domainType)
	zpwVer, zpwType, _ := c.registry.Versions()
	encoded, err := c.encryptPayload(payload)
	if err != nil {
		return nil, err
	}
	query := endpoints.CommonQuery(zpwVer, zpwType) + "&params=" + crypto.EncodeURIComponent(encoded)
	if len(extraQuery) > 0 {
		query += "&" + EncodeFormQuery(extraQuery)
	}
	fullURL := baseURL + path + "?" + query
	env, err := c.executeWithRetryCommand(ctx, domainType, http.MethodGet, fullURL, "", nil, requestOptions{commandID: commandID})
	if err != nil {
		return nil, err
	}
	return c.decodeCommandSessionEnvelope(env, commandID)
}

func (c *Client) SessionPostCommand(ctx context.Context, domainType string, path string, commandID int, payload any, extraQuery map[string]string) (*Envelope, error) {
	return c.sessionPostForm(ctx, domainType, path, commandID, payload, extraQuery, "params=")
}

// SessionPostTabSeen follows the dedicated PC chat-container transport.
// Its form value starts with a literal dollar before the encoded parameters.
func (c *Client) SessionPostTabSeen(ctx context.Context, domainType, path string, commandID int, payload any) (*Envelope, error) {
	return c.sessionPostForm(ctx, domainType, path, commandID, payload, nil, "params=$")
}

func (c *Client) sessionPostForm(ctx context.Context, domainType, path string, commandID int, payload any, extraQuery map[string]string, prefix string) (*Envelope, error) {
	baseURL := c.registry.Resolve(domainType)
	zpwVer, zpwType, _ := c.registry.Versions()
	fullURL := baseURL + path + "?" + endpoints.CommonQuery(zpwVer, zpwType)
	if len(extraQuery) > 0 {
		fullURL += "&" + EncodeFormQuery(extraQuery)
	}
	encoded, err := c.encryptPayload(payload)
	if err != nil {
		return nil, err
	}
	body := []byte(prefix + crypto.EncodeURIComponent(encoded))
	env, err := c.executeWithRetryCommand(ctx, domainType, http.MethodPost, fullURL, "application/x-www-form-urlencoded", body, requestOptions{commandID: commandID})
	if err != nil {
		return nil, err
	}
	return c.decodeCommandSessionEnvelope(env, commandID)
}

func (c *Client) SessionPostCommandBody(ctx context.Context, domainType string, path string, commandID int, payload any, extraQuery map[string]string) (*Envelope, error) {
	baseURL := c.registry.Resolve(domainType)
	zpwVer, zpwType, _ := c.registry.Versions()
	fullURL := baseURL + path + "?" + endpoints.CommonQuery(zpwVer, zpwType)
	if len(extraQuery) > 0 {
		fullURL += "&" + EncodeFormQuery(extraQuery)
	}
	encoded, err := c.encryptPayload(payload)
	if err != nil {
		return nil, err
	}
	body := []byte("params=" + crypto.EncodeURIComponent(encoded))
	env, err := c.executeWithRetryCommand(ctx, domainType, http.MethodPost, fullURL, "application/x-www-form-urlencoded", body, requestOptions{commandID: commandID})
	if err != nil {
		return nil, err
	}
	return c.decodeSessionEnvelope(env)
}

func (c *Client) SessionPostQueryEncrypted(ctx context.Context, domainType string, path string, payload any, extraQuery map[string]string) (*Envelope, error) {
	baseURL := c.registry.Resolve(domainType)
	zpwVer, zpwType, _ := c.registry.Versions()
	enc, err := c.encryptPayload(payload)
	if err != nil {
		return nil, err
	}
	fullURL := baseURL + path + "?" + endpoints.CommonQuery(zpwVer, zpwType) + "&params=" + crypto.EncodeURIComponent(enc)
	if len(extraQuery) > 0 {
		fullURL += "&" + EncodeFormQuery(extraQuery)
	}
	env, err := c.executeWithRetry(ctx, domainType, http.MethodPost, fullURL, "application/x-www-form-urlencoded", nil)
	if err != nil {
		return nil, err
	}
	return c.decodeSessionEnvelope(env)
}

func (c *Client) SessionPostMultipart(ctx context.Context, domainType string, path string, payload any, extraQuery map[string]string, file MultipartFile) (*Envelope, error) {
	baseURL := c.registry.Resolve(domainType)
	zpwVer, zpwType, _ := c.registry.Versions()
	fullURL := baseURL + path + "?" + endpoints.CommonQuery(zpwVer, zpwType)
	if payload != nil {
		enc, err := c.encryptPayload(payload)
		if err != nil {
			return nil, err
		}
		fullURL += "&params=" + crypto.EncodeURIComponent(enc)
	}
	if len(extraQuery) > 0 {
		fullURL += "&" + EncodeFormQuery(extraQuery)
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	field := file.FieldName
	if field == "" {
		field = "fileContent"
	}
	fname := file.FileName
	if fname == "" {
		fname = "upload.bin"
	}
	part, err := mw.CreateFormFile(field, fname)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(file.Content); err != nil {
		return nil, err
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	env, err := c.executeWithRetry(ctx, domainType, http.MethodPost, fullURL, mw.FormDataContentType(), buf.Bytes())
	if err != nil {
		return nil, err
	}
	if env == nil || env.ErrorCode != 0 {
		return env, nil
	}
	decoded, err := c.decodeSessionEnvelope(env)
	// Only a chunk upload treats these inner codes as acknowledgements.
	if err == nil && file.AcceptChunkAck && field == "chunkContent" && (decoded.ErrorCode == 1 || decoded.ErrorCode == 220) && len(decoded.Data) > 0 && decoded.Data[0] == '{' {
		decoded.ErrorCode, decoded.ErrorMessage = 0, ""
	}
	return decoded, err
}

// SessionPostMultipartForm sends a multipart/form-data POST where the AES-encrypted
// payload is placed in a multipart text form field (e.g. "param") alongside the
// binary file part (e.g. "file_data"), matching Zalo PC /api/backuppc2mb/upload.
func (c *Client) SessionPostMultipartForm(ctx context.Context, domainType string, path string, commandID int, paramField string, payload any, file MultipartFile, timeout time.Duration) (*Envelope, error) {
	baseURL := c.registry.Resolve(domainType)
	zpwVer, zpwType, _ := c.registry.Versions()
	fullURL := baseURL + path + "?" + endpoints.CommonQuery(zpwVer, zpwType)

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if payload != nil {
		enc, err := c.encryptPayload(payload)
		if err != nil {
			return nil, err
		}
		pf := paramField
		if pf == "" {
			pf = "param"
		}
		if err := mw.WriteField(pf, enc); err != nil {
			return nil, err
		}
	}
	field := file.FieldName
	if field == "" {
		field = "file_data"
	}
	fname := file.FileName
	if fname == "" {
		fname = "backup_chunk"
	}
	part, err := mw.CreateFormFile(field, fname)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(file.Content); err != nil {
		return nil, err
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	env, err := c.executeWithRetryCommand(ctx, domainType, http.MethodPost, fullURL, mw.FormDataContentType(), buf.Bytes(), requestOptions{commandID: commandID, timeout: timeout})
	if err != nil {
		return nil, err
	}
	if env == nil || env.ErrorCode != 0 {
		return env, nil
	}
	return c.decodeSessionEnvelope(env)
}

func (c *Client) decodeSessionEnvelope(env *Envelope) (*Envelope, error) {
	return c.decodeCommandSessionEnvelope(env, 0)
}

func (c *Client) decodeCommandSessionEnvelope(env *Envelope, commandID int) (*Envelope, error) {
	if env == nil || env.ErrorCode != 0 {
		return env, nil
	}
	raw := env.Data
	trimmed := bytes.TrimSpace(raw)
	if groupDecision(commandID) && len(trimmed) > 0 && trimmed[0] == '{' {
		return groupDecisionObject(env)
	}
	if len(trimmed) == 0 || trimmed[0] != '"' {
		return env, nil
	}
	var cipherText string
	if err := json.Unmarshal(trimmed, &cipherText); err != nil || cipherText == "" {
		return env, nil
	}
	decryptKey := c.DecryptKey()
	if decryptKey == "" {
		return nil, errors.New("session key zpw_enk is empty")
	}
	plain, err := crypto.DecryptSessionString(cipherText, decryptKey)
	if err != nil {
		return nil, err
	}
	if !json.Valid(plain) {
		return nil, errors.New("invalid JSON in decrypted session response")
	}
	if groupDecision(commandID) {
		return parseGroupDecision(plain)
	}
	// Business payloads may themselves contain data, reqId or act. Only
	// unwrap an object that actually declares a protocol status.
	var fields map[string]json.RawMessage
	if json.Unmarshal(plain, &fields) == nil && fields["error_code"] != nil {
		var inner Envelope
		if err := json.Unmarshal(plain, &inner); err != nil {
			return nil, fmt.Errorf("invalid decrypted envelope: %w", err)
		}
		return &inner, nil
	}
	return &Envelope{Data: plain}, nil
}

func (c *Client) DecodeSessionData(raw json.RawMessage) (json.RawMessage, error) {
	decoded, err := c.decodeSessionEnvelope(&Envelope{Data: raw})
	if err != nil {
		return nil, err
	}
	if decoded.ErrorCode != 0 {
		return nil, fmt.Errorf("inner error_code=%d: %s", decoded.ErrorCode, decoded.ErrorMessage)
	}
	return decoded.Data, nil
}

func (c *Client) encryptPayload(payload any) (string, error) {
	decryptKey := c.DecryptKey()
	if decryptKey == "" {
		return "", errors.New("session key zpw_enk is empty")
	}
	return crypto.EncryptSessionJSON(payload, decryptKey)
}

func (c *Client) executeWithRetry(ctx context.Context, domainType string, method string, fullURL string, contentType string, body []byte) (*Envelope, error) {
	return c.executeWithRetryCommand(ctx, domainType, method, fullURL, contentType, body, requestOptions{})
}

func (c *Client) executeWithRetryCommand(ctx context.Context, domainType string, method string, fullURL string, contentType string, body []byte, opts requestOptions) (*Envelope, error) {
	maxAttempts := c.maxRetries
	if c.disableRetries {
		maxAttempts = 0
	}
	var lastErr error
	currentURL := fullURL
	for attempt := 0; attempt <= maxAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
			}
		}
		var reader io.Reader
		if len(body) > 0 {
			reader = bytes.NewReader(body)
		}
		env, err := c.doJSON(ctx, method, currentURL, contentType, reader, opts)
		if err == nil {
			return env, nil
		}
		// Repeating a group mutation after losing its reply could apply it
		// to a different membership. A missing decision is not transient.
		if groupMutation(opts.commandID) || errors.Is(err, errInvalidGroupDecision) {
			return nil, fmt.Errorf("zalo command %d failed: %w", opts.commandID, err)
		}
		lastErr = err
		var httpErr *HTTPError
		if errors.As(err, &httpErr) && httpErr.StatusCode >= 400 && httpErr.StatusCode < 500 &&
			httpErr.StatusCode != http.StatusRequestTimeout && httpErr.StatusCode != http.StatusTooManyRequests {
			break
		}
		oldBase := c.registry.Resolve(domainType)
		newBase := c.registry.RotateDomain(domainType)
		if newBase != oldBase && strings.HasPrefix(currentURL, oldBase) {
			currentURL = newBase + strings.TrimPrefix(currentURL, oldBase)
		}
	}
	if opts.commandID != 0 {
		return nil, fmt.Errorf("zalo command %d failed after retries: %w", opts.commandID, lastErr)
	}
	return nil, lastErr
}

func cloneHTTPClient(source *http.Client, timeout time.Duration) *http.Client {
	clone := *source
	clone.Timeout = timeout
	return &clone
}

func (c *Client) doJSON(ctx context.Context, method string, rawURL string, contentType string, body io.Reader, opts requestOptions) (*Envelope, error) {
	statusCode, rawBody, reqPath, err := c.performRequest(ctx, method, rawURL, contentType, body, opts)
	if err != nil {
		return nil, err
	}
	if groupDecision(opts.commandID) {
		return groupDecisionHTTP(statusCode, reqPath, rawBody)
	}
	if statusCode == http.StatusRequestTimeout && len(bytes.TrimSpace(rawBody)) > 0 {
		var env Envelope
		if err := json.Unmarshal(rawBody, &env); err == nil && (env.ErrorCode != 0 || len(env.Data) > 0 || env.ErrorMessage != "") {
			return &env, nil
		}
	}
	if statusCode == http.StatusRequestTimeout || statusCode == http.StatusTooManyRequests || statusCode >= 500 {
		return nil, &HTTPError{StatusCode: statusCode, Path: reqPath}
	}
	var env Envelope
	if err := json.Unmarshal(rawBody, &env); err != nil {
		if statusCode >= 400 && statusCode < 500 {
			return nil, &HTTPError{StatusCode: statusCode, Path: reqPath}
		}
		return nil, fmt.Errorf("invalid json from %s (http %d): %w", reqPath, statusCode, err)
	}
	return &env, nil
}

func (c *Client) performRequest(ctx context.Context, method string, rawURL string, contentType string, body io.Reader, opts requestOptions) (int, []byte, string, error) {
	if c.tlsHC != nil {
		return c.performTLSClientRequest(ctx, method, rawURL, contentType, body, opts)
	}
	return c.performStdRequest(ctx, method, rawURL, contentType, body, opts)
}

func (c *Client) performTLSClientRequest(ctx context.Context, method string, rawURL string, contentType string, body io.Reader, opts requestOptions) (int, []byte, string, error) {
	reqCtx := ctx
	var cancel context.CancelFunc
	effectiveTimeout := c.defaultTimeout
	if opts.timeout > 0 {
		effectiveTimeout = opts.timeout
	}
	if effectiveTimeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, effectiveTimeout)
		defer cancel()
	}
	req, err := fhttp.NewRequestWithContext(reqCtx, method, rawURL, body)
	if err != nil {
		return 0, nil, "", err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for name, value := range opts.headers {
		req.Header.Set(name, value)
	}
	req.Header[fhttp.HeaderOrderKey] = []string{
		"accept",
		"content-type",
		"user-agent",
		"accept-encoding",
		"cookie",
	}
	resp, err := c.tlsHC.Do(req)
	if err != nil {
		return 0, nil, req.URL.Path, err
	}
	defer resp.Body.Close()
	bodyReader := fhttp.DecompressBody(resp)
	if bodyReader != resp.Body {
		defer bodyReader.Close()
	}
	rawBody, err := io.ReadAll(bodyReader)
	if err != nil {
		return 0, nil, req.URL.Path, err
	}
	return resp.StatusCode, rawBody, req.URL.Path, nil
}

func (c *Client) performStdRequest(ctx context.Context, method string, rawURL string, contentType string, body io.Reader, opts requestOptions) (int, []byte, string, error) {
	reqCtx := ctx
	var cancel context.CancelFunc
	httpClient := c.hc
	if opts.timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, opts.timeout)
		defer cancel()
		if httpClient.Timeout == 0 || httpClient.Timeout > opts.timeout || httpClient.Timeout < opts.timeout {
			httpClient = cloneHTTPClient(httpClient, opts.timeout)
		}
	}
	req, err := http.NewRequestWithContext(reqCtx, method, rawURL, body)
	if err != nil {
		return 0, nil, "", err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for name, value := range opts.headers {
		req.Header.Set(name, value)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, nil, req.URL.Path, err
	}
	defer resp.Body.Close()
	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, req.URL.Path, err
	}
	return resp.StatusCode, rawBody, req.URL.Path, nil
}
