package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// commandCodeStreamTypes are the event types used by the Command Code
// /alpha/generate SSE stream. They are distinct from Anthropic and OpenAI
// event types, so they can be used to detect a Command Code upstream.
var commandCodeStreamTypes = map[string]bool{
	"text-delta":      true,
	"reasoning-delta": true,
	"reasoning-start": true,
	"reasoning-end":   true,
	"tool-call":       true,
	"finish":          true,
	"error":           true,
}

func isCommandCodeStreamType(t string) bool {
	return commandCodeStreamTypes[t]
}

type responsesNativeOnlyKey struct{}

func prepareResponsesPayload(body []byte, lite bool) ([]byte, map[string]any, error) {
	payload := decodeResponsesPayload(body)
	if !lite && !isResponsesLitePayload(payload) {
		return body, payload, nil
	}
	normalized, _, err := normalizeResponsesLitePayload(body, payload)
	return normalized, payload, err
}

// responsesCompletions accepts OpenAI Responses API requests (POST /v1/responses).
// OpenAI-format channels receive the normalized request body and their response
// is relayed unchanged. Other channel formats keep using the compatibility
// conversion through chat completions.
func (s *Service) responsesCompletions(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	body, err := s.readGatewayBody(w, r)
	if err != nil {
		s.rejectRequestBody(w, r, err, started)
		return
	}
	var request struct {
		Model           string `json:"model"`
		Stream          bool   `json:"stream"`
		MaxOutputTokens int    `json:"max_output_tokens"`
	}
	if json.Unmarshal(body, &request) != nil {
		s.logReject(r.Context(), "", 400, "invalid_request", started)
		writeError(w, 400, "invalid_request", "model is required")
		return
	}
	request.Model = strings.TrimSpace(request.Model)
	body, payload, err := prepareResponsesPayload(body, isResponsesLiteHeader(r.Header.Get(responsesLiteHeader)))
	if err != nil {
		s.logReject(r.Context(), request.Model, 400, "invalid_request", started)
		writeError(w, 400, "invalid_request", err.Error())
		return
	}
	responsesBody := body
	if !validModelName(request.Model) {
		s.logReject(r.Context(), request.Model, 400, "invalid_request", started)
		writeError(w, 400, "invalid_request", "model must be 1-200 characters")
		return
	}
	if request.MaxOutputTokens > maxGatewayMaxTokens {
		s.logReject(r.Context(), request.Model, 400, "invalid_request", started)
		writeError(w, 400, "invalid_request", "max_output_tokens must be at most 200000")
		return
	}
	key, ok := r.Context().Value(contextKey{}).(keyContext)
	if !ok {
		s.logReject(r.Context(), request.Model, http.StatusUnauthorized, "invalid_request", started)
		writeError(w, http.StatusUnauthorized, "invalid_request", "API key required")
		return
	}
	allowed, policyCtx := s.enforceContentPolicy(r.Context(), key, request.Model, "/v1/responses", body)
	if !allowed {
		s.logReject(policyCtx, request.Model, http.StatusBadRequest, "content_policy_violation", started)
		writeError(w, http.StatusBadRequest, "content_policy_violation", "request content violates the content policy")
		return
	}
	r = r.WithContext(policyCtx)
	key, ok = r.Context().Value(contextKey{}).(keyContext)
	if !ok {
		s.logReject(r.Context(), request.Model, http.StatusUnauthorized, "invalid_request", started)
		writeError(w, http.StatusUnauthorized, "invalid_request", "API key required")
		return
	}
	converted, echo, err := responsesPayloadToChatCompletions(payload)
	if err != nil {
		converted = body
		echo = responsesEcho{model: request.Model}
		r = r.WithContext(context.WithValue(r.Context(), responsesNativeOnlyKey{}, true))
	}
	responseID := "resp_" + randomIDString()
	s.proxyChatCompletions(w, r, converted, request.Model, request.Stream, request.MaxOutputTokens,
		func(responseBody []byte) ([]byte, error) {
			return chatCompletionsToResponses(responseBody, responseID, echo, false)
		},
		func(w http.ResponseWriter, resp *http.Response) (streamStats, error) {
			return streamChatCompletionsToResponses(w, resp, responseID, echo, false)
		},
		responsesRequestForProvider,
		func(responseBody []byte, provider string) ([]byte, error) {
			return chatCompletionsToResponses(responseBody, responseID, echo, reasoningProvider(provider))
		},
		func(w http.ResponseWriter, resp *http.Response, provider string) (streamStats, error) {
			return streamChatCompletionsToResponses(w, resp, responseID, echo, reasoningProvider(provider))
		}, responsesBody)
}

// responsesEcho carries the request fields a Responses response object echoes
// back, matching the shape documented for the Responses API (defaults included).
type responsesEcho struct {
	model              string
	instructions       any
	maxOutputTokens    any
	previousResponseID any
	store              bool
	temperature        any
	topP               any
	text               any
	reasoning          map[string]any
	metadata           map[string]any
	user               any
	parallelToolCalls  bool
	toolChoice         any
	tools              []any
	truncation         string
}

