package app

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func BenchmarkFirstTokenFrame(b *testing.B) {
	const frame = "data: {\"choices\":[{\"delta\":{\"content\":\"hello\"}}]}\n\n"
	for _, tc := range []struct {
		name  string
		frame string
		step  int
	}{
		{"Chat", frame, len(frame)},
		{"Fragmented", frame, 1},
		{"Batched", strings.Repeat(frame, 128), len(frame) * 128},
	} {
		b.Run(tc.name, func(b *testing.B) {
			data := []byte(tc.frame)
			sink := &quotaFailWriter{header: make(http.Header)}
			b.ReportAllocs()
			for b.Loop() {
				var tracker firstTokenTracker
				w := newFirstTokenWriter(sink, &tracker)
				for off := 0; off < len(data); off += tc.step {
					if _, err := w.Write(data[off:min(off+tc.step, len(data))]); err != nil {
						b.Fatal(err)
					}
				}
				if tracker.at.IsZero() {
					b.Fatal("missing first token")
				}
			}
		})
	}
}

type firstOutputSink struct {
	quotaFailWriter
	tracker *firstTokenTracker
	flushed time.Time
}

func (s *firstOutputSink) Flush() {
	if s.flushed.IsZero() && !s.tracker.at.IsZero() {
		s.flushed = time.Now()
	}
}

func BenchmarkResponsesFirstOutput(b *testing.B) {
	const body = `data: {"model":"test","choices":[{"delta":{"role":"assistant"}}]}` + "\n\n" + `data: {"choices":[{"delta":{"content":"hello"}}]}` + "\n\n"
	var total time.Duration
	for b.Loop() {
		tracker := &firstTokenTracker{}
		sink := &firstOutputSink{quotaFailWriter: quotaFailWriter{header: make(http.Header)}, tracker: tracker}
		w := newStreamCaptureWriter(newFirstTokenWriter(sink, tracker), false)
		resp := &http.Response{Body: io.NopCloser(strings.NewReader(body))}
		tracker.started = time.Now()
		_, err := streamChatCompletionsToResponses(w, resp, "resp_test", responsesEcho{})
		if err != nil || sink.flushed.IsZero() {
			b.Fatalf("first output missing: %v", err)
		}
		total += sink.flushed.Sub(tracker.started)
	}
	b.ReportMetric(float64(total.Nanoseconds())/float64(b.N), "ns/first-flush")
}

func BenchmarkResponsesHTTPFirstText(b *testing.B) {
	for _, tc := range []struct{ name, body string }{
		{"Chat", `data: {"model":"test","choices":[{"delta":{"role":"assistant"}}]}` + "\n\n" + `data: {"choices":[{"delta":{"content":"hello"}}]}` + "\n\n"},
		{"Anthropic", `data: {"type":"message_start","message":{"model":"test"}}` + "\n\n" + `data: {"type":"content_block_start","index":0,"content_block":{"type":"text"}}` + "\n\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"hello"}}` + "\n\n"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			ack := make(chan struct{}, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				tracker := &firstTokenTracker{started: time.Now()}
				sink := newStreamCaptureWriter(newFirstTokenWriter(w, tracker), false)
				tail := firstTokenReadFunc(func([]byte) (int, error) {
					select {
					case <-ack:
						return 0, io.EOF
					case <-r.Context().Done():
						return 0, r.Context().Err()
					}
				})
				body := io.NopCloser(io.MultiReader(strings.NewReader(tc.body), tail))
				_, err := streamChatCompletionsToResponses(sink, &http.Response{Body: body}, "resp_test", responsesEcho{})
				if err != nil {
					b.Error(err)
				}
			}))
			defer server.Close()
			client := server.Client()
			client.Timeout = 5 * time.Second
			var total time.Duration
			for b.Loop() {
				start := time.Now()
				resp, err := client.Get(server.URL)
				if err != nil {
					b.Fatal(err)
				}
				scanner := bufio.NewScanner(resp.Body)
				seen := false
				for scanner.Scan() {
					if strings.Contains(scanner.Text(), `"delta":"hello"`) {
						total += time.Since(start)
						seen = true
						ack <- struct{}{}
						break
					}
				}
				_, err = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if !seen || err != nil {
					b.Fatalf("text=%t drain=%v scan=%v", seen, err, scanner.Err())
				}
			}
			b.ReportMetric(float64(total.Nanoseconds())/float64(b.N), "ns/client-first-text")
		})
	}
}

func BenchmarkResponsesStreamTokens(b *testing.B) {
	for _, tc := range []struct{ name, start, delta, end string }{
		{"Chat", "", `data: {"id":"chunk","model":"test","choices":[{"delta":{"content":"hello"},"finish_reason":null}],"usage":null}`, `data: {"choices":[],"usage":{"prompt_tokens":40,"completion_tokens":128}}`},
		{"Anthropic", "data: {\"type\":\"message_start\",\"message\":{\"model\":\"test\",\"usage\":{\"input_tokens\":40}}}\n\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n", `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"hello"}}`, `data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":128}}`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			body := tc.start + strings.Repeat(tc.delta+"\n\n", 128) + tc.end + "\n\n"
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
