package httpclient

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"time"

	fhttp "github.com/bogdanfinn/fhttp"
)

const defaultAppCookieTTL = 365 * 24 * time.Hour

var zaloCookieTargets = []struct {
	rawURL string
	domain string
}{
	{rawURL: "https://zaloapp.com", domain: ".zaloapp.com"},
	{rawURL: "https://zalo.me", domain: ".zalo.me"},
	{rawURL: "https://chat.zalo.me", domain: "chat.zalo.me"},
	{rawURL: "https://wpa.chat.zalo.me", domain: ".chat.zalo.me"},
}

type StoredCookie struct {
	Name     string    `json:"name"`
	Value    string    `json:"value"`
	Domain   string    `json:"domain"`
	Path     string    `json:"path"`
	URL      string    `json:"url"`
	Expires  time.Time `json:"expires"`
	Secure   bool      `json:"secure"`
	HttpOnly bool      `json:"http_only"`
}

type SessionJar struct {
	mu                 sync.RWMutex
	jar                *cookiejar.Jar
	tracked            map[string]StoredCookie
	latestZPWSek       string
	latestZPWSekExpiry time.Time
}

func NewSessionJar() (*SessionJar, error) {
	j, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &SessionJar{
		jar:     j,
		tracked: make(map[string]StoredCookie),
	}, nil
}

func (s *SessionJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jar.SetCookies(u, cookies)
	for _, c := range cookies {
		if c == nil {
			continue
		}
		dom := c.Domain
		if dom == "" {
			dom = u.Hostname()
		}
		path := c.Path
		if path == "" {
			path = "/"
		}
		key := dom + "|" + path + "|" + c.Name
		if c.MaxAge < 0 || (!c.Expires.IsZero() && c.Expires.Before(time.Now())) {
			delete(s.tracked, key)
			continue
		}
		if c.Name == "zpw_sek" && c.Value != "" {
			if c.Value != s.latestZPWSek {
				s.latestZPWSek = c.Value
				if !c.Expires.IsZero() {
					s.latestZPWSekExpiry = c.Expires
				} else {
					s.latestZPWSekExpiry = time.Time{}
				}
			} else if !c.Expires.IsZero() && c.Expires.After(s.latestZPWSekExpiry) {
				s.latestZPWSekExpiry = c.Expires
			}
		}
		s.tracked[key] = StoredCookie{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   dom,
			Path:     path,
			URL:      u.Scheme + "://" + u.Host,
			Expires:  c.Expires,
			Secure:   c.Secure,
			HttpOnly: c.HttpOnly,
		}
	}
}

func (s *SessionJar) Cookies(u *url.URL) []*http.Cookie {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.jar.Cookies(u)
}

func (s *SessionJar) SetAppCookieWithExpiry(zpwSek string, exp time.Time) error {
	if zpwSek == "" {
		return nil
	}
	now := time.Now()
	if exp.IsZero() || !exp.After(now) {
		exp = now.Add(defaultAppCookieTTL)
	}
	for _, target := range zaloCookieTargets {
		u, err := url.Parse(target.rawURL)
		if err != nil {
			return err
		}
		s.SetCookies(u, []*http.Cookie{
			{
				Name:     "zpw_sek",
				Value:    zpwSek,
				Domain:   target.domain,
				Path:     "/",
				Expires:  exp,
				Secure:   true,
				HttpOnly: true,
				SameSite: http.SameSiteNoneMode,
			},
		})
	}
	return nil
}

func (s *SessionJar) SetAppCookie(zpwSek string) error {
	exp := s.ZPWSekExpiry()
	if exp.IsZero() || !exp.After(time.Now().Add(24*time.Hour)) {
		exp = time.Now().Add(defaultAppCookieTTL)
	}
	return s.SetAppCookieWithExpiry(zpwSek, exp)
}

func (s *SessionJar) SyncAppCookies() error {
	sek := s.ZPWSek()
	if sek == "" {
		return nil
	}
	return s.SetAppCookie(sek)
}

func (s *SessionJar) ZPWSek() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	now := time.Now()
	if s.latestZPWSek != "" && (s.latestZPWSekExpiry.IsZero() || s.latestZPWSekExpiry.After(now)) {
		return s.latestZPWSek
	}
	for _, c := range s.tracked {
		if c.Name == "zpw_sek" && c.Value != "" && (c.Expires.IsZero() || c.Expires.After(now)) {
			return c.Value
		}
	}
	return ""
}