// responsesRequestToChatCompletions converts an OpenAI Responses request into a
// chat-completions request, plus the request fields to echo back in the
// response object. instructions becomes the system message; input strings,
// messages, function_call and function_call_output items map to their chat
// counterparts. Fields with no chat equivalent (store, previous_response_id,
// truncation, ...) are dropped from the upstream payload but still echoed.
func responsesRequestToChatCompletions(body []byte) ([]byte, responsesEcho, error) {
	var in map[string]any
	if json.Unmarshal(body, &in) != nil {
		return nil, responsesEcho{}, fmt.Errorf("invalid OpenAI Responses request")
	}
	return responsesPayloadToChatCompletions(in)
}

func responsesPayloadToChatCompletions(in map[string]any) ([]byte, responsesEcho, error) {
	model, _ := in["model"].(string)
	echo := responsesEcho{model: model, store: true, parallelToolCalls: true, truncation: "disabled"}
	out := map[string]any{"model": model}
	if stream, ok := in["stream"].(bool); ok {
		out["stream"] = stream
	}
	if maxOutput, ok := in["max_output_tokens"].(float64); ok && maxOutput > 0 {
		out["max_tokens"] = int(maxOutput)
		echo.maxOutputTokens = int(maxOutput)
	}
	if temperature, ok := in["temperature"].(float64); ok {
		out["temperature"] = temperature
		echo.temperature = temperature
	}
	if topP, ok := in["top_p"].(float64); ok {
		out["top_p"] = topP
		echo.topP = topP
	}
	if stop, ok := in["stop"]; ok {
		out["stop"] = stop
	}
	if serviceTier, ok := in["service_tier"].(string); ok && serviceTier != "" {
		out["service_tier"] = serviceTier
	}
	if parallel, ok := in["parallel_tool_calls"].(bool); ok {
		out["parallel_tool_calls"] = parallel
		echo.parallelToolCalls = parallel
	}
	if reasoning, ok := in["reasoning"].(map[string]any); ok {
		effort, _ := reasoning["effort"].(string)
		summary, _ := reasoning["summary"].(string)
		if effort != "" && !disabledReasoningEffort(effort) {
			out["reasoning_effort"] = effort
		}
		echo.reasoning = map[string]any{"effort": nil, "summary": nil}
		if effort != "" {
			echo.reasoning["effort"] = effort
		}
		if summary != "" {
			echo.reasoning["summary"] = summary
		}
	}
	convertedTools := []any{}
	echoTools := []any{}
	appendTools := func(tools []any) {
		for _, item := range tools {
			tool, isObject := item.(map[string]any)
			if !isObject {
				continue
			}
			toolType := strings.TrimSpace(firstString(tool["type"]))
			if toolType == "function" {
				function := map[string]any{
					"name":        tool["name"],
					"description": tool["description"],
					"parameters":  tool["parameters"],
				}
				if strict, ok := tool["strict"].(bool); ok {
					function["strict"] = strict
				}
				convertedTools = append(convertedTools, map[string]any{"type": "function", "function": function})
				echoTool := map[string]any{}
				for key, value := range tool {
					echoTool[key] = value
				}
				if _, ok := echoTool["strict"]; !ok {
					echoTool["strict"] = true
				}
				echoTools = append(echoTools, echoTool)
			} else {
				echoTools = append(echoTools, tool)
			}
		}
	}
	if tools, ok := in["tools"].([]any); ok {
		appendTools(tools)
	}
	if raw, ok := in["tool_choice"]; ok {
		echo.toolChoice = raw
		switch choice := raw.(type) {
		case string:
			out["tool_choice"] = choice
		case map[string]any:
			if choice["type"] == "function" {
				out["tool_choice"] = map[string]any{"type": "function", "function": map[string]any{"name": choice["name"]}}
			}
		}
	}
	if text, ok := in["text"].(map[string]any); ok {
		echo.text = text
		if format, ok := text["format"].(map[string]any); ok {
			switch format["type"] {
			case "json_object":
				out["response_format"] = map[string]any{"type": "json_object"}
			case "json_schema":
				if schema, ok := format["schema"].(map[string]any); ok {
					out["response_format"] = map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "response", "schema": schema}}
				}
			}
		}
	}
	messages := []any{}
	if instructions, ok := in["instructions"].(string); ok {
		echo.instructions = instructions
		if strings.TrimSpace(instructions) != "" {
			messages = append(messages, map[string]any{"role": "system", "content": instructions})
		}
	}
	if id, ok := in["previous_response_id"].(string); ok && id != "" {
		echo.previousResponseID = id
	}
	if store, ok := in["store"].(bool); ok {
		echo.store = store
	}
	if metadata, ok := in["metadata"].(map[string]any); ok && len(metadata) > 0 {
		echo.metadata = metadata
	}
	if user, ok := in["user"].(string); ok && user != "" {
		echo.user = user
	}
	if truncation, ok := in["truncation"].(string); ok {
		echo.truncation = truncation
	}
	input, ok := in["input"]
	if !ok || input == nil {
		return nil, responsesEcho{}, fmt.Errorf("input is required")
	}
	switch value := input.(type) {
	case string:
		if value == "" {
			return nil, responsesEcho{}, fmt.Errorf("input must not be empty")
		}
		messages = append(messages, map[string]any{"role": "user", "content": value})
	case []any:
		if len(value) == 0 {
			return nil, responsesEcho{}, fmt.Errorf("input must not be empty")
		}
		for _, item := range value {
			if message := responsesInputItem(item); message != nil {
				messages = append(messages, message)
			}
		}
		if len(messages) == 0 {
			return nil, responsesEcho{}, fmt.Errorf("input must not be empty")
		}
		messages = mergeToolCallMessages(messages)
		additionalTools, err := responsesAdditionalToolsFromInput(value)
		if err != nil {
			return nil, responsesEcho{}, err
		}
		appendTools(additionalTools)
	default:
		return nil, responsesEcho{}, fmt.Errorf("input must be a string or an array of items")
	}
	if len(convertedTools) > 0 {
		out["tools"] = convertedTools
	}
	echo.tools = echoTools
	out["messages"] = messages
	converted, err := json.Marshal(out)
	return converted, echo, err
}

