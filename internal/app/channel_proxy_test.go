package app

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidChannelProxyURL(t *testing.T) {
	valid := []string{
		"",
		"http://127.0.0.1:7890",
		"https://proxy.example.test:8443",
		"http://proxy.example.test:3128/",
		"socks5://127.0.0.1:1080",
		"socks5h://[::1]:1080",
	}
	for _, value := range valid {
		if err := validChannelProxyURL(value); err != nil {
			t.Errorf("validChannelProxyURL(%q) rejected a supported proxy: %v", value, err)
		}
	}
	invalid := []string{
		"proxy.example.test:3128",
		"ftp://proxy.example.test:21",
		"http://proxy.example.test",
		"http://user:pass@proxy.example.test:3128",
		"http://proxy.example.test:3128/path",
		"http://proxy.example.test:3128?query=1",
		"http://proxy.example.test:3128#fragment",
		"http://proxy example.test:3128",
	}
	for _, value := range invalid {
		if err := validChannelProxyURL(value); err == nil {
			t.Errorf("validChannelProxyURL(%q) accepted an invalid proxy", value)
		}
	}
}

func TestChannelProxyRequestURLIncludesCredentials(t *testing.T) {
	proxy := channelProxy{URL: "http://127.0.0.1:7890", Username: "fake-user", Password: "fake-pass"}
	target, err := proxy.requestURL()
	if err != nil {
		t.Fatal(err)
	}
	if target.Scheme != "http" || target.Host != "127.0.0.1:7890" {
		t.Fatalf("unexpected proxy target: %s", target)
	}
	password, _ := target.User.Password()
	if target.User.Username() != "fake-user" || password != "fake-pass" {
		t.Fatal("proxy credentials were not attached")
	}
	if _, err := (channelProxy{URL: "socks5://127.0.0.1:1080", Username: ""}).requestURL(); err != nil {
		t.Fatal(err)
	}
}

func TestChannelProxyClientRoutesThroughProxy(t *testing.T) {
	var seenProxyAuthorization string
	proxyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenProxyAuthorization = r.Header.Get("Proxy-Authorization")
		if r.URL.String() != "http://upstream.invalid/v1/chat/completions" {
			t.Errorf("proxy received unexpected URL %q", r.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer proxyServer.Close()

	client := channelProxyClient(http.DefaultClient, channelProxy{URL: proxyServer.URL, Username: "fake-user", Password: "fake-pass"})
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://upstream.invalid/v1/chat/completions", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", response.StatusCode)
	}
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("fake-user:fake-pass"))
	if seenProxyAuthorization != want {
		t.Fatalf("proxy authorization=%q want=%q", seenProxyAuthorization, want)
	}
}

func TestChannelProxyClientWithoutProxyUsesBaseClient(t *testing.T) {
	base := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusTeapot, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header), Request: r}, nil
	})}
	if got := channelProxyClient(base, channelProxy{}); got != base {
		t.Fatal("a channel without a proxy must reuse the base client")
	}
}

func TestChannelProxyClientFailsClosedForInvalidProxy(t *testing.T) {
	client := channelProxyClient(http.DefaultClient, channelProxy{URL: "http://proxy.example.test"})
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://upstream.invalid/v1/models", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(request); err == nil {
		t.Fatal("an invalid stored proxy must not fall back to a direct request")
	}
}

func TestChannelProxyPasswordRoundTrip(t *testing.T) {
	s := &Service{cfg: Config{EncryptionKey: channelCredentialTestKey}}
	stored, err := s.storeChannelProxyPassword("fake-proxy-pass")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, "fake-proxy-pass") {
		t.Fatal("proxy password was not encrypted")
	}
	proxy, err := s.channelProxyValue("http://127.0.0.1:7890", "fake-user", stored)
	if err != nil || proxy.Password != "fake-proxy-pass" {
		t.Fatal("proxy password round trip failed")
	}
	if _, err := s.channelProxyValue("http://127.0.0.1:7890", "fake-user", "bad-ciphertext"); err == nil {
		t.Fatal("corrupt proxy ciphertext must fail closed")
	}
	if _, err := s.channelProxyValue("http://127.0.0.1:7890", "", ""); err != nil {
		t.Fatal(err)
	}
}

func TestCreateChannelRejectsInvalidProxy(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{
			name: "unsupported scheme",
			body: `{"name":"fake-channel","base_url":"https://example.test","api_keys":"fake-key","models":["fake-model"],"proxy_url":"ftp://proxy.example.test:21"}`,
		},
		{
			name: "missing port",
			body: `{"name":"fake-channel","base_url":"https://example.test","api_keys":"fake-key","models":["fake-model"],"proxy_url":"http://proxy.example.test"}`,
		},
		{
			name: "credentials in url",
			body: `{"name":"fake-channel","base_url":"https://example.test","api_keys":"fake-key","models":["fake-model"],"proxy_url":"http://user:pass@proxy.example.test:3128"}`,
		},
		{
			name: "credentials without url",
			body: `{"name":"fake-channel","base_url":"https://example.test","api_keys":"fake-key","models":["fake-model"],"proxy_username":"fake-user"}`,
		},
		{
			name: "password without username",
			body: `{"name":"fake-channel","base_url":"https://example.test","api_keys":"fake-key","models":["fake-model"],"proxy_url":"http://proxy.example.test:3128","proxy_password":"fake-pass"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &Service{}
			r := httptest.NewRequest(http.MethodPost, "/admin/channels", strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			s.createChannel(w, r)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), "proxy") {
				t.Fatalf("error does not mention the proxy configuration: %s", w.Body.String())
			}
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
