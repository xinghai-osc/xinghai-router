package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGatewayPreflightCacheIsolation(t *testing.T) {
	s := &Service{
		modelConsentCache: newTTLCache[string, bool](time.Minute),
		userConsentCache:  newTTLCache[string, bool](time.Minute),
		quotaAbsentCache:  newTTLCache[quotaRouteKey, struct{}](time.Minute),
		subscriptionCache: newTTLCache[subscriptionRouteKey, subscriptionAccess](time.Minute),
	}
	key := keyContext{userID: "user", keyID: "key", groupID: "group", subscriptionID: "sub"}
	access := subscriptionAccess{Covered: true, SubscriptionID: "sub"}
	s.modelConsentCache.store("m", true)
	s.userConsentCache.store("user", false)
	s.quotaAbsentCache.store(quotaRouteKey{userID: "user", keyID: "key", model: "m"}, struct{}{})
	s.subscriptionCache.store(subscriptionRouteKey{userID: "user", groupID: "group", model: "m", subscriptionID: "sub"}, access)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got := s.gatewayPreflight(ctx, key, "m"); !got.needsConsent || got.subscription != access || got.consentErr != nil {
		t.Fatalf("consent must still be enforced on a cache hit: %+v", got)
	}
	s.userConsentCache.store("user", true)
	if got := s.gatewayPreflight(ctx, key, "m"); got.needsConsent || got.subscription != access || got.consentErr != nil || got.subscriptionErr != nil || got.quotaErr != nil {
		t.Fatalf("unexpected cache verdict: %+v", got)
	}
	key.subscriptionID = "other"
	if got := s.gatewayPreflight(ctx, key, "m"); got.subscription.Covered || !errors.Is(got.subscriptionErr, context.Canceled) {
		t.Fatalf("subscription lookup was not isolated: %+v", got)
	}
	key.subscriptionID = "sub"
	s.userConsentCache.clear()
	if got := s.gatewayPreflight(ctx, key, "m"); !errors.Is(got.consentErr, context.Canceled) {
		t.Fatalf("invalidated consent was reused: %+v", got)
	}
}

func TestStreamingRequestPreservesOptionsAndInput(t *testing.T) {
	for _, body := range []string{
		` { } `,
		`{"model":"m","messages":[{"content":"stream_options"}]}`,
		`{"stream_options":{"include_usage":false,"other":true}}`,
		`{"stream\u005foptions":{"other":true},"promptCache\u004bey":"private"}`,
		`{"promptCacheKey":"private","stream_options":null}`,
	} {
		input := []byte(body)
		out := rewriteOpenAIBody(input, "m", "m", true)
		var want, got map[string]any
		if json.Unmarshal(input, &want) != nil || json.Unmarshal(out, &got) != nil || string(input) != body {
			t.Fatalf("invalid rewrite: %q => %q", body, out)
		}
		delete(want, "promptCacheKey")
		options, _ := want["stream_options"].(map[string]any)
		if options == nil {
			options = make(map[string]any)
		}
		options["include_usage"] = true
		want["stream_options"] = options
		expected, _ := json.Marshal(want)
		actual, _ := json.Marshal(got)
		if !bytes.Equal(expected, actual) || bytes.Count(out, []byte(`"stream_options":`)) != 1 {
			t.Fatalf("rewrite=%s want=%s", out, expected)
		}
	}
	for _, body := range []string{`null`, `[]`, `{`, `{"model":}`, `{}{} `} {
		if got := rewriteOpenAIBody([]byte(body), "", "m", true); string(got) != body {
			t.Fatalf("invalid input was rewritten: %s", got)
		}
	}
	input := []byte(`{"model":"a","model":"m","messages":[{"content":9007199254740993}]}`)
	if got := rewriteOpenAIBody(input, "", "m", true); bytes.Count(got, []byte(`"model"`)) != 1 || !bytes.Contains(got, []byte(`"model":"m"`)) || !bytes.Contains(got, []byte(`9007199254740993`)) {
		t.Fatalf("model or raw message changed: %s", got)
	}
}