func responsesAdditionalToolsFromInput(input []any) ([]any, error) {
	var tools []any
	for _, rawItem := range input {
		item, ok := rawItem.(map[string]any)
		if !ok || strings.TrimSpace(firstString(item["type"])) != "additional_tools" {
			continue
		}
		rawTools, exists := item["tools"]
		if !exists || rawTools == nil {
			continue
		}
		itemTools, ok := rawTools.([]any)
		if !ok {
			return nil, fmt.Errorf("responses additional_tools.tools must be an array")
		}
		tools = append(tools, itemTools...)
	}
	return tools, nil
}

// responsesInputItem maps one element of a Responses input array to a chat
// message, or nil when the item has no chat equivalent.
func responsesInputItem(item any) map[string]any {
	switch value := item.(type) {
	case string:
		if value == "" {
			return nil
		}
		return map[string]any{"role": "user", "content": value}
	case map[string]any:
		if strings.TrimSpace(firstString(value["type"])) == "additional_tools" {
			return nil
		}
		if role, ok := value["role"].(string); ok {
			return chatMessageFromResponses(role, value)
		}
		switch value["type"] {
		case "message":
			role, _ := value["role"].(string)
			return chatMessageFromResponses(role, value)
		case "function_call":
			return map[string]any{
				"role":    "assistant",
				"content": "",
				"tool_calls": []any{map[string]any{
					"id":       value["call_id"],
					"type":     "function",
					"function": map[string]any{"name": value["name"], "arguments": value["arguments"]},
				}},
			}
		case "function_call_output":
			return map[string]any{"role": "tool", "tool_call_id": value["call_id"], "content": responsesOutputText(value["output"])}
		}
	}
	return nil
}

// chatMessageFromResponses builds a chat message from a Responses message item,
// carrying any reasoning_content through so DeepSeek-style thinking-mode models
// can validate the conversation history upstream.
func chatMessageFromResponses(role string, value map[string]any) map[string]any {
	message := map[string]any{"role": validChatRole(role), "content": responsesContent(value["content"])}
	if reasoning, ok := value["reasoning_content"].(string); ok && reasoning != "" {
		message["reasoning_content"] = reasoning
	}
	return message
}

// responsesRequestForProvider strips the router-internal reasoning_content field
// from every assistant message before it reaches the upstream, unless the channel
// routes the DeepSeek provider, whose thinking mode rejects a conversation whose
// prior assistant turns lost their reasoning text.
func responsesRequestForProvider(body []byte, provider string) []byte {
	if reasoningProvider(provider) || (!bytes.Contains(body, []byte(`"reasoning_content"`)) && !bytes.Contains(body, []byte(`\u`))) {
		return body
	}
	var payload map[string]any
	if json.Unmarshal(body, &payload) != nil {
		return body
	}
	messages, ok := payload["messages"].([]any)
	if !ok {
		return body
	}
	changed := false
	for _, item := range messages {
		message, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if _, ok := message["reasoning_content"]; ok {
			delete(message, "reasoning_content")
			changed = true
		}
	}
	if !changed {
		return body
	}
	converted, err := json.Marshal(payload)
	if err != nil {
		return body
	}
	return converted
}

func validChatRole(role string) string {
	switch role {
	case "system", "developer", "user", "assistant":
		return role
	}
	return "user"
}

