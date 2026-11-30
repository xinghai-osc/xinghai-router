package app

import (
	"net/http"
	"testing"
)

func FuzzCompactFirstToken(f *testing.F) {
	for _, seed := range []string{"hello", "", " \u3000", "你好", "\xff", `\u4e2d`, `\"`, `","content":"`, `","type":"ping","unused":"`, "\x00"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		for _, data := range []string{
			`{"choices":[{"delta":{"content":"` + text + `"}}]}`,
			`{"type":"response.output_text.delta","delta":"` + text + `"}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"` + text + `"}}`,
			text,
		} {
			frame := []byte(data)
			if got, want := hasStreamOutput(frame, "response.output_text.delta"), decodeStreamOutput(frame, "response.output_text.delta"); got != want {
				t.Fatalf("frame %q: got %t, want %t", data, got, want)
			}
		}
	})
}

func BenchmarkFirstTokenWireShapes(b *testing.B) {
	for _, tc := range []struct{ name, data string }{
		{"Anthropic", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"你好"}}`},
		{"Responses", `{"type":"response.output_text.delta","delta":"Hello"}`},
		{"ChatMetadata", `{"id":"chatcmpl-abc","object":"chat.completion.chunk","created":1730000000,"model":"test","choices":[{"index":0,"delta":{"content":"Hello"},"finish_reason":null}]}`},
		{"ChatEscaped", `{"choices":[{"delta":{"content":"\u4e2d"}}]}`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			frame := []byte("data: " + tc.data + "\n\n")
			sink := &quotaFailWriter{header: make(http.Header)}
			b.ReportAllocs()
			for b.Loop() {
				var tracker firstTokenTracker
				w := newFirstTokenWriter(sink, &tracker)
				if _, err := w.Write(frame); err != nil || tracker.at.IsZero() {
					b.Fatalf("unrecognized frame: %v", err)
				}
			}
		})
	}
}