func TestGatewayCoalescesOnlyBufferedEventsAfterFirstText(t *testing.T) {
	for _, tc := range []struct {
		name        string
		relay       streamTransform
		start, text string
	}{
		{"chat", (&Service{}).streamResponse, `data: {"choices":[{"delta":{"role":"assistant"}}]}`, `data: {"choices":[{"delta":{"content":"x"}}]}`},
		{"responses", streamResponseDirect, `data: {"type":"response.created"}`, `data: {"type":"response.output_text.delta","delta":"x"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &eventFlushRecorder{ResponseRecorder: httptest.NewRecorder()}
			capture := newStreamCaptureWriter(newFirstTokenWriter(w, &firstTokenTracker{}), true)
			first := tc.start + "\n\n" + tc.text + "\n\n"
			burst := first + strings.Repeat(tc.text+"\n\n", 12)
			check := firstTokenReadFunc(func([]byte) (int, error) {
				if w.Body.String() != burst || string(capture.bytes()) != burst || len(w.flushBytes) != 3 || w.flushBytes[1] != len(first) || w.flushBytes[2] != len(burst) {
					t.Fatalf("flushes before blocking read = %v, first=%d burst=%d", w.flushBytes, len(first), len(burst))
				}
				return 0, io.EOF
			})
			body := io.MultiReader(strings.NewReader(burst), check, strings.NewReader("data: [DONE]\n\n"))
			if _, err := tc.relay(capture, &http.Response{Body: io.NopCloser(body)}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGatewayBodyLengthHintDoesNotOverrideReadLimit(t *testing.T) {
	for _, size := range []int{900, 1024, 1025} {
		body := strings.Repeat("x", size)
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		r.ContentLength = 900
		got, err := readRequestBodyLimited(httptest.NewRecorder(), r, 0, 1024)
		if size > 1024 {
			if !errors.Is(err, errRequestBodyTooLarge) {
				t.Fatalf("size %d: error=%v", size, err)
			}
		} else if err != nil || string(got) != body {
			t.Fatalf("size %d: read %d bytes, error=%v", size, len(got), err)
		}
	}
}

func TestGatewayNormalizationEquivalence(t *testing.T) {
	for _, input := range []string{"", "single", "  multiple   words\r\nand\tmore ", "中文\u3000Ａ\u2002B", "\x00\xff \t end"} {
		want := strings.Join(strings.Fields(input), " ")
		if normalizePolicyText(input, true) != want || normalizePolicyText(input, false) != strings.ToLower(want) {
			t.Fatalf("normalization changed for %q", input)
		}
	}
	const messages = ` { "content" : "A  B\t\"\\" }, { "role" : "user", "content" : [ " a ", 1e3 ] } `
	if got := normalizedPrompt([]byte(`{"messages":[` + messages + `]}`)); got != collapseWhitespace(messages) {
		t.Fatalf("prompt key changed: %q", got)
	}
}

func TestGatewayLongPromptBoundaries(t *testing.T) {
	for _, text := range []string{
		strings.Repeat(" plain text ", 1024),
		strings.Repeat("a", 4*sessionReferenceTextLimit-1) + "界" + strings.Repeat("b", 100),
		strings.Repeat("\t\\\"", 4096),
	} {
		raw, err := json.Marshal(text)
		if err != nil {
			t.Fatal(err)
		}
		if got := sessionReferenceText(raw); got != boundSessionText(text) {
			t.Fatalf("session reference changed for %d bytes", len(raw))
		}
	}
	for _, n := range []int{maxPromptKeyBytes, maxPromptKeyBytes + 1} {
		key := `"` + strings.Repeat("x", n-2) + `"`
		got := normalizedPrompt([]byte(`{"messages":[  ` + key + ` ]}`))
		if n <= maxPromptKeyBytes && got != key || n > maxPromptKeyBytes && got != "" {
			t.Fatalf("normalized key bytes=%d for %d", len(got), n)
		}
	}
	if got := normalizedPrompt([]byte(`{"messages":["ignored"],"messages":null}`)); got != "" {
		t.Fatal("a replaced message list survived normalization")
	}
}

func BenchmarkGatewayChatPreparation(b *testing.B) {
	for _, tc := range []struct {
		name string
		size int
	}{{"1KiB", 1024}, {"64KiB", 64 << 10}} {
		body := []byte(`{"model":"m","stream":true,"messages":[{"role":"user","content":"` + strings.Repeat("a", tc.size) + `"}]}`)
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if len(rewriteOpenAIBody(body, "m", "m", true)) <= len(body) || normalizedPrompt(body) == "" {
					b.Fatal("missing usage option or prompt")
				}
			}
		})
	}
}
