package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

func TestConversationReferenceHistory(t *testing.T) {
	const head = `{"role":"user","content":"question"}`
	large := strings.Repeat("abcdefg ", 2048)
	for _, tc := range []struct {
		name, body, system, first string
	}{
		{"escaped", `{"me\u0073sages":[{"con\u0074ent":" guide ","r\u006fle":" Developer "},{"CONTENT":[{"text":"ques"},{"te\u0078t":"tion"}],"ROLE":" USER "}]}`, "guide", "question"},
		{"duplicate fields", `{"messages":[{"role":"assistant","ROLE":"user","role":null,"content":"old","content":"question"}]}`, "", "question"},
		{"duplicate arrays", `{"messages":[` + head + `],"me\u0073sages":[{"content":"replacement"}]}`, "", "replacement"},
		{"null array", `{"messages":[` + head + `],"messages":null}`, "", ""},
		{"reset array", `{"messages":[` + head + `],"messages":[],"messages":[{"role":"user","content":"new"}]}`, "", "new"},
		{"null content", `{"messages":[{"role":"user","content":"` + large + `","content":null},null,` + head + `]}`, "", "question"},
		{"late head", `{"messages":[{"role":"user","content":" \t "},{"role":"tool"},{"role":"system","content":"guide"},{"role":"developer","content":"ignored"},{"role":"user","content":[{"text":false}]},` + head + `]}`, "guide", "question"},
		{"later bad role", `{"messages":[` + head + `,{}, {"role":false,"role":"assistant"}]}`, "", ""},
		{"later bad message", `{"messages":[` + head + `,null,42]}`, "", ""},
		{"later syntax error", `{"messages":[` + head + `,{"content":"` + large + `\q"}]}`, "", ""},
		{"late invalid part", `{"messages":[{"role":"user","content":[{"text":"` + large + `"},{"text":42}]},` + head + `]}`, "", "question"},
		{"long history", `{"messages":[` + head + `,{"content":"` + large + `","role":"assistant"}, {"role":"user","content":"different"}]}`, "", "question"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var want string
			if tc.first != "" {
				sum := sha256.Sum256([]byte("user-1\x00" + tc.system + "\x00" + tc.first))
				want = hex.EncodeToString(sum[:16])
			}
			body := []byte(`{"other":"` + large + `",` + tc.body[1:])
			if got := conversationReference(body, "user-1"); got != want {
				t.Fatalf("reference = %q, want %q", got, want)
			}
		})
	}
}

func TestConversationReferenceLongText(t *testing.T) {
	const size = sessionContentPrefixBytes
	for _, text := range []string{
		strings.Repeat("abcdefg ", size),
		strings.Repeat(" ", size+1) + "question",
		strings.Repeat(" ", size*2) + "ignored",
		strings.Repeat("x ", size/2) + `\u0020question`,
		strings.Repeat("x ", size/2-1) + "  question",
		strings.Repeat("x", size-1) + "界question",
		strings.Repeat(`\" \t \u0020`, size),
		"\xff" + strings.Repeat("raw", size),
	} {
		body := []byte(`{"messages":[{"role":"user","content":"` + text + `"},{"role":"user","content":"fallback"}]}`)
		want := sessionReferenceForMessages[json.RawMessage](body, "user-1")
		if got := conversationReference(body, "user-1"); got != want {
			t.Fatalf("reference for %d bytes = %q, want %q", len(text), got, want)
		}
	}
}

func BenchmarkConversationReference(b *testing.B) {
	const user = `{"role":"user","content":"question"}`
	const system = `{"role":"system","content":"guide"},`
	large := strings.Repeat("abcdefg ", 2048)
	assistant := `,{"role":"assistant","content":"` + large + `"}`
	for _, tc := range []struct{ name, messages string }{
		{"Short", user},
		{"Assistant16KiB", user + assistant},
		{"SystemAssistant16KiB", system + user + assistant},
		{"History", system + user + strings.Repeat(`,{"role":"assistant","content":"an answer"},`+user, 128)},
		{"User16KiB", `{"role":"user","content":"` + large + `"}`},
	} {
		body := []byte(`{"messages":[` + tc.messages + `]}`)
		for _, impl := range []struct {
			name string
			ref  func([]byte, string) string
		}{{"Raw", sessionReferenceForMessages[json.RawMessage]}, {"Bounded", conversationReference}} {
			b.Run(tc.name+"/"+impl.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if impl.ref(body, "user-1") == "" {
						b.Fatal("missing reference")
					}
				}
			})
		}
	}
}
