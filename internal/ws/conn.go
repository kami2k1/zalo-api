package ws

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/kami2k1/zalo-api/internal/crypto"
	"github.com/kami2k1/zalo-api/internal/httpclient"
)

var ErrAlreadyListening = errors.New("zalo ws: listener is already running")

type Config struct {
	URL            string
	HTTPClient     *http.Client
	Jar            *httpclient.SessionJar
	Cipher         *crypto.WSCipher
	PingInterval   time.Duration
	AuthTimeout    time.Duration
	ConnectTimeout time.Duration
	ReconnectMin   time.Duration
	ReconnectMax   time.Duration
	OnConnected    func(endpoint string, reconnected bool)
	OnDisconnected func(code int, err error, willRetry bool)
	OnError        func(error)
	OnFrame        func(Frame, []byte)
}

type Conn struct {
	config    Config
	mu        sync.Mutex
	current   *websocket.Conn
	started   bool
	closed    bool
	runCancel context.CancelFunc
	writeMu   sync.Mutex
}

func New(config Config) (*Conn, error) {
	if config.URL == "" {
		return nil, errors.New("zalo ws: missing endpoint")
	}
	if config.Jar == nil {
		return nil, errors.New("zalo ws: missing session cookie jar")
	}
	if config.HTTPClient == nil {
		config.HTTPClient = http.DefaultClient
	}
	if config.Cipher == nil {
		config.Cipher = crypto.NewWSCipher()
	}
	if config.PingInterval <= 0 {
		config.PingInterval = 60 * time.Second
	}
	if config.AuthTimeout <= 0 {
		config.AuthTimeout = 15 * time.Second
	}
	if config.ConnectTimeout <= 0 {
		config.ConnectTimeout = 15 * time.Second
	}
	if config.ReconnectMin <= 0 {
		config.ReconnectMin = 2 * time.Second
	}
	if config.ReconnectMax <= 0 {
		config.ReconnectMax = 60 * time.Second
	}
	return &Conn{config: config}, nil
}

func (c *Conn) Run(ctx context.Context) error {
	runCtx, runCancel := context.WithCancel(ctx)
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()
		runCancel()
		return ErrAlreadyListening
	}
	if c.closed {
		c.mu.Unlock()
		runCancel()
		return errors.New("zalo ws: connection is closed")
	}
	c.started = true
	c.runCancel = runCancel
	c.mu.Unlock()
	defer func() {
		runCancel()
		c.mu.Lock()
		c.started = false
		c.current = nil
		c.runCancel = nil
		c.mu.Unlock()
	}()

	attempt := 0
	reconnected := false
	for {
		if err := runCtx.Err(); err != nil {
			return err
		}
		endpoint, err := SocketURL(c.config.URL, time.Now())
		if err != nil {
			return err
		}
		connectCtx, cancel := context.WithTimeout(runCtx, c.config.ConnectTimeout)
		dialClient := *c.config.HTTPClient
		dialClient.Timeout = 0
		dialClient.Jar = nil
		headers := http.Header{
			"Origin": []string{"https://chat.zalo.me"},
		}
		if cookieHeader := c.config.Jar.CookieHeaderFor(endpoint); cookieHeader != "" {
			headers.Set("Cookie", cookieHeader)
		}
		wsConn, _, err := websocket.Dial(connectCtx, endpoint, &websocket.DialOptions{
			HTTPClient: &dialClient,
			HTTPHeader: headers,
		})
		cancel()
		if err != nil {
			if runCtx.Err() != nil {
				return runCtx.Err()
			}
			attempt++
			c.notifyDisconnected(0, err, true)
			if !c.waitRetry(runCtx, attempt) {
				return runCtx.Err()
			}
			reconnected = true
			continue
		}

		c.mu.Lock()
		c.current = wsConn
		c.mu.Unlock()
		c.config.Cipher.Reset()
		readErr := c.runConnection(runCtx, wsConn, endpoint, reconnected)
		_ = wsConn.Close(websocket.StatusNormalClosure, "")
		c.mu.Lock()
		if c.current == wsConn {
			c.current = nil
		}
		closed := c.closed
		c.mu.Unlock()
		if runCtx.Err() != nil {
			return runCtx.Err()
		}
		if closed {
			return nil
		}
		if readErr == nil {
			return nil
		}
		code := int(websocket.CloseStatus(readErr))
		if code == 1000 || code == 3000 || code == 3003 {
			c.notifyDisconnected(code, readErr, false)
			return readErr
		}
		attempt++
		c.notifyDisconnected(code, readErr, true)
		if !c.waitRetry(runCtx, attempt) {
			return runCtx.Err()
		}
		reconnected = true
	}
}