// responsesContent converts Responses content (string or input_text/input_image/
// input_audio parts) into chat-completions content.
func responsesContent(content any) any {
	switch value := content.(type) {
	case nil:
		return ""
	case string:
		return value
	case []any:
		parts := []any{}
		for _, item := range value {
			part, ok := item.(map[string]any)
			if !ok {
				continue
			}
			switch part["type"] {
			case "text", "input_text", "output_text":
				if text, ok := part["text"].(string); ok && text != "" {
					parts = append(parts, map[string]any{"type": "text", "text": text})
				}
			case "input_image":
				urlValue, ok := part["image_url"]
				if !ok {
					continue
				}
				var url any
				if raw, isString := urlValue.(string); isString {
					url = map[string]any{"url": raw}
				} else {
					url = urlValue
				}
				image := map[string]any{"type": "image_url", "image_url": url}
				if detail, ok := part["detail"].(string); ok {
					if imageURL, ok := image["image_url"].(map[string]any); ok {
						imageURL["detail"] = detail
					}
				}
				parts = append(parts, image)
			case "input_audio":
				parts = append(parts, map[string]any{"type": "input_audio", "data": part["data"], "format": part["format"]})
			}
		}
		if len(parts) == 0 {
			return ""
		}
		return parts
	}
	return ""
}

func normalizeResponsesFunctionCallOutputs(payload map[string]any) bool {
	input, ok := payload["input"].([]any)
	if !ok {
		return false
	}
	changed := false
	for _, raw := range input {
		item, ok := raw.(map[string]any)
		if !ok || firstString(item["type"]) != "function_call_output" {
			continue
		}
		switch item["output"].(type) {
		case string, []any:
			continue
		default:
			item["output"] = responsesOutputText(item["output"])
			changed = true
		}
	}
	return changed
}

// responsesOutputText flattens a function_call_output payload into the text a
// tool message carries. Non-standard object values are preserved as JSON text.
func responsesOutputText(output any) any {
	switch value := output.(type) {
	case nil:
		return ""
	case string:
		return value
	case []any:
		var b strings.Builder
		for _, item := range value {
			part, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if text, ok := part["text"].(string); ok {
				b.WriteString(text)
			}
		}
		return b.String()
	case map[string]any:
		if text, ok := value["text"].(string); ok {
			return text
		}
		if text, ok := value["value"].(string); ok {
			return text
		}
		if nested, ok := value["value"]; ok {
			encoded, err := json.Marshal(nested)
			if err == nil {
				return string(encoded)
			}
		}
		if reason, ok := value["reason"].(string); ok {
			return reason
		}
	}
	encoded, err := json.Marshal(output)
	if err != nil {
		return ""
	}
	return string(encoded)
}

// mergeToolCallMessages folds consecutive assistant tool-call messages into one,
// which strict upstreams require for repeated function_call items.
func mergeToolCallMessages(messages []any) []any {
	merged := make([]any, 0, len(messages))
	for _, message := range messages {
		current, _ := message.(map[string]any)
		if len(merged) > 0 {
			last, _ := merged[len(merged)-1].(map[string]any)
			if last["role"] == "assistant" && current["role"] == "assistant" {
				lastCalls, ok1 := last["tool_calls"].([]any)
				calls, ok2 := current["tool_calls"].([]any)
				if ok1 && ok2 && len(lastCalls) > 0 {
					last["tool_calls"] = append(lastCalls, calls...)
					if _, ok := last["reasoning_content"]; !ok {
						if reasoning, ok := current["reasoning_content"]; ok {
							last["reasoning_content"] = reasoning
						}
					}
					continue
				}
			}
		}
		merged = append(merged, message)
	}
	return merged
}

// chatCompletionsToResponses converts a chat-completions response body into the
// OpenAI Responses object shape. When keepReasoning is true (DeepSeek-style
// providers) the assistant message's reasoning_content is relayed so the client
// can pass it back on the next turn; otherwise it is dropped like any other
// unknown OpenAI field.
func chatCompletionsToResponses(body []byte, responseID string, echo responsesEcho, keepReasoning ...bool) ([]byte, error) {
	reasoning := len(keepReasoning) > 0 && keepReasoning[0]
	var in struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content          any    `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
				ToolCalls        []struct {
					ID       string `json:"id"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			Prompt              int `json:"prompt_tokens"`
			Completion          int `json:"completion_tokens"`
			Total               int `json:"total_tokens"`
			PromptTokensDetails struct {
				Cached int `json:"cached_tokens"`
			} `json:"prompt_tokens_details"`
			CompletionTokensDetails struct {
				Reasoning int `json:"reasoning_tokens"`
			} `json:"completion_tokens_details"`
		} `json:"usage"`
	}
	if json.Unmarshal(body, &in) != nil || len(in.Choices) == 0 {
		return nil, fmt.Errorf("invalid upstream response")
	}
	choice := in.Choices[0]
	output := []any{}
	if text := openAIMessageText(choice.Message.Content); text != "" || (reasoning && choice.Message.ReasoningContent != "") {
		item := map[string]any{
			"id":      "msg_" + randomIDString(),
			"type":    "message",
			"status":  "completed",
			"role":    "assistant",
			"content": []any{map[string]any{"type": "output_text", "text": text, "annotations": []any{}}},
		}
		if reasoning && choice.Message.ReasoningContent != "" {
			item["reasoning_content"] = choice.Message.ReasoningContent
		}
		output = append(output, item)
	}
	for _, call := range choice.Message.ToolCalls {
		output = append(output, map[string]any{
			"id":        "fc_" + randomIDString(),
			"type":      "function_call",
			"status":    "completed",
			"call_id":   call.ID,
			"name":      call.Function.Name,
			"arguments": call.Function.Arguments,
		})
	}
	status := "completed"
	switch choice.FinishReason {
	case "length":
		status = "incomplete"
	case "content_filter":
		status = "failed"
	}
	usage := map[string]any{
		"input_tokens":          in.Usage.Prompt,
		"output_tokens":         in.Usage.Completion,
		"total_tokens":          in.Usage.Prompt + in.Usage.Completion,
		"input_tokens_details":  map[string]any{"cached_tokens": in.Usage.PromptTokensDetails.Cached},
		"output_tokens_details": map[string]any{"reasoning_tokens": in.Usage.CompletionTokensDetails.Reasoning},
	}
	if in.Usage.Total > 0 {
		usage["total_tokens"] = in.Usage.Total
	}
	return json.Marshal(responseObject(responseID, in.Model, status, output, usage, echo))
}

