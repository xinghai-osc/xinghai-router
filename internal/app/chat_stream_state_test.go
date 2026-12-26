package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func observeChatStreamOriginal(s *chatStreamState, data []byte) {
	var chunk struct {
		ID      string `json:"id"`
		Model   string `json:"model"`
		Choices []struct {
			FinishReason *string `json:"finish_reason"`
		} `json:"choices"`
	}
	if json.Unmarshal(data, &chunk) == nil {
		s.validChunk = true
		if chunk.ID != "" {
			s.id = chunk.ID
		}
		if chunk.Model != "" {
			s.model = chunk.Model
		}
		if len(chunk.Choices) > 0 && chunk.Choices[0].FinishReason != nil {
			s.finished = true
		}
	}
}

func TestChatStreamState(t *testing.T) {
	const delta = `{"id":"a","model":"b","choices":[{"delta":{"content":"hello"},"finish_reason":null}]}`
	for name, frames := range map[string][]string{
		"invalid": {
			``, `[DONE]`, `[]`, `{"id":"ignore",`, `{"model":false}`, `{"choices":[{"finish_reason":1}]}`,
			`null`, delta, `{"id":"bad","choices":{}}`, `{"id":"bad","id":2,"id":"also bad"}`,
		},
		"metadata": {
			delta, strings.Replace(delta, "hello", "", 1), `{"id":"new","model":"other"}`, delta,
			strings.Replace(delta, `"a"`, `"c"`, 1), strings.Replace(delta, `"b"`, `"d"`, 1),
			`{"id":null,"model":""}`, `{"ID":"\u4e2d\"\\","m\u006fdel":"🚀"}`,
			`{"id":"one","id":"two","MODEL":"three","model":null}`, `{"choices":[]}`,
		},
		"specialText": {
			strings.Replace(delta, "hello", `\"finish_reason\":\"stop\"\\`, 1),
			strings.Replace(delta, "hello", `中文\n\t\ud800\u0000`, 1),
			strings.Replace(delta, "hello", `bad\x`, 1), strings.Replace(delta, "hello", "\xff", 1),
			`{"id":"a","choices":[{"delta":{"reasoning_content": "thinking"}}]}`,
			`{"id":"a","choices":[{"delta":{"reasoning_content": "\\\""}}]}`,
		},
		"injectedFields": {
			delta, strings.Replace(delta, "hello", `a"}}],"id":"changed","choices":[{"delta":{"content":"b`, 1),
			delta, strings.Replace(delta, "hello", `x"}}],"choices":[{"finish_reason":"stop"},{"delta":{"content":"y`, 1),
		},
		"changedSuffix": {
			delta, strings.Replace(delta, `"finish_reason":null`, `"finish_reason":"stop"`, 1),
			`{"choices":[{"delta":{"content":"token"}}],"model":"m1"}`,
			`{"choices":[{"delta":{"content":"token"}}],"model":"m2"}`,
		},
		"finish": {
			delta, `{"choices":[{}, {"finish_reason":"stop"}]}`,
			`{"choices":[{"finish_reason":"stop","finish_reason":null}]}`,
			`{"choices":[{"finish_reason":"stop"}],"choices":[]}`,
			`{"choices":[{"fini\u0073h_reason":""}]}`, `{"id":"after","model":"updated"}`, delta,
		},
	} {
		t.Run(name, func(t *testing.T) {
			var got, want chatStreamState
			var buf []byte
			for i, frame := range frames {
				buf = append(buf[:0], frame...)
				observeChatStreamOriginal(&want, buf)
				got.observe(buf)
				clear(buf)
				if got.id != want.id || got.model != want.model || got.validChunk != want.validChunk || got.finished != want.finished {
					t.Fatalf("frame %d %q: got %+v, want %+v", i, frame, got, want)
				}
			}
		})
	}
}

