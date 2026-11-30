package app

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

type anthropicRequest struct {
	Model       string             `json:"model"`
	System      json.RawMessage    `json:"system"`
	Messages    []anthropicMessage `json:"messages"`
	MaxTokens   int                `json:"max_tokens"`
	Stream      bool               `json:"stream"`
	Temperature *float64           `json:"temperature,omitempty"`
	TopP        *float64           `json:"top_p,omitempty"`
	Stop        json.RawMessage    `json:"stop_sequences"`
	Tools       []anthropicTool    `json:"tools"`
	ToolChoice  map[string]any     `json:"tool_choice"`
}

type anthropicMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type anthropicTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	InputSchema map[string]any `json:"input_schema"`
}

func (s *Service) anthropicMessages(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	if strings.TrimSpace(r.Header.Get("Anthropic-Version")) == "" {
		s.logReject(r.Context(), "", http.StatusBadRequest, "invalid_request", started)
		writeError(w, http.StatusBadRequest, "invalid_request", "anthropic-version header is required")
		return
	}
	rawBody, err := s.readGatewayBody(w, r)
	if err != nil {
		s.rejectRequestBody(w, r, err, started)
		return
	}
	var in anthropicRequest
	if json.Unmarshal(rawBody, &in) != nil {
		s.logReject(r.Context(), "", http.StatusBadRequest, "invalid_request", started)
		writeError(w, http.StatusBadRequest, "invalid_request", "model, messages, and max_tokens are required")
		return
	}
	var rawPayload map[string]any
	if json.Unmarshal(rawBody, &rawPayload) != nil {
		rawPayload = nil
	}
	for key := range rawPayload {
		switch key {
		case "model", "system", "messages", "max_tokens", "stream", "temperature", "top_p", "stop_sequences", "tools", "tool_choice":
			delete(rawPayload, key)
		}
	}
	in.Model = strings.TrimSpace(in.Model)
	if !validModelName(in.Model) || !validGatewayMaxTokens(in.MaxTokens) || len(in.Messages) == 0 {
		s.logReject(r.Context(), in.Model, http.StatusBadRequest, "invalid_request", started)
		writeError(w, http.StatusBadRequest, "invalid_request", "model must be 1-200 characters; messages and max_tokens (1-200000) are required")
		return
	}
	body, err := anthropicToOpenAIWithExtras(in, rawPayload)
	if err != nil {
		s.logReject(r.Context(), in.Model, http.StatusBadRequest, "invalid_request", started)
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	key := r.Context().Value(contextKey{}).(keyContext)
	allowed, policyCtx := s.enforceContentPolicy(r.Context(), key, in.Model, "/v1/messages", rawBody)
	if !allowed {
		s.logReject(policyCtx, in.Model, http.StatusBadRequest, "content_policy_violation", started)
		writeError(w, http.StatusBadRequest, "content_policy_violation", "request content violates the content policy")
		return
	}
	r = r.WithContext(policyCtx)
	s.proxyChatCompletions(w, r, body, in.Model, in.Stream, in.MaxTokens, openAIToAnthropic, streamOpenAIToAnthropic, nil, nil, nil, nil)
}

func anthropicToOpenAI(in anthropicRequest) ([]byte, error) {
	return anthropicToOpenAIWithExtras(in, nil)
}

// anthropicToOpenAIWithExtras keeps fields that are not part of the gateway's
// typed Anthropic surface. They may be provider-specific parameters and must
// not disappear while translating the request to OpenAI shape.
func anthropicToOpenAIWithExtras(in anthropicRequest, extras map[string]any) ([]byte, error) {
	payload := make(map[string]any, len(extras)+8)
	for key, value := range extras {
		payload[key] = value
	}
	payload["model"] = in.Model
	payload["max_tokens"] = in.MaxTokens
	payload["stream"] = in.Stream
	messages := make([]any, 0, len(in.Messages)+1)
	if len(in.System) > 0 && string(in.System) != "null" {
		content, err := anthropicContentToOpenAI(in.System)
		if err != nil {
			return nil, fmt.Errorf("invalid system content")
		}
		messages = append(messages, map[string]any{"role": "system", "content": content})
	}
	for _, message := range in.Messages {
		converted, err := convertAnthropicMessage(message)
		if err != nil {
			return nil, err
		}
		messages = append(messages, converted...)
	}
	payload["messages"] = messages
	if in.Temperature != nil {
		payload["temperature"] = *in.Temperature
	}
	if in.TopP != nil {
		payload["top_p"] = *in.TopP
	}
	if len(in.Stop) > 0 && string(in.Stop) != "null" {
		var stop any
		if json.Unmarshal(in.Stop, &stop) == nil {
			payload["stop"] = stop
		}
	}
	if len(in.Tools) > 0 {
		tools := make([]any, 0, len(in.Tools))
		for _, tool := range in.Tools {
			tools = append(tools, map[string]any{"type": "function", "function": map[string]any{"name": tool.Name, "description": tool.Description, "parameters": tool.InputSchema}})
		}
		payload["tools"] = tools
	}
	if kind, _ := in.ToolChoice["type"].(string); kind != "" {
		switch kind {
		case "auto":
			payload["tool_choice"] = "auto"
		case "any":
			payload["tool_choice"] = "required"
		case "tool":
			payload["tool_choice"] = map[string]any{"type": "function", "function": map[string]any{"name": in.ToolChoice["name"]}}
		}
	}
	return json.Marshal(payload)
}

func convertAnthropicMessage(message anthropicMessage) ([]any, error) {
	var text string
	if json.Unmarshal(message.Content, &text) == nil {
		return []any{map[string]any{"role": message.Role, "content": text}}, nil
	}
	var blocks []map[string]any
	if json.Unmarshal(message.Content, &blocks) != nil {
		return nil, fmt.Errorf("invalid message content")
	}
	content := []any{}
	toolCalls := []any{}
	toolResults := []any{}
	for _, block := range blocks {
		switch block["type"] {
		case "text":
			content = append(content, map[string]any{"type": "text", "text": block["text"]})
		case "image":
			source, _ := block["source"].(map[string]any)
			media, _ := source["media_type"].(string)
			data, _ := source["data"].(string)
			content = append(content, map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:" + media + ";base64," + data}})
		case "tool_use":
			args, _ := json.Marshal(block["input"])
			toolCalls = append(toolCalls, map[string]any{"id": block["id"], "type": "function", "function": map[string]any{"name": block["name"], "arguments": string(args)}})
		case "tool_result":
			value := block["content"]
			if value == nil {
				value = ""
			}
			toolResults = append(toolResults, map[string]any{"role": "tool", "tool_call_id": block["tool_use_id"], "content": value})
		}
	}
	result := toolResults
	if len(content) > 0 || len(toolCalls) > 0 {
		entry := map[string]any{"role": message.Role, "content": content}
		if len(toolCalls) > 0 {
			entry["tool_calls"] = toolCalls
		}
		result = append(result, entry)
	}
	return result, nil
}

func anthropicContentToOpenAI(raw json.RawMessage) (any, error) {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text, nil
	}
	var blocks []map[string]any
	if json.Unmarshal(raw, &blocks) != nil {
		return nil, fmt.Errorf("invalid content")
	}
	parts := []any{}
	for _, block := range blocks {
		if block["type"] == "text" {
			parts = append(parts, map[string]any{"type": "text", "text": block["text"]})
		}
	}
	return parts, nil
}

func openAIMessageText(content any) string {
	if text, ok := content.(string); ok {
		return text
	}
	parts, ok := content.([]any)
	if !ok {
		return ""
	}
	var b strings.Builder
	for _, partValue := range parts {
		part, _ := partValue.(map[string]any)
		if part["type"] == "text" {
			text, _ := part["text"].(string)
			b.WriteString(text)
		}
	}
	return b.String()
}

func openAIToAnthropic(body []byte) ([]byte, error) {
	var probe map[string]json.RawMessage
	if json.Unmarshal(body, &probe) == nil {
		var kind string
		if json.Unmarshal(probe["type"], &kind) == nil && kind == "message" {
			// The upstream already answered in Anthropic shape (e.g. a relay behind a
			// channel marked as OpenAI); pass it through untouched.
			return body, nil
		}
	}
	var response struct {
		ID      string `json:"id"`
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content   any `json:"content"`
				ToolCalls []struct {
					ID       string `json:"id"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
			Finish string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			Input                int `json:"prompt_tokens"`
			Output               int `json:"completion_tokens"`
			CacheReadInputTokens int `json:"cache_read_input_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(body, &response) != nil || len(response.Choices) == 0 {
		return nil, fmt.Errorf("invalid upstream response")
	}
	content := []any{}
	if text := openAIMessageText(response.Choices[0].Message.Content); text != "" {
		content = append(content, map[string]any{"type": "text", "text": text})
	}
	for _, call := range response.Choices[0].Message.ToolCalls {
		var input any = map[string]any{}
		_ = json.Unmarshal([]byte(call.Function.Arguments), &input)
		content = append(content, map[string]any{"type": "tool_use", "id": call.ID, "name": call.Function.Name, "input": input})
	}
	stop := map[string]string{"stop": "end_turn", "length": "max_tokens", "tool_calls": "tool_use"}[response.Choices[0].Finish]
	if stop == "" {
		stop = "end_turn"
	}
	usage := usageFactsAnthropicUsage(parseUsageFactsForFormat(body, "openai"))
	return json.Marshal(map[string]any{"id": response.ID, "type": "message", "role": "assistant", "model": response.Model, "content": content, "stop_reason": stop, "stop_sequence": nil, "usage": usage})
}

type anthropicBlockDelta struct {
	Type  string `json:"type"`
	Index int    `json:"index"`
	Delta struct {
		Type        string `json:"type"`
		Text        string `json:"text,omitempty"`
		PartialJSON string `json:"partial_json,omitempty"`
	} `json:"delta"`
}

func streamOpenAIToAnthropic(w http.ResponseWriter, resp *http.Response) (streamStats, error) {
	var st streamStats
	flusher, ok := w.(http.Flusher)
	if !ok {
		return st, fmt.Errorf("streaming unsupported")
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	var frame bytes.Buffer
	encoder := json.NewEncoder(&frame)
	var writeErr error
	flushFrame := func() {
		if _, writeErr = frame.WriteTo(w); writeErr == nil {
			flusher.Flush()
		}
	}
	writeEvent := func(name string, value any) {
		if writeErr != nil {
			return
		}
		frame.WriteString("event: ")
		frame.WriteString(name)
		frame.WriteString("\ndata: ")
		if writeErr = encoder.Encode(value); writeErr != nil {
			return
		}
		frame.WriteByte('\n')
		flushFrame()
	}
	blockDelta := anthropicBlockDelta{Type: "content_block_delta"}
	writeDelta := func(index int, kind, text, partialJSON string) {
		blockDelta.Index = index
		blockDelta.Delta.Type = kind
		blockDelta.Delta.Text = text
		blockDelta.Delta.PartialJSON = partialJSON
		writeEvent(blockDelta.Type, &blockDelta)
	}
	started := false
	nextBlock := 0
	textBlock := -1
	textStopped := false
	toolBlocks := map[int]int{}
	toolOrder := []int{}
	stopReason := "end_turn"
	var outputTokens int
	var inputTokens int
	decided, passthrough := false, false
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 4096), maxSSEEventSize)
	for writeErr == nil && scanner.Scan() {
		line := scanner.Bytes()
		payload, isData := bytes.CutPrefix(line, []byte("data:"))
		data := bytes.TrimSpace(payload)
		if passthrough {
			if isData {
				parseSSEUsage(data, &st)
			}
			frame.Write(line)
			frame.WriteByte('\n')
			flushFrame()
			continue
		}
		if !isData {
			continue
		}
		if bytes.Equal(data, []byte("[DONE]")) {
			break
		}
		if !decided {
			var probe map[string]any
			if json.Unmarshal(data, &probe) == nil {
				decided = true
				if kind, _ := probe["type"].(string); kind != "" {
					// The upstream is streaming Anthropic events although the
					// channel is marked as OpenAI; forward the stream verbatim.
					passthrough = true
					frame.WriteString("data: ")
					frame.Write(data)
					frame.WriteString("\n\n")
					parseSSEUsage(data, &st)
					flushFrame()
					continue
				}
			}
		}
		parseSSEUsage(data, &st)
		var chunk struct {
			ID, Model string
			Choices   []struct {
				Delta struct {
					Content   string `json:"content"`
					ToolCalls []struct {
						Index    int                              `json:"index"`
						ID       string                           `json:"id"`
						Function struct{ Name, Arguments string } `json:"function"`
					} `json:"tool_calls"`
				} `json:"delta"`
				Finish string `json:"finish_reason"`
			} `json:"choices"`
			Usage struct {
				Input  int `json:"prompt_tokens"`
				Output int `json:"completion_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(data, &chunk) != nil {
			continue
		}
		if chunk.Usage.Input > 0 {
			inputTokens = chunk.Usage.Input
		}
		if chunk.Usage.Output > 0 {
			outputTokens = chunk.Usage.Output
		}
		if !started {
			writeEvent("message_start", map[string]any{"type": "message_start", "message": map[string]any{"id": chunk.ID, "type": "message", "role": "assistant", "model": chunk.Model, "content": []any{}, "stop_reason": nil, "stop_sequence": nil, "usage": map[string]int{"input_tokens": inputTokens, "output_tokens": 0}}})
			started = true
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		choice := chunk.Choices[0]
		if choice.Delta.Content != "" {
			if textBlock < 0 {
				textBlock = nextBlock
				nextBlock++
				writeEvent("content_block_start", map[string]any{"type": "content_block_start", "index": textBlock, "content_block": map[string]any{"type": "text", "text": ""}})
			}
			writeDelta(textBlock, "text_delta", choice.Delta.Content, "")
		}
		for _, call := range choice.Delta.ToolCalls {
			block, exists := toolBlocks[call.Index]
			if !exists {
				if textBlock >= 0 && !textStopped {
					writeEvent("content_block_stop", map[string]any{"type": "content_block_stop", "index": textBlock})
					textStopped = true
				}
				block = nextBlock
				nextBlock++
				toolBlocks[call.Index] = block
				toolOrder = append(toolOrder, call.Index)
				writeEvent("content_block_start", map[string]any{"type": "content_block_start", "index": block, "content_block": map[string]any{"type": "tool_use", "id": call.ID, "name": call.Function.Name, "input": map[string]any{}}})
			}
			if call.Function.Arguments != "" {
				writeDelta(block, "input_json_delta", "", call.Function.Arguments)
			}
		}
		if choice.Finish != "" {
			if mapped := map[string]string{"stop": "end_turn", "length": "max_tokens", "tool_calls": "tool_use"}[choice.Finish]; mapped != "" {
				stopReason = mapped
			}
		}
	}
	if !passthrough && writeErr == nil {
		if textBlock >= 0 && !textStopped {
			writeEvent("content_block_stop", map[string]any{"type": "content_block_stop", "index": textBlock})
		}
		for _, index := range toolOrder {
			writeEvent("content_block_stop", map[string]any{"type": "content_block_stop", "index": toolBlocks[index]})
		}
		writeEvent("message_delta", map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": stopReason, "stop_sequence": nil}, "usage": map[string]int{"output_tokens": outputTokens}})
		writeEvent("message_stop", map[string]string{"type": "message_stop"})
	}
	if writeErr != nil {
		return st, writeErr
	}
	return st, scanner.Err()
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func openAIRequestToAnthropic(body []byte) ([]byte, string, error) {
	var in map[string]any
	if json.Unmarshal(body, &in) != nil {
		return nil, "", fmt.Errorf("invalid OpenAI request")
	}
	out := map[string]any{}
	// Preserve provider-specific request parameters across the format bridge.
	// Known fields are rewritten below so their target representation remains
	// authoritative; all other top-level fields must survive unchanged.
	for key, value := range in {
		switch key {
		case "model", "messages", "max_tokens", "stream", "temperature", "top_p", "reasoning_effort", "stop", "tools", "tool_choice", "response_format":
			continue
		default:
			out[key] = value
		}
	}
	out["model"] = in["model"]
	out["max_tokens"] = 4096
	for _, key := range []string{"max_tokens", "stream", "temperature", "top_p", "reasoning_effort"} {
		if value, ok := in[key]; ok {
			out[key] = value
		}
	}
	if stop, ok := in["stop"]; ok {
		if value, stringValue := stop.(string); stringValue {
			out["stop_sequences"] = []string{value}
		} else {
			out["stop_sequences"] = stop
		}
	}
	if tools, ok := in["tools"].([]any); ok {
		converted := make([]any, 0, len(tools))
		for _, item := range tools {
			tool, _ := item.(map[string]any)
			function, _ := tool["function"].(map[string]any)
			converted = append(converted, map[string]any{"name": function["name"], "description": function["description"], "input_schema": function["parameters"]})
		}
		out["tools"] = converted
	}
	if choice, ok := in["tool_choice"]; ok {
		switch value := choice.(type) {
		case string:
			out["tool_choice"] = map[string]any{"type": map[string]string{"required": "any", "auto": "auto"}[value]}
		case map[string]any:
			function, _ := value["function"].(map[string]any)
			out["tool_choice"] = map[string]any{"type": "tool", "name": function["name"]}
		}
	}
	messages, ok := in["messages"].([]any)
	if !ok || len(messages) == 0 {
		return nil, "", fmt.Errorf("messages are required")
	}
	converted := []any{}
	for _, item := range messages {
		message, _ := item.(map[string]any)
		role, _ := message["role"].(string)
		if role == "system" {
			out["system"] = message["content"]
			continue
		}
		var blocks []any
		if content, isText := message["content"].(string); isText && content != "" {
			blocks = append(blocks, map[string]any{"type": "text", "text": content})
		} else if parts, isParts := message["content"].([]any); isParts {
			for _, partValue := range parts {
				part, _ := partValue.(map[string]any)
				switch part["type"] {
				case "text":
					blocks = append(blocks, map[string]any{"type": "text", "text": part["text"]})
				case "image_url":
					image, _ := part["image_url"].(map[string]any)
					urlValue, _ := image["url"].(string)
					mediaType, data, found := strings.Cut(strings.TrimPrefix(urlValue, "data:"), ";base64,")
					if found {
						blocks = append(blocks, map[string]any{"type": "image", "source": map[string]any{"type": "base64", "media_type": mediaType, "data": data}})
					}
				}
			}
		}
		if calls, ok := message["tool_calls"].([]any); ok {
			for _, callValue := range calls {
				call, _ := callValue.(map[string]any)
				function, _ := call["function"].(map[string]any)
				var input any = map[string]any{}
				if arguments, _ := function["arguments"].(string); arguments != "" {
					_ = json.Unmarshal([]byte(arguments), &input)
				}
				blocks = append(blocks, map[string]any{"type": "tool_use", "id": call["id"], "name": function["name"], "input": input})
			}
		}
		if role == "tool" {
			blocks = []any{map[string]any{"type": "tool_result", "tool_use_id": message["tool_call_id"], "content": message["content"]}}
			role = "user"
		}
		if len(blocks) == 0 {
			blocks = append(blocks, map[string]any{"type": "text", "text": ""})
		}
		entry := map[string]any{"role": role, "content": blocks}
		if len(converted) > 0 {
			previous := converted[len(converted)-1].(map[string]any)
			if previous["role"] == role {
				previous["content"] = append(previous["content"].([]any), blocks...)
				continue
			}
		}
		converted = append(converted, entry)
	}
	prefill := ""
	if format, ok := in["response_format"].(map[string]any); ok {
		formatType, _ := format["type"].(string)
		if formatType == "json_object" || formatType == "json_schema" {
			instruction := "You must respond with valid JSON only. Do not include explanations or markdown code fences."
			if formatType == "json_schema" {
				if schema, ok := format["json_schema"].(map[string]any); ok {
					if encoded, marshalErr := json.Marshal(schema["schema"]); marshalErr == nil && string(encoded) != "null" {
						instruction = "You must respond with valid JSON only, conforming to this JSON schema: " + string(encoded) + " Do not include explanations or markdown code fences."
					}
				}
			}
			switch system := out["system"].(type) {
			case string:
				out["system"] = system + "\n\n" + instruction
			case []any:
				out["system"] = append(system, map[string]any{"type": "text", "text": instruction})
			case nil:
				out["system"] = instruction
			}
			prefillBlock := map[string]any{"type": "text", "text": "{"}
			if len(converted) > 0 && converted[len(converted)-1].(map[string]any)["role"] == "assistant" {
				last := converted[len(converted)-1].(map[string]any)
				last["content"] = append(last["content"].([]any), prefillBlock)
			} else {
				converted = append(converted, map[string]any{"role": "assistant", "content": []any{prefillBlock}})
			}
			prefill = "{"
		}
	}
	out["messages"] = converted
	encoded, err := json.Marshal(out)
	return encoded, prefill, err
}

func anthropicResponseToOpenAI(body []byte, prefill string) ([]byte, error) {
	var probe map[string]json.RawMessage
	if json.Unmarshal(body, &probe) == nil {
		if _, ok := probe["choices"]; ok {
			// The upstream already answered in OpenAI shape (e.g. a relay behind a
			// channel marked as Anthropic); pass it through untouched.
			return body, nil
		}
	}
	var in struct {
		ID         string           `json:"id"`
		Model      string           `json:"model"`
		StopReason string           `json:"stop_reason"`
		Content    []map[string]any `json:"content"`
		Usage      struct {
			Input                int `json:"input_tokens"`
			Output               int `json:"output_tokens"`
			CacheReadInputTokens int `json:"cache_read_input_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(body, &in) != nil || in.ID == "" {
		return nil, fmt.Errorf("invalid Anthropic response")
	}
	text := prefill
	toolCalls := []any{}
	for _, block := range in.Content {
		switch block["type"] {
		case "text":
			value, _ := block["text"].(string)
			text += value
		case "tool_use":
			arguments, _ := json.Marshal(block["input"])
			toolCalls = append(toolCalls, map[string]any{"id": block["id"], "type": "function", "function": map[string]any{"name": block["name"], "arguments": string(arguments)}})
		}
	}
	message := map[string]any{"role": "assistant", "content": text}
	if len(toolCalls) > 0 {
		message["tool_calls"] = toolCalls
	}
	finish := map[string]string{"end_turn": "stop", "stop_sequence": "stop", "max_tokens": "length", "tool_use": "tool_calls"}[in.StopReason]
	if finish == "" {
		finish = "stop"
	}
	usage := usageFactsOpenAIUsage(parseUsageFactsForFormat(body, "anthropic"))
	return json.Marshal(map[string]any{"id": in.ID, "object": "chat.completion", "created": 0, "model": in.Model, "choices": []any{map[string]any{"index": 0, "message": message, "finish_reason": finish}}, "usage": usage})
}

func streamAnthropicToOpenAI(w http.ResponseWriter, resp *http.Response, prefill string) (streamStats, error) {
	var st streamStats
	flusher, ok := w.(http.Flusher)
	if !ok {
		return st, fmt.Errorf("streaming unsupported")
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	writeChunk := func(value any) {
		data, _ := json.Marshal(value)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}
	id, model := "", ""
	toolIndexes := map[int]int{}
	decided, passthrough := false, false
	finished := false
	writeFinish := func() {
		if finished || id == "" && model == "" {
			return
		}
		writeChunk(map[string]any{"id": id, "object": "chat.completion.chunk", "model": model, "choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"}}})
		finished = true
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 2<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if passthrough {
			fmt.Fprintln(w, line)
			flusher.Flush()
			if strings.HasPrefix(line, "data:") {
				if data := strings.TrimSpace(strings.TrimPrefix(line, "data:")); data != "" && data != "[DONE]" {
					parseSSEUsage([]byte(data), &st)
				}
			}
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		var event map[string]any
		if json.Unmarshal([]byte(data), &event) != nil {
			continue
		}
		if !decided {
			decided = true
			if _, isOpenAI := event["choices"]; isOpenAI {
				// The upstream is streaming OpenAI chunks although the channel is
				// marked as Anthropic; forward the stream verbatim.
				passthrough = true
				fmt.Fprintf(w, "data: %s\n\n", data)
				flusher.Flush()
				parseSSEUsage([]byte(data), &st)
				continue
			}
		}
		parseSSEUsage([]byte(data), &st)
		switch event["type"] {
		case "message_start":
			message, _ := event["message"].(map[string]any)
			id, _ = message["id"].(string)
			model, _ = message["model"].(string)
			writeChunk(map[string]any{"id": id, "object": "chat.completion.chunk", "model": model, "choices": []any{map[string]any{"index": 0, "delta": map[string]any{"role": "assistant"}, "finish_reason": nil}}})
			if prefill != "" {
				writeChunk(map[string]any{"id": id, "object": "chat.completion.chunk", "model": model, "choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": prefill}, "finish_reason": nil}}})
			}
		case "content_block_start":
			block, _ := event["content_block"].(map[string]any)
			if block["type"] != "tool_use" {
				continue
			}
			blockIndex := int(event["index"].(float64))
			toolIndex := len(toolIndexes)
			toolIndexes[blockIndex] = toolIndex
			writeChunk(map[string]any{"id": id, "object": "chat.completion.chunk", "model": model, "choices": []any{map[string]any{"index": 0, "delta": map[string]any{"tool_calls": []any{map[string]any{"index": toolIndex, "id": block["id"], "type": "function", "function": map[string]any{"name": block["name"], "arguments": ""}}}}, "finish_reason": nil}}})
		case "content_block_delta":
			delta, _ := event["delta"].(map[string]any)
			value := map[string]any{}
			if delta["type"] == "text_delta" {
				value["content"] = delta["text"]
			} else if delta["type"] == "input_json_delta" {
				blockIndex := int(event["index"].(float64))
				value["tool_calls"] = []any{map[string]any{"index": toolIndexes[blockIndex], "function": map[string]any{"arguments": delta["partial_json"]}}}
			} else {
				continue
			}
			writeChunk(map[string]any{"id": id, "object": "chat.completion.chunk", "model": model, "choices": []any{map[string]any{"index": 0, "delta": value, "finish_reason": nil}}})
		case "message_delta":
			delta, _ := event["delta"].(map[string]any)
			stop, _ := delta["stop_reason"].(string)
			finish := map[string]string{"end_turn": "stop", "stop_sequence": "stop", "max_tokens": "length", "tool_use": "tool_calls"}[stop]
			if finish == "" {
				finish = "stop"
			}
			writeChunk(map[string]any{"id": id, "object": "chat.completion.chunk", "model": model, "choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": finish}}})
			finished = true
		}
	}
	writeFinish()
	if !passthrough {
		fmt.Fprint(w, "data: [DONE]\n\n")
		flusher.Flush()
	}
	return st, scanner.Err()
}