type responsesSnapshot struct {
	ID                 string         `json:"id"`
	Object             string         `json:"object"`
	CreatedAt          int64          `json:"created_at"`
	Status             string         `json:"status"`
	Error              any            `json:"error"`
	IncompleteDetails  any            `json:"incomplete_details"`
	Instructions       any            `json:"instructions"`
	MaxOutputTokens    any            `json:"max_output_tokens"`
	Model              string         `json:"model"`
	Output             []any          `json:"output"`
	ParallelToolCalls  bool           `json:"parallel_tool_calls"`
	PreviousResponseID any            `json:"previous_response_id"`
	Reasoning          map[string]any `json:"reasoning"`
	Store              bool           `json:"store"`
	Temperature        any            `json:"temperature"`
	Text               any            `json:"text"`
	ToolChoice         any            `json:"tool_choice"`
	Tools              []any          `json:"tools"`
	TopP               any            `json:"top_p"`
	Truncation         string         `json:"truncation"`
	Usage              map[string]any `json:"usage"`
	User               any            `json:"user"`
	Metadata           map[string]any `json:"metadata"`
}

// responseObject builds the top-level Responses object shared by every
// conversion path. Fields the client set in the request are echoed back;
// otherwise the documented Responses defaults apply.
func responseObject(id, model, status string, output []any, usage map[string]any, echo responsesEcho) *responsesSnapshot {
	reasoning := echo.reasoning
	if reasoning == nil {
		reasoning = map[string]any{"effort": nil, "summary": nil}
	}
	tools := echo.tools
	if tools == nil {
		tools = []any{}
	}
	toolChoice := echo.toolChoice
	if toolChoice == nil {
		toolChoice = "auto"
	}
	text := echo.text
	if text == nil {
		text = map[string]any{"format": map[string]any{"type": "text"}}
	}
	temperature := echo.temperature
	if temperature == nil {
		temperature = 1.0
	}
	topP := echo.topP
	if topP == nil {
		topP = 1.0
	}
	metadata := echo.metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	truncation := echo.truncation
	if truncation == "" {
		truncation = "disabled"
	}
	obj := &responsesSnapshot{
		ID:                 id,
		Object:             "response",
		CreatedAt:          time.Now().Unix(),
		Status:             status,
		Instructions:       echo.instructions,
		MaxOutputTokens:    echo.maxOutputTokens,
		Model:              model,
		Output:             output,
		ParallelToolCalls:  echo.parallelToolCalls,
		PreviousResponseID: echo.previousResponseID,
		Reasoning:          reasoning,
		Store:              echo.store,
		Temperature:        temperature,
		Text:               text,
		ToolChoice:         toolChoice,
		Tools:              tools,
		TopP:               topP,
		Truncation:         truncation,
		Usage:              usage,
		User:               echo.user,
		Metadata:           metadata,
	}
	if status == "incomplete" {
		obj.IncompleteDetails = map[string]any{"reason": "max_output_tokens"}
	}
	return obj
}

// responsesStream converts an upstream SSE stream (OpenAI chat-completions
// chunks or Anthropic events) into OpenAI Responses streaming events.
type responsesStream struct {
	responseID    string
	echo          responsesEcho
	model         string
	output        []any
	outputIndex   int
	msgItemID     string
	textOutput    int
	textBlock     int
	textOpen      bool
	textDelta     responsesTextDelta
	toolDelta     responsesToolDelta
	msgText       strings.Builder
	reasoning     strings.Builder
	keepReasoning bool
	tools         map[int]*responsesTool
	toolOrder     []int
	status        string
	inputTokens   int
	cached        int
	outputTokens  int
	started       bool
	finished      bool
}

type responsesTool struct {
	itemID      string
	callID      string
	name        string
	arguments   strings.Builder
	outputIndex int
	closed      bool
}