func TestChatStreamStateDeltaCache(t *testing.T) {
	const start = `{"choices":[{"delta":{"content": `
	const end = `},"finish_reason":null}]}`
	var state chatStreamState
	frame := []byte(start + `"a\"b\\"` + end)
	state.observe(frame)
	clear(frame)
	if !state.matchesDelta([]byte(start + `"\n🚀"` + end)) {
		t.Fatal("expected a match after reusing the input buffer")
	}
	for _, value := range []string{`"bad\x"`, `"x","more":"y"`, `{}`, `null`, `"`, ``} {
		if state.matchesDelta([]byte(start + value + end)) {
			t.Fatalf("matched non-string delta %q", value)
		}
	}
	state.observe([]byte(start + `"x"` + end + strings.Repeat(" ", 4096)))
	if len(state.prefix) != 0 {
		t.Fatal("oversized frame must not keep a template active")
	}
}

func TestChatStreamUsageAcrossTemplateChanges(t *testing.T) {
	const delta = `{"id":"a","choices":[{"delta":{"content":"hello"},"finish_reason":null}],"usage":null}`
	const withUsage = `{"id":"a","choices":[{"delta":{"content":"hello"},"finish_reason":null}],"usage":{"prompt_tokens":10,"completion_tokens":3}}`
	for _, end := range []string{
		`{"id":42,"usage":{"prompt_tokens":21,"completion_tokens":7}}`,
		`{"id":"a","choices":[{"delta":{"content":"hello"},"finish_reason":null}],"usage":null,"totalUsage":{"inputTokens":21,"outputTokens":7}}`,
		`{"choices":[],"\u0075sage":{"prompt_tokens":21,"completion_tokens":7}}`,
		strings.Replace(delta, "hello", `a"},"finish_reason":null}],"totalUsage":{"inputTokens":21,"outputTokens":7},"other":[{"delta":{"content":"b`, 1),
	} {
		var body strings.Builder
		for _, frame := range []string{delta, strings.Replace(delta, "hello", `\u4e2d\"usage\"`, 1), withUsage, strings.Replace(withUsage, "hello", "second", 1), delta, end} {
			fmt.Fprintf(&body, "data: %s\n\n", frame)
		}
		st, err := (&Service{}).streamResponse(httptest.NewRecorder(), &http.Response{Body: io.NopCloser(strings.NewReader(body.String()))})
		if err != nil || !st.usageComplete || st.prompt != 21 || st.completion != 7 {
			t.Fatalf("terminal usage lost for %s: %+v, %v", end, st, err)
		}
	}
}

func TestChatStreamUsageMarkerOutsideText(t *testing.T) {
	var state chatStreamState
	state.observe([]byte(`{"choices":[{"delta":{"content":"\u661f usage"}}],"usage":null}`))
	if state.mayHaveUsage {
		t.Fatal("escaped output text forced usage decoding")
	}
	for _, frame := range []string{
		`{"usage":{"input_tokens":1},"choices":[{"delta":{"content":"x"}}]}`,
		`{"choices":[{"delta":{"content":"\u661f"}}],"usage":null,"usageMetadata":{"promptTokenCount":1}}`,
		`{"choices":[{"delta":{"reasoning_content":"x"}}],"\u0075sage":{"output_tokens":1}}`,
	} {
		state.observe([]byte(frame))
		if !state.mayHaveUsage {
			t.Fatalf("missed usage in %s", frame)
		}
	}
}

func BenchmarkChatStreamState(b *testing.B) {
	for _, name := range []string{"ChangingText", "ChangingID"} {
		var frames [128][]byte
		for i := range frames {
			id := 1
			if name == "ChangingID" {
				id = i
			}
			frames[i] = fmt.Appendf(nil, `{"id":"chatcmpl-%d","object":"chat.completion.chunk","model":"test","choices":[{"index":0,"delta":{"content":"token %d"},"finish_reason":null}],"usage":null}`, id, i)
		}
		for _, tc := range []struct {
			name    string
			observe func(*chatStreamState, []byte)
		}{
			{"Original", observeChatStreamOriginal},
			{"Cached", (*chatStreamState).observe},
		} {
			b.Run(name+"/"+tc.name, func(b *testing.B) {
				var state chatStreamState
				b.ReportAllocs()
				for b.Loop() {
					state = chatStreamState{}
					for _, frame := range frames {
						tc.observe(&state, frame)
					}
				}
			})
		}
	}
}
