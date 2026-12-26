package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestResponsesPreparedPayload(t *testing.T) {
	for _, tc := range []struct {
		name, body               string
		header, lite, nativeOnly bool
	}{
		{"Plain", ` {"Model":"m","input":"hello","metadata":{"count":9007199254740993}} `, false, false, false},
		{"Header", `{"model":"m","input":"hello","tools":[{"type":"namespace","name":"shell"}]}`, true, true, false},
		{"Metadata", `{"model":"m","client_metadata":{"ws_request_header_x_openai_internal_codex_responses_lit\u0065":" TRUE "},"input":[{"role":"user","content":"hello"}]}`, false, true, false},
		{"Normalized", `{"model":"m","parallel_tool_calls":false,"reasoning":{"context":"all_turns"},"input":"hello","tools":[]}`, true, true, false},
		{"NullInput", `{"model":"m","input":null}`, false, false, true},
		{"Overflow", `{"model":"m","input":"hello","extra":1e999}`, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(tc.body)
			normalized, payload, err := prepareResponsesPayload(body, tc.header)
			if err != nil {
				t.Fatal(err)
			}
			want := []byte(tc.body)
			if tc.lite {
				want, _, err = normalizeResponsesLite(want)
				if err != nil {
					t.Fatal(err)
				}
			}
			chat, echo, err := responsesPayloadToChatCompletions(payload)
			wantChat, wantEcho, wantErr := responsesRequestToChatCompletions(want)
			if !bytes.Equal(normalized, want) || (err != nil) != tc.nativeOnly || (wantErr != nil) != tc.nativeOnly || !bytes.Equal(chat, wantChat) || !reflect.DeepEqual(echo, wantEcho) {
				t.Fatalf("native=%s chat=%s err=%v, want native=%s chat=%s err=%v", normalized, chat, err, want, wantChat, wantErr)
			}
		})
	}
	if _, _, err := prepareResponsesPayload([]byte(`{"model":"m","input":"hello","extra":1e999}`), true); err == nil {
		t.Fatal("invalid Lite payload was not rejected")
	}
}

func TestResponsesProviderEscapedReasoningKey(t *testing.T) {
	body := []byte(`{"messages":[{"content":"answer","reasoning\u005fcontent":"think"}]}`)
	if got := responsesRequestForProvider(body, "openai"); string(got) != `{"messages":[{"content":"answer"}]}` {
		t.Fatalf("reasoning not stripped: %s", got)
	}
	if got := responsesRequestForProvider(body, "deepseek"); !bytes.Equal(got, body) {
		t.Fatalf("reasoning not preserved: %s", got)
	}
}

func TestResponsesToolDeltaEncoding(t *testing.T) {
	var stream responsesStream
	for i, tc := range []struct{ id, delta string }{{"first", "\"\\\n<\u2028🚀"}, {"second", ""}, {"third", "last"}} {
		stream.emitToolDelta(tc.id, i, tc.delta, func(name string, value any) {
			const kind = "response.function_call_arguments.delta"
			want, _ := json.Marshal(map[string]any{"type": kind, "item_id": tc.id, "output_index": i, "delta": tc.delta})
			got, err := json.Marshal(value)
			if err != nil || name != kind || !bytes.Equal(got, want) {
				t.Fatalf("name=%s delta=%s err=%v, want %s", name, got, err, want)
			}
		})
	}
}

func BenchmarkResponsesRequestPreparation(b *testing.B) {
	turn := `{"type":"message","role":"user","content":"` + strings.Repeat("hello world ", 80) + `"}`
	history := `"input":[` + strings.Repeat(turn+",", 63) + turn + `]`
	for _, tc := range []struct {
		name, fields string
		chat         bool
	}{
		{"ShortChat", `"input":"hello"`, true},
		{"LongNative", history, false},
		{"LongChat", history, true},
		{"LongLite", history + `,"client_metadata":{"ws_request_header_x_openai_internal_codex_responses_lite":"true"},"tools":[{"type":"namespace","name":"shell"}]`, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			body := []byte(`{"model":"test","stream":true,` + tc.fields + `}`)
			b.ReportAllocs()
			for b.Loop() {
				_, payload, err := prepareResponsesPayload(body, false)
				if err != nil {
					b.Fatal(err)
				}
				converted, echo, err := responsesPayloadToChatCompletions(payload)
				if tc.chat {
					converted = responsesRequestForProvider(converted, "openai")
				}
				if err != nil || echo.model != "test" || len(converted) == 0 {
					b.Fatalf("conversion failed: %v", err)
				}
			}
		})
	}
}

func BenchmarkResponsesStreamDeltas(b *testing.B) {
	for _, tc := range []struct{ name, start, delta, end string }{
		{"ChatTool", `{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","function":{"name":"lookup"}}]}}]}`, `{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"hello"}}]}}]}`, `{"choices":[],"usage":{"prompt_tokens":40,"completion_tokens":128}}`},
		{"AnthropicTool", `{"type":"message_start","message":{"model":"test","usage":{"input_tokens":40}}}` + "\n\ndata: " + `{"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"call_1","name":"lookup"}}`, `{"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"hello"}}`, `{"type":"message_delta","usage":{"output_tokens":128}}`},
		{"CommandCode", `{"type":"reasoning-start"}`, `{"type":"text-delta","text":"hello"}`, `{"type":"finish","totalUsage":{"inputTokens":40,"outputTokens":128}}`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			body := "data: " + tc.start + "\n\n" + strings.Repeat("data: "+tc.delta+"\n\n", 128) + "data: " + tc.end + "\n\n"
			sink := &quotaFailWriter{header: make(http.Header)}
			b.ReportAllocs()
			for b.Loop() {
				resp := &http.Response{Body: io.NopCloser(strings.NewReader(body))}
				st, err := streamChatCompletionsToResponses(sink, resp, "resp_test", responsesEcho{})
				if err != nil || !st.usageComplete || st.prompt != 40 || st.completion != 128 {
					b.Fatalf("stats=%+v err=%v", st, err)
				}
			}
		})
	}
}
