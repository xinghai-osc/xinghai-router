package app

import (
	"encoding/json"
	"testing"
)

func TestRewriteOpenAIBodyDropsDisabledReasoningEffort(t *testing.T) {
	for _, effort := range []string{"none", "None", " OFF "} {
		body := []byte(`{"model":"m","messages":[{"role":"user","content":"hi"}],"reasoning_effort":"` + effort + `"}`)
		got := rewriteOpenAIBody(body, "", "m", false)
		var payload map[string]any
		if err := json.Unmarshal(got, &payload); err != nil {
			t.Fatalf("rewritten body is invalid JSON: %v", err)
		}
		if _, ok := payload["reasoning_effort"]; ok {
			t.Fatalf("reasoning_effort %q was not dropped: %#v", effort, payload)
		}
		if payload["messages"] == nil || payload["model"] != "m" {
			t.Fatalf("other fields were not preserved: %#v", payload)
		}
	}

	for _, effort := range []string{"low", "medium", "high", "xhigh", "max", "minimal"} {
		body := []byte(`{"model":"m","messages":[],"reasoning_effort":"` + effort + `"}`)
		if got := rewriteOpenAIBody(body, "", "m", false); string(got) != string(body) {
			t.Fatalf("supported reasoning_effort %q must pass through unchanged: %s", effort, got)
		}
	}
}

func TestRewriteResponsesBodyDropsDisabledReasoningEffort(t *testing.T) {
	body := []byte(`{"model":"m","input":"hello","reasoning":{"effort":"none","summary":"auto"}}`)
	got := rewriteResponsesBody(body, "", "m")
	var payload map[string]any
	if err := json.Unmarshal(got, &payload); err != nil {
		t.Fatalf("rewritten body is invalid JSON: %v", err)
	}
	reasoning, _ := payload["reasoning"].(map[string]any)
	if reasoning == nil {
		t.Fatalf("reasoning object was dropped: %#v", payload)
	}
	if _, ok := reasoning["effort"]; ok {
		t.Fatalf("disabled reasoning effort was not dropped: %#v", reasoning)
	}
	if reasoning["summary"] != "auto" {
		t.Fatalf("reasoning.summary was not preserved: %#v", reasoning)
	}

	supported := []byte(`{"model":"m","input":"hello","reasoning":{"effort":"high"}}`)
	if got := rewriteResponsesBody(supported, "", "m"); string(got) != string(supported) {
		t.Fatalf("supported reasoning effort must pass through unchanged: %s", got)
	}
}

func TestResponsesChatConversionDropsDisabledReasoningEffort(t *testing.T) {
	body, _, err := responsesPayloadToChatCompletions(map[string]any{
		"model":     "m",
		"input":     "hello",
		"reasoning": map[string]any{"effort": "none"},
	})
	if err != nil {
		t.Fatalf("conversion failed: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("converted body is invalid JSON: %v", err)
	}
	if _, ok := payload["reasoning_effort"]; ok {
		t.Fatalf("disabled reasoning effort reached the Chat Completions body: %#v", payload)
	}

	kept, _, err := responsesPayloadToChatCompletions(map[string]any{
		"model":     "m",
		"input":     "hello",
		"reasoning": map[string]any{"effort": "high"},
	})
	if err != nil {
		t.Fatalf("conversion failed: %v", err)
	}
	if err := json.Unmarshal(kept, &payload); err != nil {
		t.Fatalf("converted body is invalid JSON: %v", err)
	}
	if payload["reasoning_effort"] != "high" {
		t.Fatalf("supported reasoning effort was dropped: %#v", payload)
	}
}