func (s *responsesStream) nextOutputIndex() int {
	index := s.outputIndex
	s.outputIndex++
	return index
}

// object builds the response snapshot carried by an event. usage stays null
// until the response reaches its terminal state, matching the documented
// streaming shape.
func (s *responsesStream) object(status string, includeUsage bool) *responsesSnapshot {
	var usage map[string]any
	if includeUsage {
		usage = map[string]any{
			"input_tokens":          s.inputTokens,
			"output_tokens":         s.outputTokens,
			"total_tokens":          s.inputTokens + s.outputTokens,
			"input_tokens_details":  map[string]any{"cached_tokens": s.cached},
			"output_tokens_details": map[string]any{"reasoning_tokens": 0},
		}
	}
	return responseObject(s.responseID, s.model, status, s.output, usage, s.echo)
}

type responsesStatusEvent struct {
	Response *responsesSnapshot `json:"response"`
	Type     string             `json:"type"`
}

func (s *responsesStream) start(st *streamStats, emit func(string, any)) {
	s.inputTokens = st.prompt
	s.cached = st.cached
	s.started = true
	object := s.object("in_progress", false)
	emit("response.created", responsesStatusEvent{Response: object, Type: "response.created"})
	emit("response.in_progress", responsesStatusEvent{Response: object, Type: "response.in_progress"})
}

func (s *responsesStream) finish(st *streamStats, emit func(string, any)) {
	if s.finished {
		return
	}
	s.inputTokens = st.prompt
	s.outputTokens = st.completion
	s.cached = st.cached
	event := "response.completed"
	switch s.status {
	case "incomplete":
		event = "response.incomplete"
	case "failed":
		event = "response.failed"
	}
	emit(event, responsesStatusEvent{Response: s.object(s.status, true), Type: event})
	s.finished = true
}

// startTextItem opens an assistant message item plus its first content part.
func (s *responsesStream) startTextItem(emit func(string, any)) {
	if s.textOpen {
		return
	}
	s.msgItemID = "msg_" + randomIDString()
	s.textOutput = s.nextOutputIndex()
	s.textOpen = true
	emit("response.output_item.added", map[string]any{
		"type":         "response.output_item.added",
		"output_index": s.textOutput,
		"item":         map[string]any{"id": s.msgItemID, "type": "message", "status": "in_progress", "role": "assistant", "content": []any{}},
	})
	emit("response.content_part.added", map[string]any{
		"type":          "response.content_part.added",
		"item_id":       s.msgItemID,
		"output_index":  s.textOutput,
		"content_index": 0,
		"part":          map[string]any{"type": "output_text", "text": "", "annotations": []any{}},
	})
}

func (s *responsesStream) closeTextItem(emit func(string, any)) {
	if !s.textOpen {
		return
	}
	text := s.msgText.String()
	part := map[string]any{"type": "output_text", "text": text, "annotations": []any{}}
	item := map[string]any{"id": s.msgItemID, "type": "message", "status": "completed", "role": "assistant", "content": []any{part}}
	if s.keepReasoning {
		if reasoning := s.reasoning.String(); reasoning != "" {
			item["reasoning_content"] = reasoning
		}
	}
	emit("response.output_text.done", map[string]any{
		"type":          "response.output_text.done",
		"item_id":       s.msgItemID,
		"output_index":  s.textOutput,
		"content_index": 0,
		"text":          text,
	})
	emit("response.content_part.done", map[string]any{
		"type":          "response.content_part.done",
		"item_id":       s.msgItemID,
		"output_index":  s.textOutput,
		"content_index": 0,
		"part":          part,
	})
	emit("response.output_item.done", map[string]any{
		"type":         "response.output_item.done",
		"output_index": s.textOutput,
		"item":         item,
	})
	s.output = append(s.output, item)
	s.textOpen = false
}

func (s *responsesStream) startToolItem(tool *responsesTool, emit func(string, any)) {
	tool.outputIndex = s.nextOutputIndex()
	emit("response.output_item.added", map[string]any{
		"type":         "response.output_item.added",
		"output_index": tool.outputIndex,
		"item":         map[string]any{"id": tool.itemID, "type": "function_call", "status": "in_progress", "call_id": tool.callID, "name": tool.name, "arguments": ""},
	})
}

func (s *responsesStream) closeToolItem(tool *responsesTool, emit func(string, any)) {
	if tool.closed {
		return
	}
	arguments := tool.arguments.String()
	emit("response.function_call_arguments.done", map[string]any{
		"type":         "response.function_call_arguments.done",
		"item_id":      tool.itemID,
		"output_index": tool.outputIndex,
		"arguments":    arguments,
	})
	emit("response.output_item.done", map[string]any{
		"type":         "response.output_item.done",
		"output_index": tool.outputIndex,
		"item":         map[string]any{"id": tool.itemID, "type": "function_call", "status": "completed", "call_id": tool.callID, "name": tool.name, "arguments": arguments},
	})
	s.output = append(s.output, map[string]any{"id": tool.itemID, "type": "function_call", "status": "completed", "call_id": tool.callID, "name": tool.name, "arguments": arguments})
	tool.closed = true
}

