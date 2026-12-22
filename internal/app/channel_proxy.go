package app

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

const (
	maxChannelProxyURLLen      = 2048
	maxChannelProxyUsernameLen = 256
	maxChannelProxyPasswordLen = 2048
)

type channelProxy struct {
	URL      string
	Username string
	Password string
}

func (p channelProxy) empty() bool {
	return strings.TrimSpace(p.URL) == ""
}

func (p channelProxy) requestURL() (*url.URL, error) {
	raw := strings.TrimSpace(p.URL)
	if raw == "" {
		return nil, nil
	}
	if err := validChannelProxyURL(raw); err != nil {
		return nil, err
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("proxy_url must be an HTTP, HTTPS, SOCKS5, or SOCKS5H URL")
	}
	username := strings.TrimSpace(p.Username)
	if username != "" {
		if p.Password != "" {
			u.User = url.UserPassword(username, p.Password)
		} else {
			u.User = url.User(username)
		}
	}
	return u, nil
}

func validChannelProxyURL(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if len(value) > maxChannelProxyURLLen {
		return fmt.Errorf("proxy_url must be at most %d characters", maxChannelProxyURLLen)
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f || r == ' ' {
			return fmt.Errorf("proxy_url must not contain whitespace or control characters")
		}
	}
	u, err := url.Parse(value)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return fmt.Errorf("proxy_url must be an HTTP, HTTPS, SOCKS5, or SOCKS5H URL with a host")
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "socks5", "socks5h":
	default:
		return fmt.Errorf("proxy_url scheme must be http, https, socks5, or socks5h")
	}
	if u.User != nil {
		return fmt.Errorf("proxy_url must not contain credentials; use proxy_username and proxy_password")
	}
	if u.Port() == "" {
		return fmt.Errorf("proxy_url must include an explicit port")
	}
	if u.Path != "" && u.Path != "/" {
		return fmt.Errorf("proxy_url must not contain a path")
	}
	if u.RawQuery != "" || u.Fragment != "" || u.RawPath != "" {
		return fmt.Errorf("proxy_url must not contain a query, fragment, or escaped path")
	}
	return nil
}

func validChannelProxyCredential(name, value string, max int) error {
	if len(value) > max {
		return fmt.Errorf("%s must be at most %d characters", name, max)
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%s must not contain control characters", name)
		}
	}
	return nil
}

var channelProxyTransports sync.Map

func channelProxyTransport(target *url.URL) *http.Transport {
	key := sha256.Sum256([]byte(target.String()))
	if cached, ok := channelProxyTransports.Load(key); ok {
		return cached.(*http.Transport)
	}
	transport := upstreamTransport().Clone()
	transport.Proxy = http.ProxyURL(target)
	actual, _ := channelProxyTransports.LoadOrStore(key, transport)
	return actual.(*http.Transport)
}

type failingTransport struct{ err error }

func (t failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, t.err
}

func channelProxyClient(base *http.Client, proxy channelProxy) *http.Client {
	if proxy.empty() {
		return base
	}
	if base == nil {
		base = http.DefaultClient
	}
	client := *base
	target, err := proxy.requestURL()
	if err != nil {
		client.Transport = failingTransport{err: err}
		return &client
	}
	client.Transport = channelProxyTransport(target)
	return &client
}

func (s *Service) channelProxyValue(rawURL, username, encryptedPassword string) (channelProxy, error) {
	proxy := channelProxy{URL: strings.TrimSpace(rawURL), Username: strings.TrimSpace(username)}
	if strings.TrimSpace(encryptedPassword) == "" {
		return proxy, nil
	}
	password, err := crypt(s.cfg.EncryptionKey, encryptedPassword, true)
	if err != nil {
		return channelProxy{}, err
	}
	proxy.Password = password
	return proxy, nil
}

func (s *Service) storeChannelProxyPassword(password string) (string, error) {
	if password == "" {
		return "", nil
	}
	return crypt(s.cfg.EncryptionKey, password, false)
}