func (s *SessionJar) ZPWSekExpiry() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	now := time.Now()
	var best time.Time
	if !s.latestZPWSekExpiry.IsZero() && s.latestZPWSekExpiry.After(now) {
		best = s.latestZPWSekExpiry
	}
	for _, c := range s.tracked {
		if c.Name == "zpw_sek" && c.Value != "" && !c.Expires.IsZero() && c.Expires.After(now) && c.Expires.After(best) {
			best = c.Expires
		}
	}
	return best
}

func (s *SessionJar) Export() []StoredCookie {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]StoredCookie, 0, len(s.tracked))
	now := time.Now()
	for _, c := range s.tracked {
		if !c.Expires.IsZero() && c.Expires.Before(now) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func (s *SessionJar) Import(items []StoredCookie) error {
	for _, item := range items {
		rawURL := item.URL
		if rawURL == "" {
			host := strings.TrimPrefix(item.Domain, ".")
			rawURL = "https://" + host
		}
		u, err := url.Parse(rawURL)
		if err != nil {
			continue
		}
		s.SetCookies(u, []*http.Cookie{
			{
				Name:     item.Name,
				Value:    item.Value,
				Domain:   item.Domain,
				Path:     item.Path,
				Expires:  item.Expires,
				Secure:   item.Secure,
				HttpOnly: item.HttpOnly,
			},
		})
	}
	if s.ZPWSek() != "" {
		_ = s.SyncAppCookies()
	}
	return nil
}

func (s *SessionJar) CookieHeaderFor(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	if u.Scheme == "wss" {
		u.Scheme = "https"
	} else if u.Scheme == "ws" {
		u.Scheme = "http"
	}
	list := s.Cookies(u)
	if len(list) == 0 {
		return ""
	}
	parts := make([]string, 0, len(list))
	for _, c := range list {
		parts = append(parts, c.Name+"="+c.Value)
	}
	return strings.Join(parts, "; ")
}

func (s *SessionJar) Clear() {
	j, err := cookiejar.New(nil)
	if err != nil {
		return
	}
	s.mu.Lock()
	s.jar = j
	s.tracked = make(map[string]StoredCookie)
	s.latestZPWSek = ""
	s.latestZPWSekExpiry = time.Time{}
	s.mu.Unlock()
}

// AsFHTTP adapts SessionJar to bogdanfinn/fhttp.CookieJar so tls-client shares
// the exact same cookie state (including zpw_sek and session snapshots) as WebSocket.
func (s *SessionJar) AsFHTTP() fhttp.CookieJar {
	return &fhttpJarAdapter{jar: s}
}

type fhttpJarAdapter struct {
	jar *SessionJar
}

func (a *fhttpJarAdapter) SetCookies(u *url.URL, cookies []*fhttp.Cookie) {
	if len(cookies) == 0 {
		return
	}
	converted := make([]*http.Cookie, 0, len(cookies))
	for _, c := range cookies {
		if c == nil {
			continue
		}
		converted = append(converted, &http.Cookie{
			Name:       c.Name,
			Value:      c.Value,
			Quoted:     c.Quoted,
			Path:       c.Path,
			Domain:     c.Domain,
			Expires:    c.Expires,
			RawExpires: c.RawExpires,
			MaxAge:     c.MaxAge,
			Secure:     c.Secure,
			HttpOnly:   c.HttpOnly,
			SameSite:   http.SameSite(c.SameSite),
			Raw:        c.Raw,
			Unparsed:   c.Unparsed,
		})
	}
	a.jar.SetCookies(u, converted)
}

func (a *fhttpJarAdapter) Cookies(u *url.URL) []*fhttp.Cookie {
	cookies := a.jar.Cookies(u)
	if len(cookies) == 0 {
		return nil
	}
	converted := make([]*fhttp.Cookie, 0, len(cookies))
	for _, c := range cookies {
		if c == nil {
			continue
		}
		converted = append(converted, &fhttp.Cookie{
			Name:       c.Name,
			Value:      c.Value,
			Quoted:     c.Quoted,
			Path:       c.Path,
			Domain:     c.Domain,
			Expires:    c.Expires,
			RawExpires: c.RawExpires,
			MaxAge:     c.MaxAge,
			Secure:     c.Secure,
			HttpOnly:   c.HttpOnly,
			SameSite:   fhttp.SameSite(c.SameSite),
			Raw:        c.Raw,
			Unparsed:   c.Unparsed,
		})
	}
	return converted
}