func (s *responsesStream) closeAllItems(emit func(string, any)) {
	s.closeTextItem(emit)
	for _, index := range s.toolOrder {
		s.closeToolItem(s.tools[index], emit)
	}
}

type responsesTextDelta struct {
	ContentIndex int    `json:"content_index"`
	Delta        string `json:"delta"`
	ItemID       string `json:"item_id"`
	OutputIndex  int    `json:"output_index"`
	Type         string `json:"type"`
}

func (s *responsesStream) emitTextDelta(text string, emit func(string, any)) {
	const kind = "response.output_text.delta"
	s.msgText.WriteString(text)
	s.textDelta = responsesTextDelta{Delta: text, ItemID: s.msgItemID, OutputIndex: s.textOutput, Type: kind}
	emit(kind, &s.textDelta)
}

type responsesToolDelta struct {
	Delta       string `json:"delta"`
	ItemID      string `json:"item_id"`
	OutputIndex int    `json:"output_index"`
	Type        string `json:"type"`
}

func (s *responsesStream) emitToolDelta(itemID string, outputIndex int, delta string, emit func(string, any)) {
	const kind = "response.function_call_arguments.delta"
	s.toolDelta = responsesToolDelta{Delta: delta, ItemID: itemID, OutputIndex: outputIndex, Type: kind}
	emit(kind, &s.toolDelta)
}

