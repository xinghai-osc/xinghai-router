package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestOpenAIToAnthropicFlushesMixedDeltas(t *testing.T) {
	const first = `data: {"id":"msg","model":"test","choices":[{"delta":{"content":"中\n\"<&"}}]}` + "\r\n\r\n"
	const rest = `data: {"choices":[{"delta":{"tool_calls":[{"index":7,"id":"f","function":{"name":"run","arguments":"{\"q\":"}}]}}]}` + "\n\n" +
		`data: {"choices":[{"delta":{"tool_calls":[{"index":7,"function":{"arguments":"\"汉\"}"}}]},"finish_reason":"tool_calls"}]}` + "\n\n"
	w := httptest.NewRecorder()
	remainder := strings.NewReader(rest)
	tail := firstTokenReadFunc(func(p []byte) (int, error) {
		if !w.Flushed || !strings.Contains(w.Body.String(), "event: content_block_delta\n") {
			t.Fatal("text delta was not flushed before reading the next chunk")
		}
		return remainder.Read(p)
	})
	_, err := streamOpenAIToAnthropic(w, &http.Response{Body: io.NopCloser(io.MultiReader(strings.NewReader(first), tail))})
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	for frame := range strings.SplitSeq(strings.TrimSpace(w.Body.String()), "\n\n") {
		name, payload, ok := strings.Cut(frame, "\ndata: ")
		var event map[string]any
		if !ok || json.Unmarshal([]byte(payload), &event) != nil || event["type"] != strings.TrimPrefix(name, "event: ") {
			t.Fatalf("invalid SSE frame %q", frame)
		}
		if event["type"] == "content_block_delta" {
			got = append(got, event)
		}
	}
	want := []map[string]any{
		{"type": "content_block_delta", "index": float64(0), "delta": map[string]any{"type": "text_delta", "text": "中\n\"<&"}},
		{"type": "content_block_delta", "index": float64(1), "delta": map[string]any{"type": "input_json_delta", "partial_json": `{"q":`}},
		{"type": "content_block_delta", "index": float64(1), "delta": map[string]any{"type": "input_json_delta", "partial_json": `"汉"}`}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("deltas = %#v, want %#v", got, want)
	}
}

func BenchmarkOpenAIToAnthropicStream(b *testing.B) {
	for _, tc := range []struct{ name, delta string }{
		{"Text", `{"content":"你好"}`},
		{"Tool", `{"tool_calls":[{"index":0,"function":{"arguments":"x"}}]}`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			const start = `data: {"id":"chunk","model":"test","choices":[{"delta":{"role":"assistant"}}]}` + "\n\n"
			const end = `data: {"choices":[],"usage":{"prompt_tokens":40,"completion_tokens":128}}` + "\n\ndata: [DONE]\n\n"
			delta := `data: {"choices":[{"delta":` + tc.delta + `}]}` + "\n\n"
			body := start + strings.Repeat(delta, 128) + end
			w := &quotaFailWriter{header: make(http.Header)}
			b.ReportAllocs()
			for b.Loop() {
				st, err := streamOpenAIToAnthropic(w, &http.Response{Body: io.NopCloser(strings.NewReader(body))})
				if err != nil || !st.usageComplete || st.prompt != 40 || st.completion != 128 {
					b.Fatalf("stats=%+v err=%v", st, err)
				}
			}
		})
	}
}