func (c *Conn) runConnection(ctx context.Context, conn *websocket.Conn, endpoint string, reconnected bool) error {
	conn.SetReadLimit(32 << 20)
	authCtx, cancel := context.WithTimeout(ctx, c.config.AuthTimeout)
	_, data, err := conn.Read(authCtx)
	cancel()
	if err != nil {
		return err
	}
	frame, err := DecodeFrame(data)
	if err != nil {
		return err
	}
	_, payload, err := ParseAuthen(frame, c.config.Cipher)
	if err != nil {
		return err
	}
	if c.config.OnConnected != nil {
		c.config.OnConnected(endpoint, reconnected)
	}
	if err := c.emitFrame(frame, payload); err != nil {
		return err
	}

	pingTicker := time.NewTicker(c.config.PingInterval)
	defer pingTicker.Stop()
	errCh := make(chan error, 1)
	readCtx, readCancel := context.WithCancel(ctx)
	defer readCancel()
	go func() {
		for {
			_, data, err := conn.Read(readCtx)
			if err != nil {
				select {
				case errCh <- err:
				default:
				}
				return
			}
			frame, err := DecodeFrame(data)
			if err == nil {
				err = c.handleFrame(frame)
			}
			if err != nil {
				select {
				case errCh <- err:
				default:
				}
				return
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			readCancel()
			return ctx.Err()
		case err := <-errCh:
			return err
		case <-pingTicker.C:
			payload, err := EncodePing(time.Now().UnixMilli())
			if err != nil {
				return err
			}
			if err := c.write(ctx, conn, payload); err != nil {
				return err
			}
		}
	}
}

func (c *Conn) handleFrame(frame Frame) error {
	env, err := DecodeEnvelope(frame)
	if err != nil {
		return err
	}
	if env.Cmd == CmdPing {
		return nil
	}
	data, err := encodedData(env.Data)
	if err != nil {
		return err
	}
	payload, err := DecodePayload(c.config.Cipher, data, env.Encrypt)
	if err != nil {
		return err
	}
	return c.emitFrame(frame, payload)
}

func (c *Conn) emitFrame(frame Frame, payload []byte) error {
	if c.config.OnFrame != nil {
		c.config.OnFrame(frame, append([]byte(nil), payload...))
	}
	return nil
}

func (c *Conn) Send(ctx context.Context, cmd uint16, subCmd uint8, data any) error {
	return c.SendVersion(ctx, DefaultVersion, cmd, subCmd, data)
}

func (c *Conn) SendVersion(ctx context.Context, version uint8, cmd uint16, subCmd uint8, data any) error {
	if version == 0 {
		version = DefaultVersion
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	message, err := EncodeEnvelope(Envelope{Version: version, Cmd: cmd, SubCmd: subCmd, Data: payload})
	if err != nil {
		return err
	}
	c.mu.Lock()
	conn := c.current
	c.mu.Unlock()
	if conn == nil {
		return errors.New("zalo ws: socket is not connected")
	}
	return c.write(ctx, conn, message)
}

func (c *Conn) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	conn := c.current
	cancel := c.runCancel
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if conn != nil {
		return conn.Close(websocket.StatusNormalClosure, "")
	}
	return nil
}

func (c *Conn) write(ctx context.Context, conn *websocket.Conn, data []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return conn.Write(ctx, websocket.MessageBinary, data)
}

func (c *Conn) waitRetry(ctx context.Context, attempt int) bool {
	delay := c.config.ReconnectMin
	for i := 1; i < attempt && delay < c.config.ReconnectMax; i++ {
		delay *= 2
	}
	if delay > c.config.ReconnectMax {
		delay = c.config.ReconnectMax
	}
	jitter := time.Duration(rand.Int63n(int64(delay/4 + 1)))
	timer := time.NewTimer(delay + jitter)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (c *Conn) notifyDisconnected(code int, err error, willRetry bool) {
	if c.config.OnDisconnected != nil {
		c.config.OnDisconnected(code, err, willRetry)
	}
	if c.config.OnError != nil && err != nil {
		c.config.OnError(err)
	}
}