type responsesChatChunk struct {
	ID, Model string
	Choices   []struct {
		Delta struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
			ToolCalls        []struct {
				Index    int                              `json:"index"`
				ID       string                           `json:"id"`
				Function struct{ Name, Arguments string } `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

// chatEvent consumes one OpenAI chat-completions SSE chunk.
func (s *responsesStream) chatEvent(chunk *responsesChatChunk, st *streamStats, emit func(string, any)) {
	if !s.started {
		s.model = chunk.Model
		s.start(st, emit)
	}
	if len(chunk.Choices) == 0 {
		// Trailing usage-only chunk; nothing left to relay.
		return
	}
	choice := chunk.Choices[0]
	if choice.Delta.ReasoningContent != "" {
		s.reasoning.WriteString(choice.Delta.ReasoningContent)
	}
	if choice.Delta.Content != "" {
		s.startTextItem(emit)
		s.emitTextDelta(choice.Delta.Content, emit)
	}
	for _, call := range choice.Delta.ToolCalls {
		tool := s.tools[call.Index]
		if tool == nil {
			tool = &responsesTool{itemID: "fc_" + randomIDString(), callID: call.ID, name: call.Function.Name}
			s.tools[call.Index] = tool
			s.toolOrder = append(s.toolOrder, call.Index)
			s.startToolItem(tool, emit)
		}
		if call.Function.Arguments != "" {
			tool.arguments.WriteString(call.Function.Arguments)
			s.emitToolDelta(tool.itemID, tool.outputIndex, call.Function.Arguments, emit)
		}
	}
	if choice.FinishReason != "" {
		switch choice.FinishReason {
		case "length":
			s.status = "incomplete"
		case "content_filter":
			s.status = "failed"
		}
		s.closeAllItems(emit)
	}
}

type responsesAnthropicEvent struct {
	Type         string                          `json:"type"`
	Index        int                             `json:"index"`
	Message      json.RawMessage                 `json:"message"`
	ContentBlock struct{ Type, ID, Name string } `json:"content_block"`
	Delta        struct {
		Type, Text  string
		PartialJSON string `json:"partial_json"`
		StopReason  string `json:"stop_reason"`
	} `json:"delta"`
}

func (s *responsesStream) anthropicEvent(event *responsesAnthropicEvent, st *streamStats, emit func(string, any)) {
	switch event.Type {
	case "message_start":
		var message struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(event.Message, &message)
		s.model = message.Model
		s.start(st, emit)
	case "content_block_start":
		block := event.ContentBlock
		switch block.Type {
		case "text":
			s.textBlock = event.Index
			s.startTextItem(emit)
		case "tool_use":
			tool := &responsesTool{itemID: "fc_" + randomIDString(), callID: block.ID, name: block.Name}
			s.tools[event.Index] = tool
			s.toolOrder = append(s.toolOrder, event.Index)
			s.startToolItem(tool, emit)
		}
	case "content_block_delta":
		delta := event.Delta
		switch delta.Type {
		case "text_delta":
			s.emitTextDelta(delta.Text, emit)
		case "input_json_delta":
			if tool := s.tools[event.Index]; tool != nil {
				partial := delta.PartialJSON
				tool.arguments.WriteString(partial)
				s.emitToolDelta(tool.itemID, tool.outputIndex, partial, emit)
			}
		}
	case "content_block_stop":
		if blockIndex := event.Index; blockIndex == s.textBlock {
			s.closeTextItem(emit)
		} else if tool := s.tools[blockIndex]; tool != nil {
			s.closeToolItem(tool, emit)
		}
	case "message_delta":
		switch event.Delta.StopReason {
		case "max_tokens":
			s.status = "incomplete"
		case "refusal", "error":
			s.status = "failed"
		}
	}
}

// commandCodeEvent consumes one Command Code /alpha/generate SSE event for
// Responses streams, converting it to the Responses event vocabulary.
func (s *responsesStream) commandCodeEvent(data []byte, st *streamStats, emit func(string, any)) {
	var event commandCodeEvent
	if json.Unmarshal(data, &event) != nil {
		return
	}
	switch event.Type {
	case "text-delta", "reasoning-delta":
		if !s.started {
			s.start(st, emit)
		}
		if !s.textOpen {
			s.startTextItem(emit)
		}
		s.emitTextDelta(event.Text, emit)
	case "tool-call":
		tool, toolErr := commandCodeToolEventFromEvent(event)
		if toolErr != nil {
			return
		}
		if !s.started {
			s.start(st, emit)
		}
		s.closeTextItem(emit)
		s.textOpen = false
		toolItemID := "fc_" + randomIDString()
		toolOutputIndex := s.nextOutputIndex()
		emit("response.output_item.added", map[string]any{
			"type":         "response.output_item.added",
			"output_index": toolOutputIndex,
			"item":         map[string]any{"id": toolItemID, "type": "function_call", "status": "in_progress", "call_id": tool.id, "name": tool.name, "arguments": ""},
		})
		s.emitToolDelta(toolItemID, toolOutputIndex, tool.argJSON, emit)
		emit("response.function_call_arguments.done", map[string]any{
			"type":         "response.function_call_arguments.done",
			"item_id":      toolItemID,
			"output_index": toolOutputIndex,
			"arguments":    tool.argJSON,
		})
	case "finish":
		commandCodeUsageFromEvent(event.TotalUsage, st)
		if s.textOpen {
			s.closeTextItem(emit)
		}
		s.finish(st, emit)
	case "error":
		s.status = "failed"
		if s.textOpen {
			s.closeTextItem(emit)
		}
		s.finish(st, emit)
	}
}

// streamChatCompletionsToResponses relays an upstream SSE stream to the client
// as Responses events, converting both chat-completions chunks and Anthropic
// events (for channels routed through the Anthropic adapter).
func streamChatCompletionsToResponses(w http.ResponseWriter, resp *http.Response, responseID string, echo responsesEcho, keepReasoning ...bool) (streamStats, error) {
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
	var emitErr error
	needsFlush := false
	emit := func(name string, value any) {
		if emitErr != nil {
			return
		}
		frame.WriteString("event: ")
		frame.WriteString(name)
		frame.WriteString("\ndata: ")
		if emitErr = encoder.Encode(value); emitErr != nil {
			return
		}
		frame.WriteByte('\n')
		if frame.Len() >= 4096 {
			_, emitErr = frame.WriteTo(w)
		}
		needsFlush = true
	}
	flush := func() error {
		if emitErr != nil {
			return emitErr
		}
		if needsFlush {
			if _, err := frame.WriteTo(w); err != nil {
				return err
			}
			flusher.Flush()
			needsFlush = false
		}
		return nil
	}
	keep := len(keepReasoning) > 0 && keepReasoning[0]
	stream := &responsesStream{responseID: responseID, echo: echo, status: "completed", tools: map[int]*responsesTool{}, keepReasoning: keep}
	var chat responsesChatChunk
	var event responsesAnthropicEvent
	decided, chatMode := false, true
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 4096), maxSSEEventSize)
	for scanner.Scan() {
		data, ok := bytes.CutPrefix(scanner.Bytes(), []byte("data:"))
		if !ok {
			continue
		}
		data = bytes.TrimSpace(data)
		if len(data) == 0 || bytes.Equal(data, []byte("[DONE]")) {
			continue
		}
		parseSSEUsage(data, &st)
		if !decided {
			var header struct {
				Choices json.RawMessage `json:"choices"`
				Type    string          `json:"type"`
			}
			if json.Unmarshal(data, &header) != nil {
				continue
			}
			chatMode = len(header.Choices) != 0 || header.Type == ""
			decided = true
		}
		if chatMode {
			clear(chat.Choices)
			chat = responsesChatChunk{Choices: chat.Choices[:0]}
			if json.Unmarshal(data, &chat) != nil {
				continue
			}
			stream.chatEvent(&chat, &st, emit)
		} else {
			event = responsesAnthropicEvent{}
			if err := json.Unmarshal(data, &event); err != nil || isCommandCodeStreamType(event.Type) {
				stream.commandCodeEvent(data, &st, emit)
			} else {
				stream.anthropicEvent(&event, &st, emit)
			}
		}
		if err := flush(); err != nil {
			return st, err
		}
		if stream.finished {
			break
		}
	}
	if !stream.finished && stream.started {
		stream.closeAllItems(emit)
		stream.finish(&st, emit)
		if err := flush(); err != nil {
			return st, err
		}
	}
	return st, scanner.Err()
}
