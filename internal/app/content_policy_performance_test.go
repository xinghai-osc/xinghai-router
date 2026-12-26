package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

func TestContentPolicyDefaultHashEquivalence(t *testing.T) {
	s := &Service{cfg: Config{EncryptionKey: "test encryption key"}}
	snapshot := contentPolicySnapshot{Settings: defaultContentPolicySettings()}
	snapshot.Rules = []contentPolicyRule{{ID: "ignored", Enabled: true, Term: "hello", Action: "block"}}
	check := func(body, raw string) {
		t.Helper()
		if got := extractPolicyText([]byte(body)); got != raw {
			t.Fatalf("extracted text changed: got %d bytes, want %d", len(got), len(raw))
		}
		preserved := strings.Join(strings.Fields(raw), " ")
		lower := strings.ToLower(preserved)
		if normalizePolicyText(raw, true) != preserved || normalizePolicyText(raw, false) != lower {
			t.Fatal("whitespace or case normalization changed")
		}
		mac := hmac.New(sha256.New, []byte(s.cfg.EncryptionKey))
		mac.Write([]byte(lower))
		got := s.evaluateContentPolicy(snapshot, []byte(body))
		if got.Decision != "allow" || got.MatchedRuleIDs == nil || len(got.MatchedRuleIDs) != 0 || got.Excerpt != "" || got.ContentLength != len(raw) || got.ContentHash != hex.EncodeToString(mac.Sum(nil)) {
			t.Fatalf("unexpected audit result: %+v", got)
		}
	}
	check(`{"model":"ignored","MESSAGEs":[{"CoNTENT":" Hello, 世界!  "}],"other":{"text":"ignored"}}`, " Hello, 世界!  ")
	check(`{"input":["",null,"a","",["b",{"TeXt":"c"}],{"role":"ignored"},""]}`, "a\n\nb\nc\n")
	check(`{"prompt":"ignored","prompt":"\tΑΒ \u00a0\u2002İK\r\n\u3000Ａ hello  end\t"}`, "\tΑΒ \u00a0\u2002İK\r\n\u3000Ａ hello  end\t")
	check(`{"prompt":"`+"\xff"+`\ud800"}`, "\ufffd\ufffd")
	for _, body := range []string{`{"prompt":"ignored","other":1e999}`, `{"prompt":"ignored"} {}`, `[{"text":"ignored"}]`, `null`, `{`} {
		check(body, "")
	}
	long := strings.Repeat("a", maxPolicyScanBytes-1)
	check(`{"prompt":"`+long+`界"}`, long+"界"[:1])
	check(`{"messages":["`+long+`","ignored"]}`, long+"\n")
}

func TestContentPolicyMatchesBeyondExcerpt(t *testing.T) {
	s := &Service{cfg: Config{EncryptionKey: "test encryption key"}}
	snapshot := contentPolicySnapshot{
		Settings: contentPolicySettings{Mode: "block", StoreMode: "excerpt"},
		Rules:    []contentPolicyRule{{ID: "rule", Enabled: true, Term: "hello", Action: "block"}},
	}
	prefix := strings.Repeat("界", maxAuditExcerpt-1)
	got := s.evaluateContentPolicy(snapshot, []byte(`{"content":"`+prefix+`\u2003 Hello"}`))
	if got.Decision != "block" || got.Excerpt != prefix+" " || got.ContentHash != s.contentHash(prefix+" hello") {
		t.Fatal("audit excerpt truncated the rule scan or hash")
	}
}

func BenchmarkContentPolicyDefaultHash(b *testing.B) {
	s := &Service{cfg: Config{EncryptionKey: "test encryption key"}}
	snapshot := contentPolicySnapshot{Settings: defaultContentPolicySettings()}
	for _, tc := range []struct {
		name, message string
		turns         int
	}{
		{"short", "Hello, world!", 1},
		{"lower", strings.Repeat("the quick brown fox jumps over the lazy dog. ", 1536), 1},
		{"mixed", strings.Repeat("The quick brown fox jumps over the lazy dog. ", 1536), 1},
		{"unicode", strings.Repeat("这是一个 Unicode 示例，ΑΒ 和中文。 ", 1280), 1},
		{"spaced", strings.Repeat("  function example() {\n\treturn true;\n} ", 1536), 1},
		{"history", "Please explain this code.", 256},
	} {
		messages := make([]map[string]string, tc.turns)
		for i := range messages {
			messages[i] = map[string]string{"role": "user", "content": strings.TrimSpace(tc.message)}
		}
		body, err := json.Marshal(map[string]any{"model": "m", "messages": messages})
		if err != nil {
			b.Fatal(err)
		}
		b.Run(tc.name, func(b *testing.B) {
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			for b.Loop() {
				s.evaluateContentPolicy(snapshot, body)
			}
		})
	}
}
