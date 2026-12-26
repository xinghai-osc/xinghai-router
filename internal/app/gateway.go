package app

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"maps"
	"math/rand"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	maxGatewayMaxTokens     = 200_000
	defaultGatewayMaxTokens = 4096
	maxUpstreamResponseBody = 16 << 20
	// Streaming responses are still relayed without a total-size limit, but a
	// conversation cache must not retain an unbounded copy of a long response.
	maxConversationCacheBytes = 8 << 20
	// settlementTimeout bounds the detached wallet/log writes that must complete even
	// after the client has disconnected.
	settlementTimeout = 15 * time.Second

	channelFailureCooldownInitial = 5 * time.Second
	channelFailureCooldownRepeat  = 15 * time.Second
	channelFailureCooldownMax     = 30 * time.Second
)

func channelFailureCooldown(failureCount int) time.Duration {
	if failureCount <= 1 {
		return channelFailureCooldownInitial
	}
	if failureCount == 2 {
		return channelFailureCooldownRepeat
	}
	return channelFailureCooldownMax
}

type channel struct {
	id                                     int64
	baseURL, apiKey, keyID, upstreamModel  string
	provider, upstreamPath, upstreamFormat string
	priority, weight, maxConcurrency       int
	overrides                              channelRequestOverrides
	uaPool                                 []string
	proxy                                  channelProxy
	keys                                   []channelKeyCredential
	keyIndex                               int
}

// channelKeyCredential is one enabled API key of a channel, in priority order.
type channelKeyCredential struct {
	id       string
	key      string
	priority int
}

// channelRequestOverrides configures per-channel edits applied to the upstream
// request body after every built-in rewrite: Delete removes top-level fields,
// Set overwrites top-level fields with the configured value.
type channelRequestOverrides struct {
	Delete []string       `json:"delete"`
	Set    map[string]any `json:"set"`
}

type upstreamFormatOnlyKey struct{}

const (
	maxRequestOverrideFields = 50
	maxRequestOverrideKeyLen = 100
	maxUAPoolEntries         = 200
	maxUALength              = 512
)

// validRequestOverrides checks field names and sizes so a misconfigured channel
// cannot wedge the gateway hot path or smuggle oversized payloads upstream.
func validRequestOverrides(ov *channelRequestOverrides) error {
	if ov == nil {
		return nil
	}
	if len(ov.Delete) > maxRequestOverrideFields || len(ov.Set) > maxRequestOverrideFields {
		return fmt.Errorf("at most %d delete and %d set fields are allowed", maxRequestOverrideFields, maxRequestOverrideFields)
	}
	seen := map[string]bool{}
	for _, field := range ov.Delete {
		field = strings.TrimSpace(field)
		if field == "" || len(field) > maxRequestOverrideKeyLen || seen[field] {
			return fmt.Errorf("delete fields must be unique, non-empty, and at most %d characters", maxRequestOverrideKeyLen)
		}
		seen[field] = true
	}
	for key, value := range ov.Set {
		key = strings.TrimSpace(key)
		if key == "" || len(key) > maxRequestOverrideKeyLen {
			return fmt.Errorf("set field names must be non-empty and at most %d characters", maxRequestOverrideKeyLen)
		}
		if key == "service_tier" {
			tier, ok := value.(string)
			if !ok || !serviceTierNamePattern.MatchString(tier) {
				return fmt.Errorf("service_tier must match %s", serviceTierNamePattern)
			}
		}
	}
	return nil
}

// normalizedOverrides trims whitespace from delete fields and set keys so the
// stored configuration matches exactly what the gateway applies.
func normalizedOverrides(ov *channelRequestOverrides) channelRequestOverrides {
	if ov == nil {
		return channelRequestOverrides{Set: map[string]any{}}
	}
	out := channelRequestOverrides{Set: map[string]any{}}
	for _, field := range ov.Delete {
		if field = strings.TrimSpace(field); field != "" {
			out.Delete = append(out.Delete, field)
		}
	}
	for key, value := range ov.Set {
		if key = strings.TrimSpace(key); key != "" {
			out.Set[key] = value
		}
	}
	return out
}

func (ov channelRequestOverrides) withoutServiceTier() channelRequestOverrides {
	if _, set := ov.Set["service_tier"]; set {
		ov.Set = maps.Clone(ov.Set)
		delete(ov.Set, "service_tier")
	}
	return ov
}

// validUAPool checks a channel's User-Agent pool so a misconfigured channel
// cannot wedge the gateway hot path or smuggle oversized headers upstream.
func validUAPool(pool []string) error {
	if len(pool) > maxUAPoolEntries {
		return fmt.Errorf("at most %d user agents are allowed", maxUAPoolEntries)
	}
	for _, ua := range pool {
		if ua = strings.TrimSpace(ua); ua == "" || len(ua) > maxUALength {
			return fmt.Errorf("each user agent must be 1-%d characters", maxUALength)
		}
	}
	return nil
}

// normalizedUAPool trims whitespace and drops empty or duplicate entries so the
// stored configuration matches exactly what the gateway applies.
func normalizedUAPool(pool []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(pool))
	for _, ua := range pool {
		if ua = strings.TrimSpace(ua); ua == "" || seen[ua] {
			continue
		}
		seen[ua] = true
		out = append(out, ua)
	}
	return out
}

// pickUA returns one entry of the channel's UA pool for a request, chosen
// deterministically from the request seed so retries of the same request keep a
// single UA while distinct requests spread across the pool. An empty pool
// yields an empty string and leaves the default client User-Agent untouched.
func (ch *channel) pickUA(seed []byte) string {
	if len(ch.uaPool) == 0 {
		return ""
	}
	return ch.uaPool[int(seed[0])%len(ch.uaPool)]
}

// uaSeed derives the User-Agent pick seed for a channel from the request ID so
// every attempt of one request uses the same UA while different requests pick
// different entries of the pool. A fast non-cryptographic hash is sufficient:
// the seed only needs to be deterministic per request and spread across the
// pool, not be unpredictable.
func uaSeed(ctx context.Context, channelID int64) []byte {
	h := fnv.New32a()
	_, _ = h.Write([]byte(requestID(ctx)))
	_, _ = h.Write(uaSeedChannelBytes)
	_, _ = h.Write([]byte(strconv.FormatInt(channelID, 10)))
	sum := h.Sum32()
	return []byte{byte(sum), byte(sum >> 8), byte(sum >> 16), byte(sum >> 24)}
}

var uaSeedChannelBytes = []byte("|ua|")

// randomUA returns a uniformly chosen entry of a UA pool, or "" when empty.
// Used by out-of-request probes (health checks and channel tests) that have no
// request ID to seed a deterministic pick.
func randomUA(pool []string) string {
	if len(pool) == 0 {
		return ""
	}
	return pool[rand.Intn(len(pool))]
}

// parsedUAPool decodes a channel's stored ua_pool JSON into a string slice.
func parsedUAPool(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	var pool []string
	if json.Unmarshal(raw, &pool) != nil {
		return nil
	}
	return pool
}

// applyRequestOverrides edits a request body according to the channel's
// overrides: configured fields are deleted, then configured values are set.
// Non-JSON bodies and unknown keys pass through untouched.
func applyRequestOverrides(body []byte, ov channelRequestOverrides) []byte {
	if len(ov.Delete) == 0 && len(ov.Set) == 0 {
		return body
	}
	var payload map[string]json.RawMessage
	if json.Unmarshal(body, &payload) != nil || payload == nil {
		return body
	}
	changed := false
	for _, key := range ov.Delete {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if _, ok := payload[key]; ok {
			delete(payload, key)
			changed = true
		}
	}
	for key, value := range ov.Set {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return body
		}
		payload[key] = encoded
		changed = true
	}
	if !changed {
		return body
	}
	out, err := json.Marshal(payload)
	if err != nil {
		return body
	}
	return out
}

type reservation struct{ amount float64 }

func validGatewayMaxTokens(maxTokens int) bool {
	return maxTokens > 0 && maxTokens <= maxGatewayMaxTokens
}

// gatewayExtensionKeyBytes is the raw JSON key stripped from request bodies before
// they are forwarded upstream. bytes.Contains over the body is used as a cheap
// pre-filter so bodies that never carry the field skip the JSON round-trip.
var gatewayExtensionKeyBytes = []byte("promptCacheKey")

// reasoningEffortKeyBytes pre-filters bodies for the reasoning-effort
// normalization, which is keyed off the top-level field in Chat Completions
// bodies and the nested effort in Responses bodies.
var reasoningEffortKeyBytes = []byte("reasoning_effort")

// reasoningKeyBytes is the quoted JSON key of the Responses API reasoning
// object, whose nested effort is normalized by the same rule.
var reasoningKeyBytes = []byte(`"reasoning"`)

// disabledReasoningEffort reports whether a client-supplied reasoning effort
// asks to turn reasoning off. "none" and "off" are not effort levels that
// OpenAI-compatible upstreams accept, so forwarding them turns a valid request
// into an HTTP 400; the gateway drops the field and lets the model use its
// default instead.
func disabledReasoningEffort(value any) bool {
	var effort string
	switch typed := value.(type) {
	case string:
		effort = typed
	case json.RawMessage:
		if len(typed) == 0 || json.Unmarshal(typed, &effort) != nil {
			return false
		}
	default:
		return false
	}
	effort = strings.ToLower(strings.TrimSpace(effort))
	return effort == "none" || effort == "off"
}

// rewriteJSONModel replaces the top-level model in a JSON request body. Invalid
// or non-object bodies are left unchanged so callers can preserve their existing
// fallback behavior.
func rewriteJSONModel(body []byte, model string) []byte {
	if model == "" {
		return body
	}
	var payload map[string]any
	if json.Unmarshal(body, &payload) != nil || payload == nil {
		return body
	}
	payload["model"] = model
	rewritten, err := json.Marshal(payload)
	if err != nil {
		return body
	}
	return rewritten
}

func rewriteResponsesBody(body []byte, upstreamModel, requestedModel string) []byte {
	needModel := upstreamModel != "" && upstreamModel != requestedModel
	if !needModel && !bytes.Contains(body, gatewayExtensionKeyBytes) && !bytes.Contains(body, []byte(`"function_call_output"`)) && !bytes.Contains(body, []byte(`\u`)) && !bytes.Contains(body, reasoningKeyBytes) {
		return body
	}
	var payload map[string]any
	if json.Unmarshal(body, &payload) != nil || payload == nil {
		return body
	}
	changed := false
	if _, ok := payload["promptCacheKey"]; ok {
		delete(payload, "promptCacheKey")
		changed = true
	}
	if reasoning, ok := payload["reasoning"].(map[string]any); ok {
		if effort, ok := reasoning["effort"]; ok && disabledReasoningEffort(effort) {
			delete(reasoning, "effort")
			changed = true
		}
	}
	if needModel {
		payload["model"] = upstreamModel
		changed = true
	}
	if normalizeResponsesFunctionCallOutputs(payload) {
		changed = true
	}
	if !changed {
		return body
	}
	rewritten, err := json.Marshal(payload)
	if err != nil {
		return body
	}
	return rewritten
}

// rewriteOpenAIBody applies the built-in request-body rewrites for the OpenAI
// wire format in a single JSON pass: router-reserved extension fields are
// stripped, stream_options.include_usage is injected when stream is true, and
// the top-level model is rewritten to upstreamModel when it differs from the
// requested model. When no rewrite applies the original slice is returned
// untouched, so a clean request body is never parsed or re-encoded.
func rewriteOpenAIBody(body []byte, upstreamModel, requestedModel string, stream bool) []byte {
	needModel := upstreamModel != "" && upstreamModel != requestedModel
	if !stream && !needModel && !bytes.Contains(body, gatewayExtensionKeyBytes) && !bytes.Contains(body, reasoningEffortKeyBytes) && !bytes.Contains(body, []byte(`\u`)) {
		return body
	}
	var payload map[string]json.RawMessage
	if json.Unmarshal(body, &payload) != nil || payload == nil {
		return body
	}
	effort, hasEffort := payload["reasoning_effort"]
	dropEffort := hasEffort && disabledReasoningEffort(effort)
	if _, extension := payload["promptCacheKey"]; !stream && !needModel && !extension && !dropEffort {
		return body
	}
	delete(payload, "promptCacheKey")
	if dropEffort {
		delete(payload, "reasoning_effort")
	}
	if stream {
		var options map[string]json.RawMessage
		if raw := payload["stream_options"]; len(raw) > 0 && json.Unmarshal(raw, &options) == nil && options != nil {
			options["include_usage"] = json.RawMessage(`true`)
			payload["stream_options"], _ = json.Marshal(options)
		} else {
			payload["stream_options"] = json.RawMessage(`{"include_usage":true}`)
		}
	}
	if needModel {
		payload["model"], _ = json.Marshal(upstreamModel)
	}
	out, err := json.Marshal(payload)
	if err != nil {
		return body
	}
	return out
}

func resolveGatewayMaxTokens(maxTokens int) (int, bool) {
	if maxTokens > maxGatewayMaxTokens {
		return 0, false
	}
	if maxTokens <= 0 {
		return defaultGatewayMaxTokens, true
	}
	return maxTokens, true
}

func gatewayReasoningEfforts(model string, raw []byte) (map[string]any, bool) {
	if len(raw) > 0 && string(raw) != "null" {
		var value map[string]any
		if json.Unmarshal(raw, &value) == nil {
			if levels, ok := value["supported_levels"].([]any); ok && len(levels) > 0 {
				return value, true
			}
		}
	}
	levels, ok := commandCodeReasoningEfforts[model]
	if !ok || len(levels) == 0 {
		return nil, false
	}
	supported := make([]string, 0, len(levels))
	for level := range levels {
		if level != "none" && level != "off" {
			supported = append(supported, level)
		}
	}
	if len(supported) == 0 {
		return nil, false
	}
	sort.Strings(supported)
	return map[string]any{"supported_levels": supported}, true
}

func (s *Service) models(w http.ResponseWriter, r *http.Request) {
	key := r.Context().Value(contextKey{}).(keyContext)
	// Only models served by a channel the caller may use are listed: the key's
	// bound group when set, otherwise the groups the user belongs to, plus any
	// channel restricted to the caller alone. Public and ungrouped channels are
	// not exposed to callers.
	rows, err := s.db.Query(r.Context(), `select available.model,coalesce(metadata.name,''),coalesce(metadata.owned_by,''),metadata.context_window,metadata.max_output_tokens,coalesce(metadata.input_modalities,'{}'),coalesce(metadata.output_modalities,'{}'),metadata.reasoning_efforts,metadata.api_capabilities,coalesce(metadata.requires_data_transfer_consent,false) from (
		select jsonb_array_elements_text(c.models) as model from channels c where c.enabled and not c.auto_disabled and (not c.shared_data_only or $3) and (c.api_key <> '' or exists(select 1 from channel_api_keys ak where ak.channel_id=c.id and ak.enabled and ak.key_encrypted <> '')) and (
			($2<>'' and (exists(select 1 from channel_groups cg where cg.channel_id=c.id and cg.group_id=nullif($2,'')::uuid) or c.user_id=$1))
			or ($2='' and (exists(select 1 from channel_groups cg join user_groups ug on ug.group_id=cg.group_id where cg.channel_id=c.id and ug.user_id=$1) or c.user_id=$1))
		)
		union
		select m.public_model as model from model_routes m join channels c on c.id=m.channel_id where m.enabled and not m.hidden and c.enabled and not c.auto_disabled and (not c.shared_data_only or $3) and (c.api_key <> '' or exists(select 1 from channel_api_keys ak where ak.channel_id=c.id and ak.enabled and ak.key_encrypted <> '')) and (
			($2<>'' and (exists(select 1 from channel_groups cg where cg.channel_id=c.id and cg.group_id=nullif($2,'')::uuid) or c.user_id=$1))
			or ($2='' and (exists(select 1 from channel_groups cg join user_groups ug on ug.group_id=cg.group_id where cg.channel_id=c.id and ug.user_id=$1) or c.user_id=$1))
		)
	) available left join model_catalog_metadata metadata on metadata.model=available.model order by available.model`, key.userID, key.groupID, key.dataUsageEnabled)
	if err != nil {
		writeError(w, 500, "internal_error", "query failed")
		return
	}
	defer rows.Close()
	seen := map[string]bool{}
	data := []map[string]any{}
	models := map[string]any{}
	for rows.Next() {
		var model, name, ownedBy string
		var contextWindow, maxOutputTokens *int64
		var inputModalities, outputModalities []string
		var reasoningEfforts, apiCapabilities []byte
		var requiresDataTransferConsent bool
		if err := rows.Scan(&model, &name, &ownedBy, &contextWindow, &maxOutputTokens, &inputModalities, &outputModalities, &reasoningEfforts, &apiCapabilities, &requiresDataTransferConsent); err != nil {
			continue
		}
		if seen[model] {
			continue
		}
		seen[model] = true
		if !modelAllowed(key.allowedModels, model) {
			continue
		}
		if strings.TrimSpace(name) == "" {
			name = model
		}
		if strings.TrimSpace(ownedBy) == "" {
			ownedBy = "xinghai"
		}
		if len(inputModalities) == 0 {
			inputModalities = []string{"text"}
		}
		if len(outputModalities) == 0 {
			outputModalities = []string{"text"}
		}
		item := map[string]any{"id": model, "object": "model", "created": 0, "owned_by": ownedBy, "name": name, "context_window": int64(0), "max_output_tokens": int64(0), "input_modalities": inputModalities, "output_modalities": outputModalities, "requires_data_transfer_consent": requiresDataTransferConsent}
		if contextWindow != nil {
			item["context_window"] = *contextWindow
		}
		if maxOutputTokens != nil {
			item["max_output_tokens"] = *maxOutputTokens
		}
		if value, ok := gatewayReasoningEfforts(model, reasoningEfforts); ok {
			item["reasoning_efforts"] = value
		}
		if len(apiCapabilities) > 0 && string(apiCapabilities) != "null" {
			var value map[string]any
			if json.Unmarshal(apiCapabilities, &value) == nil && len(value) > 0 {
				item["api_capabilities"] = value
			}
		}
		data = append(data, item)
		models[model] = item
	}
	if err := rows.Err(); err != nil {
		writeError(w, 500, "internal_error", "query failed")
		return
	}
	writeJSON(w, 200, map[string]any{"object": "list", "data": data, "models": models})
}

func (s *Service) readGatewayBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	return readRequestBodyLimited(w, r, s.requestBodyTimeout(r.Context()), positiveRequestLimit(s.cfg.GatewayMaxBodyBytes, defaultGatewayBodyMaxBytes))
}

// gatewayRequestScan carries the top-level request fields the gateway needs
// for pricing (thinking level, service tier). They are extracted in the same
// unmarshal pass as model/stream/max_tokens instead of re-parsing the whole
// body once per field.
type gatewayRequestScan struct {
	Model     string `json:"model"`
	Stream    bool   `json:"stream"`
	MaxTokens int    `json:"max_tokens"`
	// thinking/service-tier fields mirror requestThinkingLevel and
	// requestServiceTier so both can be filled by one unmarshal.
	ReasoningEffort json.RawMessage `json:"reasoning_effort"`
	Reasoning       struct {
		Effort string `json:"effort"`
	} `json:"reasoning"`
	Thinking struct {
		Level string `json:"level"`
		Type  string `json:"type"`
	} `json:"thinking"`
	ServiceTier string `json:"service_tier"`
}

// scanGatewayRequest parses the shared request fields in one pass. Invalid
// JSON returns the zero scan so callers keep their existing reject behavior.
func scanGatewayRequest(body []byte) gatewayRequestScan {
	var scan gatewayRequestScan
	_ = json.Unmarshal(body, &scan)
	return scan
}

// thinkingLevel returns the effective reasoning effort of the scan.
func (scan gatewayRequestScan) thinkingLevel() string {
	var effort string
	if len(scan.ReasoningEffort) > 0 {
		_ = json.Unmarshal(scan.ReasoningEffort, &effort)
	}
	for _, value := range []string{effort, scan.Reasoning.Effort, scan.Thinking.Level, scan.Thinking.Type} {
		if value = strings.ToLower(strings.TrimSpace(value)); value != "" && value != "none" && value != "off" {
			return value
		}
	}
	return ""
}

// serviceTier returns the non-default service tier of the scan, or "".
func (scan gatewayRequestScan) serviceTier() string {
	tier := strings.ToLower(strings.TrimSpace(scan.ServiceTier))
	if tier == "auto" || tier == "default" || tier == "" {
		return ""
	}
	return tier
}

func (scan gatewayRequestScan) resolveServiceTier(prices map[string]ServiceTierPrice) (tier string, strip bool) {
	tier = scan.serviceTier()
	if _, priced := prices[tier]; tier != "" && !priced {
		return "", true
	}
	return tier, false
}

func requestServiceTier(body []byte) string {
	return scanGatewayRequest(body).serviceTier()
}

func requestThinkingLevel(body []byte) string {
	return scanGatewayRequest(body).thinkingLevel()
}

func (s *Service) chatCompletions(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	body, err := s.readGatewayBody(w, r)
	if err != nil {
		s.rejectRequestBody(w, r, err, started)
		return
	}
	var request gatewayRequestScan
	if json.Unmarshal(body, &request) != nil {
		s.logReject(r.Context(), "", 400, "invalid_request", started)
		writeError(w, 400, "invalid_request", "model is required")
		return
	}
	request.Model = strings.TrimSpace(request.Model)
	if !validModelName(request.Model) {
		s.logReject(r.Context(), request.Model, 400, "invalid_request", started)
		writeError(w, 400, "invalid_request", "model must be 1-200 characters")
		return
	}
	if request.MaxTokens > maxGatewayMaxTokens {
		s.logReject(r.Context(), request.Model, 400, "invalid_request", started)
		writeError(w, 400, "invalid_request", "max_tokens must be at most 200000")
		return
	}
	key := r.Context().Value(contextKey{}).(keyContext)
	allowed, policyCtx := s.enforceContentPolicy(r.Context(), key, request.Model, "/v1/chat/completions", body)
	if !allowed {
		s.logReject(policyCtx, request.Model, http.StatusBadRequest, "content_policy_violation", started)
		writeError(w, http.StatusBadRequest, "content_policy_violation", "request content violates the content policy")
		return
	}
	r = r.WithContext(policyCtx)
	s.proxyScannedChat(w, r, body, request, time.Now(), nil, nil, nil, nil, nil, nil)
}

type responseTransform func([]byte) ([]byte, error)

type requestTransform func([]byte, string) []byte

type providerResponseTransform func([]byte, string) ([]byte, error)

type providerStreamTransform func(http.ResponseWriter, *http.Response, string) (streamStats, error)

// reasoningProvider reports whether a channel routes DeepSeek-style
// reasoning_content verbatim. Only the DeepSeek thinking mode requires the
// reasoning text of a prior assistant turn to be passed back unchanged; every
// other provider (including OpenCode Go) follows OpenAI behavior and drops it.
func reasoningProvider(provider string) bool {
	return provider == "deepseek" || provider == "commandcode"
}

// responsesPassthroughEnabled reports whether an upstream of the given format
// receives OpenAI Responses requests verbatim at /v1/responses.
func responsesPassthroughEnabled(upstreamFormat string) bool {
	return upstreamFormat == "openai"
}

func responsesFallbackStatus(status int) bool {
	return status == http.StatusNotFound || status == http.StatusMethodNotAllowed || status == http.StatusUnsupportedMediaType || status == http.StatusNotImplemented
}

// resolveUpstreamFormat uses an explicit channel format when configured; an empty
// value keeps the provider's native default.
func resolveUpstreamFormat(provider, configured string) string {
	if configured = strings.TrimSpace(configured); configured != "" {
		return configured
	}
	switch provider {
	case "openai", "minimax":
		return "openai"
	case "openai_chat":
		return "openai_chat"
	case "anthropic":
		return "anthropic"
	case "commandcode":
		return "commandcode"
	case "jev":
		return "jev"
	default:
		return "openai_chat"
	}
}

func upstreamFormatOnly(ctx context.Context) string {
	format, _ := ctx.Value(upstreamFormatOnlyKey{}).(string)
	return format
}

type upstreamPathKey struct{}

func upstreamPathFromContext(ctx context.Context) string {
	path, _ := ctx.Value(upstreamPathKey{}).(string)
	return path
}

func upstreamRequestPath(rawURL, fallback string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Path == "" {
		return fallback
	}
	return parsed.Path
}

func channelMatchesUpstreamFormat(required, actual string) bool {
	if required != "" {
		return actual == required
	}
	return actual != "jev"
}

// streamStats carries the token counts extracted from an SSE stream's usage
// events. These are used to bill streaming requests after the stream closes.
type streamStats struct {
	prompt, cached, completion int
	facts                      UsageFacts
	usageReported              bool
	usageComplete              bool
	promptReported             bool
	completionReported         bool
}

type streamTransform func(http.ResponseWriter, *http.Response) (streamStats, error)

// logReject records an authenticated gateway request that was rejected before any
// upstream attempt, so the request log covers every call, not just ones that
// reached a channel. Requests without key context (unauthenticated) are skipped.
func (s *Service) logReject(ctx context.Context, model string, status int, code string, started time.Time) {
	key, ok := ctx.Value(contextKey{}).(keyContext)
	if !ok {
		return
	}
	s.logRequest(ctx, key, 0, "", model, status, 0, 0, 0, time.Since(started), code, "")
}

func (s *Service) proxyChatCompletions(w http.ResponseWriter, r *http.Request, body []byte, model string, stream bool, maxTokens int, transform responseTransform, streamFn streamTransform, requestFn requestTransform, providerTransform providerResponseTransform, providerStreamFn providerStreamTransform, responsesBody []byte) {
	started := time.Now()
	scan := scanGatewayRequest(body)
	scan.Model, scan.Stream, scan.MaxTokens = model, stream, maxTokens
	s.proxyScannedChat(w, r, body, scan, started, transform, streamFn, requestFn, providerTransform, providerStreamFn, responsesBody)
}

func (s *Service) proxyScannedChat(w http.ResponseWriter, r *http.Request, body []byte, requestScan gatewayRequestScan, started time.Time, transform responseTransform, streamFn streamTransform, requestFn requestTransform, providerTransform providerResponseTransform, providerStreamFn providerStreamTransform, responsesBody []byte) {
	ctx := r.Context()
	key := ctx.Value(contextKey{}).(keyContext)
	model, stream, maxTokens := requestScan.Model, requestScan.Stream, requestScan.MaxTokens
	if !modelAllowed(key.allowedModels, model) {
		s.logReject(ctx, model, http.StatusForbidden, "model_not_allowed", started)
		writeError(w, http.StatusForbidden, "model_not_allowed", "this API key is not allowed to use this model")
		return
	}
	if maxTokens > maxGatewayMaxTokens {
		s.logReject(ctx, model, 400, "invalid_request", started)
		writeError(w, 400, "invalid_request", "max_tokens must be at most 200000")
		return
	}
	preflight := s.gatewayPreflight(ctx, key, model)
	if preflight.consentErr != nil {
		s.logReject(ctx, model, http.StatusInternalServerError, "internal_error", started)
		writeError(w, http.StatusInternalServerError, "internal_error", "could not verify data transfer consent")
		return
	}
	if preflight.needsConsent {
		s.logReject(ctx, model, http.StatusForbidden, "data_transfer_consent_required", started)
		writeError(w, http.StatusForbidden, "data_transfer_consent_required", "please accept the data transfer terms before using this model")
		return
	}
	imageOptions := imageGatewayOptionsFromContext(ctx)
	mediaOptions := mediaOptionsFromContext(ctx)
	if mediaOptions.kind != "" {
		imageOptions.path, imageOptions.contentType = mediaOptions.path, mediaOptions.contentType
	}
	if preflight.quotaErr != nil {
		s.logReject(ctx, model, 429, "quota_exceeded", started)
		writeError(w, 429, "quota_exceeded", "request quota exceeded")
		return
	}
	if preflight.subscriptionErr != nil {
		s.logReject(ctx, model, http.StatusServiceUnavailable, "subscription_unavailable", started)
		writeError(w, http.StatusServiceUnavailable, "subscription_unavailable", "could not verify subscription coverage")
		return
	}
	subscriptionAccess := preflight.subscription
	// Pricing and the group multiplier are read once and reused by reservation and
	// settlement, which previously repeated the same two lookups.
	pricing := freezePricing(s.pricingFor(ctx, model), started)
	pricing.thinkingLevel = requestScan.thinkingLevel()
	var stripServiceTier bool
	pricing.serviceTier, stripServiceTier = requestScan.resolveServiceTier(pricing.serviceTiers)
	if _, err := calculateBill(UsageFacts{}, pricing, 1); err != nil {
		s.logReject(ctx, model, 402, "pricing_unavailable", started)
		writeError(w, 402, "pricing_unavailable", "no enabled pricing rule for this model")
		return
	}
	if imageOptions.image {
		pricing.billingMode = "image"
		if _, err := calculateBill(imageOptions.reservationFacts(), pricing, 1); err != nil {
			s.logReject(ctx, model, 402, "pricing_unavailable", started)
			writeError(w, 402, "pricing_unavailable", "no matching image price for the requested size and quality")
			return
		}
	}
	groupMultiplier := s.groupMultiplierFor(ctx, key.groupID)
	var mediaQuote BillingSnapshot
	if mediaOptions.kind != "" {
		reservationFacts, quoteErr := mediaOptions.reservationFacts(pricing)
		if quoteErr == nil {
			mediaQuote, quoteErr = calculateBill(reservationFacts, pricing, groupMultiplier)
		}
		if quoteErr != nil {
			s.logReject(ctx, model, 402, "pricing_unavailable", started)
			writeError(w, 402, "pricing_unavailable", "no matching media price is configured")
			return
		}
	}
	ctx = context.WithValue(ctx, subscriptionCoveredKey{}, subscriptionAccess)
	if !subscriptionAccess.Covered && subscriptionAccess.OveragePolicy != "allow_wallet" {
		s.logReject(ctx, model, 402, "subscription_quota_exceeded", started)
		writeError(w, 402, "subscription_quota_exceeded", "subscription period quota exhausted")
		return
	}
	leaseCtx, releaseConcurrency, blockedScope, concurrencyErr := s.acquireRequestConcurrency(ctx, key)
	if concurrencyErr != nil {
		s.logReject(ctx, model, 503, "concurrency_unavailable", started)
		writeError(w, 503, "concurrency_unavailable", "could not enforce concurrency limits")
		return
	}
	if blockedScope != "" {
		code := blockedScope + "_concurrency_exceeded"
		s.logReject(ctx, model, 429, code, started)
		writeError(w, 429, code, blockedScope+" concurrency limit exceeded")
		return
	}
	defer releaseConcurrency()
	ctx = leaseCtx
	var reserved reservation
	if !subscriptionAccess.Covered {
		var err error
		if mediaOptions.kind != "" {
			reserved, err = s.reserveAmount(ctx, key, model, mediaQuote.Cost)
		} else if imageOptions.image {
			var bill BillingSnapshot
			bill, err = calculateBill(imageOptions.reservationFacts(), pricing, groupMultiplier)
			if err == nil {
				reserved, err = s.reserveAmount(ctx, key, model, bill.Cost)
			}
		} else {
			reserved, err = s.reserveUsage(ctx, key, model, len(body), maxTokens, pricing, groupMultiplier)
		}
		if err != nil {
			if errors.Is(err, errPricingUnavailable) {
				s.logReject(ctx, model, 402, "pricing_unavailable", started)
				writeError(w, 402, "pricing_unavailable", "no enabled pricing rule for this model")
				return
			}
			var available float64
			var updatedAt time.Time
			if s.db.QueryRow(ctx, `select balance-reserved,updated_at from user_wallets where user_id=$1`, key.userID).Scan(&available, &updatedAt) == nil && available <= 0 {
				s.notifyQuotaExhausted(ctx, key.userID, "wallet", updatedAt.UTC().Format(time.RFC3339Nano))
			}
			s.logReject(ctx, model, 402, "insufficient_quota", started)
			writeError(w, 402, "insufficient_quota", "insufficient balance for this request")
			return
		}
	}
	defer func() { s.releaseReservation(ctx, key, reserved) }()
	stopTracking := s.trackActiveUsage(requestID(ctx), key.workspaceID, key.userID, key.keyName, model)
	defer stopTracking()
	channels, err := s.channelsForModel(ctx, key, model)
	if err != nil {
		if errors.Is(err, errChannelCredentials) {
			s.logRequest(ctx, key, 0, "", model, 503, 0, 0, 0, time.Since(started), "channel_credentials", "channel credentials unavailable")
			log.Printf("gateway: model %q has enabled channels but no usable credentials (ENCRYPTION_KEY mismatch or missing keys)", model)
			writeError(w, 503, "credential_unavailable", "enabled channels for this model have no usable credentials")
			return
		}
		if !errors.Is(err, errInvalid) {
			log.Printf("gateway: channel lookup for model %q failed: %v", model, err)
			s.logRequest(ctx, key, 0, "", model, 503, 0, 0, 0, time.Since(started), "channel_lookup_failed", "channel lookup failed; no upstream request was attempted")
			writeError(w, 503, "channel_lookup_failed", "could not look up channels for this model")
			return
		}
		s.logRequest(ctx, key, 0, "", model, 503, 0, 0, 0, time.Since(started), "no_channel", "no usable channel supports this model; no upstream request was attempted; check model names/routes, enabled channels, and the API key group or assigned user")
		writeError(w, 503, "model_unavailable", "no usable channel supports this model")
		return
	}
	reliability := s.reliabilitySettings(ctx)
	requestContext := ctx
	baseClient := s.httpClient
	if stream {
		baseClient = s.streamClient
	}
	if baseClient == nil {
		baseClient = http.DefaultClient
	}
	accept := "application/json"
	if mediaOptions.kind == "speech" {
		accept = "audio/*, application/octet-stream"
	}
	if stream {
		accept = "text/event-stream"
	}
	var resp *http.Response
	var lastUpstreamStatus int
	var lastUpstreamBody []byte
	var lastUpstreamContentType string
	var lastUpstreamHeaders http.Header
	var lastUpstreamPassthrough bool
	var lastUpstreamDirectResponses bool
	var lastUpstreamChannel channel
	var lastUpstreamPath string
	var ch channel
	var selectedDirectResponses bool
	var selectedPassthrough bool
	formatMatched := false
	prefill := ""
	failCode := "upstream_unreachable"
	failDetail := failCode
	// channelsForModel already returns only channels of the key's own group
	// context, so every candidate is in-group and retries can never spill onto
	// channels belonging to another group.
	retryChannels := channels
	// The retry order of a conversation follows its affinity: the channel that
	// served an earlier turn is tried first, whatever its provider, because it
	// already cached the conversation's prompt prefix, and the channels without
	// affinity for the session stay behind it as the fallback. Only a
	// conversation that is recognized again on its next turn is pinned; a
	// request-scoped identity has no next turn to serve. The OpenCode session
	// header is forwarded upstream below.
	affinity := sessionAffinityKey{userID: key.userID, groupID: key.groupID, model: model}
	identity := requestSessionID(ctx, r, body, key.userID)
	if mediaOptions.kind != "" {
		identity.stable = false
	}
	var affinityChannelID int64
	if identity.stable {
		affinity.session = identity.session
		if len(retryChannels) > 1 {
			pinned, _ := s.sessionAffinity.get(affinity)
			affinityChannelID = pinned.channelID
		}
		retryChannels = s.applySessionAffinity(affinity, retryChannels)
	}
	// Keep the runtime bounded even if an old or manually modified database row
	// contains a value outside the API validation range.
	retryCount := reliability.RetryCount
	if retryCount < 0 {
		retryCount = 0
	} else if retryCount > 10 {
		retryCount = 10
	}
	nativeOnly, _ := ctx.Value(responsesNativeOnlyKey{}).(bool)
	requiredUpstreamFormat := upstreamFormatOnly(ctx)
	nativeAttempted := false
	responseChatFallback := make(map[int64]bool)
	// The channel lease for the attempt that is currently in flight. It is
	// released when the loop moves to another candidate, or at handler return,
	// which keeps the slot held for as long as the upstream exchange lasts —
	// streaming responses included.
	var releaseChannelLease func()
	defer func() {
		if releaseChannelLease != nil {
			releaseChannelLease()
			releaseChannelLease = nil
		}
	}()
	channelBusySeen := false
tryChannels:
	for pass := 0; pass <= retryCount; pass++ {
		for i := 0; i < len(retryChannels); i++ {
			ch = retryChannels[i]
			if releaseChannelLease != nil {
				releaseChannelLease()
				releaseChannelLease = nil
			}
			forceChatFallback := responseChatFallback[ch.id]
			overrides := ch.overrides
			if imageOptions.path != "" {
				overrides = overrides.withoutServiceTier()
			}
			if imageOptions.image && (ch.provider == "anthropic" || ch.provider == "commandcode" || ch.upstreamFormat == "anthropic" || ch.upstreamFormat == "commandcode" || imageBillingOverrides(overrides)) {
				continue
			}
			if mediaOptions.minimaxNative && ch.provider != "minimax" {
				continue
			}
			upstreamFormat := resolveUpstreamFormat(ch.provider, ch.upstreamFormat)
			if mediaOptions.kind != "" && (upstreamFormat == "anthropic" || upstreamFormat == "commandcode" || upstreamFormat == "jev" || len(overrides.Set) != 0 || len(overrides.Delete) != 0) {
				continue
			}
			if !channelMatchesUpstreamFormat(requiredUpstreamFormat, upstreamFormat) {
				continue
			}
			formatMatched = true
			if s.checkChannelQuota(ctx, ch.id, model) != nil {
				continue
			}
			if forceChatFallback {
				upstreamFormat = "openai_chat"
			}
			if imageOptions.path != "" {
				upstreamFormat = "openai"
			}
			directResponses := responsesBody != nil && responsesPassthroughEnabled(upstreamFormat)
			passthrough := upstreamFormat == "jev"
			if nativeOnly && !directResponses {
				continue
			}
			attemptCtx, releaseAttempt, channelBusy, channelErr := s.acquireChannelConcurrency(ctx, ch)
			if channelErr != nil {
				s.logReject(ctx, model, 503, "concurrency_unavailable", started)
				writeError(w, 503, "concurrency_unavailable", "could not enforce concurrency limits")
				return
			}
			if channelBusy {
				nativeAttempted = nativeAttempted || directResponses
				channelBusySeen = true
				continue
			}
			releaseChannelLease = releaseAttempt
			selectedDirectResponses = directResponses
			selectedPassthrough = passthrough
			upstreamPath := channelUpstreamPath(ch.provider, ch.upstreamPath)
			if imageOptions.path != "" {
				upstreamPath = imageOptions.path
			} else if directResponses && upstreamPath == "" {
				upstreamPath = "/v1/responses"
			} else if passthrough && upstreamPath == "" {
				upstreamPath = "/v1/systemone"
			} else if upstreamPath == "" {
				if upstreamFormat == "anthropic" {
					upstreamPath = "/v1/messages"
				} else if upstreamFormat == "commandcode" {
					upstreamPath = commandCodeGeneratePath
				} else {
					upstreamPath = "/v1/chat/completions"
				}
			}
			upstreamURL := ch.baseURL + upstreamPath
			upstreamContentType := "application/json"
			var upstreamBody []byte
			if directResponses {
				upstreamBody = rewriteResponsesBody(responsesBody, ch.upstreamModel, model)
			} else {
				upstreamBody = body
				if imageOptions.path != "" {
					upstreamContentType = imageOptions.contentType
					if ch.upstreamModel != "" && ch.upstreamModel != model {
						if strings.HasPrefix(imageOptions.contentType, "multipart/form-data") {
							upstreamBody, upstreamContentType = rewriteMultipartModel(upstreamBody, imageOptions.contentType, ch.upstreamModel)
						} else if mediaOptions.minimaxNative {
							upstreamBody = rewriteJEVBody(upstreamBody, ch.upstreamModel, model)
						} else {
							upstreamBody = rewriteJSONModel(upstreamBody, ch.upstreamModel)
						}
					}
				} else if passthrough {
					upstreamBody = rewriteJEVBody(upstreamBody, ch.upstreamModel, model)
				} else {
					// Apply the built-in rewrites in one JSON pass instead of
					// unmarshalling and re-encoding the body up to three times.
					injectStreamUsage := stream && upstreamFormat != "anthropic" && upstreamFormat != "commandcode"
					upstreamBody = rewriteOpenAIBody(body, ch.upstreamModel, model, injectStreamUsage)
				}
				if upstreamFormat == "anthropic" {
					var prefillText string
					upstreamBody, prefillText, err = openAIRequestToAnthropic(upstreamBody)
					if err != nil {
						continue
					}
					prefill = prefillText
				}
				if upstreamFormat == "commandcode" {
					upstreamBody, err = commandCodeBodyFromOpenAI(upstreamBody, commandCodeWorkingDir)
					if err != nil {
						continue
					}
				}
				if requestFn != nil {
					upstreamBody = requestFn(upstreamBody, ch.provider)
				}
			}
			if stripServiceTier {
				overrides.Delete = append([]string{"service_tier"}, overrides.Delete...)
			}
			if passthrough {
				upstreamBody = applyJEVRequestOverrides(upstreamBody, overrides)
			} else {
				upstreamBody = applyRequestOverrides(upstreamBody, overrides)
			}
			if mediaOptions.kind == "video" && ch.provider == "minimax" {
				upstreamModel := ch.upstreamModel
				if upstreamModel == "" {
					upstreamModel = model
				}
				upstreamBody, err = miniMaxVideoBody(upstreamBody, upstreamContentType, mediaOptions.minimaxNative, upstreamModel)
				if err != nil {
					s.logReject(ctx, model, http.StatusBadRequest, "invalid_request", started)
					writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
					return
				}
				upstreamContentType = "application/json"
				upstreamURL = strings.TrimRight(ch.baseURL, "/") + minimaxVideoPath
			}
			upstreamReq, requestErr := http.NewRequestWithContext(attemptCtx, http.MethodPost, upstreamURL, bytes.NewReader(upstreamBody))
			if requestErr != nil {
				continue
			}
			if upstreamFormat == "anthropic" {
				upstreamReq.Header.Set("X-API-Key", ch.apiKey)
				upstreamReq.Header.Set("Anthropic-Version", "2023-06-01")
			} else if upstreamFormat == "commandcode" {
				upstreamReq.Header.Set("Authorization", "Bearer "+ch.apiKey)
				upstreamReq.Header.Set("x-command-code-version", commandCodeCLIVersion)
				upstreamReq.Header.Set("x-cli-environment", "production")
				upstreamReq.Header.Set("x-project-slug", commandCodeProjectSlug(commandCodeWorkingDir))
				upstreamReq.Header.Set("x-taste-learning", "true")
				upstreamReq.Header.Set("x-co-flag", "false")
			} else {
				upstreamReq.Header.Set("Authorization", "Bearer "+ch.apiKey)
			}
			if ch.provider == "opencode_go" {
				upstreamReq.Header.Set("x-opencode-session", opencodeSessionID(requestContext, affinity.session))
			}
			upstreamReq.Header.Set("Content-Type", upstreamContentType)
			upstreamReq.Header.Set("Accept", accept)
			if len(ch.uaPool) > 0 {
				if ua := ch.pickUA(uaSeed(requestContext, ch.id)); ua != "" {
					upstreamReq.Header.Set("User-Agent", ua)
				}
			}
			if directResponses {
				nativeAttempted = true
			}
			ctx = context.WithValue(ctx, upstreamPathKey{}, upstreamRequestPath(upstreamURL, upstreamPath))
			client := channelProxyClient(baseClient, ch.proxy)
			resp, err = client.Do(upstreamReq)
			if err != nil {
				if code, detail, ok := classifyContextError(err); ok {
					// The client hung up or the request timeout elapsed: retrying
					// other channels cannot help, and a healthy channel must not be
					// counted as failed for a problem that is not its fault.
					failCode, failDetail = code, detail
					break tryChannels
				}
			} else if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				// A successful response is the selected upstream. Previously it fell
				// through into the shared failure path, so the gateway consumed the
				// response body, logged completion_tokens=0, and returned a rewritten
				// "no channel" error despite the upstream having returned valid usage.
				break tryChannels
			}
			nonRetryable := mediaOptions.kind == "video"
			if err == nil && !nativeOnly && directResponses && responsesBody != nil && !forceChatFallback && ch.upstreamPath == "" && responsesFallbackStatus(resp.StatusCode) {
				resp.Body.Close()
				resp = nil
				responseChatFallback[ch.id] = true
				i--
				continue
			}
			if err == nil && !reliability.retryable(resp.StatusCode) && !(affinityChannelID != 0 && ch.id == affinityChannelID && len(retryChannels) > 1) {
				// The upstream status is not configured as retryable, so retrying
				// other channels cannot help. The failure is still counted and the
				// auto-disable rules still apply, so fall through to the shared
				// failure handling below and break the retry loop afterwards.
				nonRetryable = true
			}
			failureReason := "upstream_unreachable"
			failDetail = failureReason
			if err != nil {
				failDetail = adminErrorDetail(err.Error(), ch.apiKey)
			}
			if err == nil {
				failureReason = "upstream_status_" + strconv.Itoa(resp.StatusCode)
				// Retain the latest upstream response so a retry exhaustion can relay it
				// directly instead of replacing it with a generic gateway error.
				bodyPeek, readErr := io.ReadAll(io.LimitReader(resp.Body, maxUpstreamResponseBody))
				contentType := resp.Header.Get("Content-Type")
				resp.Body.Close()
				if readErr != nil {
					if code, detail, ok := classifyContextError(readErr); ok {
						failCode, failDetail = code, detail
						resp = nil
						break tryChannels
					}
				}
				lastUpstreamStatus = resp.StatusCode
				lastUpstreamBody = bodyPeek
				lastUpstreamContentType = contentType
				lastUpstreamHeaders = resp.Header.Clone()
				lastUpstreamPassthrough = passthrough
				lastUpstreamDirectResponses = directResponses
				lastUpstreamChannel = ch
				lastUpstreamPath = upstreamPathFromContext(ctx)
				if readErr == nil {
					failDetail = failureReason + ": " + string(bodyPeek)
					if reliability.autoDisableStatus(resp.StatusCode) || reliability.autoDisableKeyword(string(bodyPeek)) {
						s.autoDisableChannel(ctx, ch.id, ch.keyID, failureReason)
					}
				}
				resp = nil
			}
			s.channelFailed(ctx, ch.id, ch.keyID, failureReason)
			// Retries rotate to the next credential in priority order so a
			// multi-key channel is not replayed with the same key.
			retryChannels[i].rotateKey()
			if nonRetryable {
				break tryChannels
			}
		}
	}
	if resp == nil {
		prompt := len(body) / 3
		if failCode == "request_timeout" || failCode == "client_canceled" {
			s.logRequest(ctx, key, ch.id, ch.keyID, model, 502, prompt, 0, prompt, time.Since(started), failCode, failDetail)
			writeError(w, 502, "upstream_error", failDetail)
			return
		}
		if nativeOnly && !nativeAttempted && lastUpstreamStatus == 0 {
			s.logRequest(ctx, key, 0, "", model, 503, prompt, 0, prompt, time.Since(started), "responses_unsupported", "no channel supports native Responses requests")
			writeError(w, http.StatusServiceUnavailable, "responses_unsupported", "no channel supports native Responses requests")
			return
		}
		if requiredUpstreamFormat != "" && !formatMatched && lastUpstreamStatus == 0 {
			s.logRequest(ctx, key, 0, "", model, http.StatusServiceUnavailable, prompt, 0, prompt, time.Since(started), "upstream_format_unavailable", "no channel supports the requested upstream format")
			writeError(w, http.StatusServiceUnavailable, "upstream_format_unavailable", "no channel supports the requested upstream format")
			return
		}
		if lastUpstreamStatus != 0 {
			status := lastUpstreamStatus
			detail := string(lastUpstreamBody)
			s.logRequest(context.WithValue(ctx, upstreamPathKey{}, lastUpstreamPath), key, lastUpstreamChannel.id, lastUpstreamChannel.keyID, model, status, prompt, 0, prompt, time.Since(started), errorCode(status), adminErrorDetail(detail, lastUpstreamChannel.apiKey))
			clientBody := lastUpstreamBody
			if !lastUpstreamDirectResponses && !lastUpstreamPassthrough {
				clientBody = []byte(s.clientUpstreamError(ctx, detail, reliability))
			}
			if lastUpstreamPassthrough && lastUpstreamHeaders != nil {
				copyResponseHeaders(w.Header(), lastUpstreamHeaders)
			} else {
				w.Header().Set("Content-Type", contentType(lastUpstreamContentType))
			}
			w.WriteHeader(status)
			_, _ = w.Write(clientBody)
			return
		}
		if channelBusySeen {
			s.logRequest(ctx, key, 0, "", model, 429, prompt, 0, prompt, time.Since(started), "channel_concurrency_limit", "every candidate channel is at its concurrency limit")
			writeError(w, 429, "channel_concurrency_exceeded", "all candidate channels are at their concurrency limit")
			return
		}
		s.logRequest(ctx, key, ch.id, ch.keyID, model, 502, prompt, 0, prompt, time.Since(started), failCode, failDetail)
		clientDetail := "all upstream channels failed"
		if failCode == "request_timeout" || failCode == "client_canceled" {
			clientDetail = failDetail
		}
		writeError(w, 502, "upstream_error", clientDetail)
		return
	}
	defer resp.Body.Close()
	storePrompt := func(tokens int) {
		if s.promptCache != nil && s.promptCache.enabled && mediaOptions.kind == "" && !imageOptions.image {
			s.promptCache.store(model, normalizedPrompt(body), int64(tokens))
		}
	}
	selectedFormat := resolveUpstreamFormat(ch.provider, ch.upstreamFormat)
	if stream && resp.StatusCode >= 200 && resp.StatusCode < 300 && isEventStreamContentType(resp.Header.Get("Content-Type")) {
		if selectedDirectResponses {
			copyResponseHeaders(w.Header(), resp.Header)
			if w.Header().Get("Cache-Control") == "" {
				w.Header().Set("Cache-Control", "no-cache")
			}
			if w.Header().Get("X-Accel-Buffering") == "" {
				w.Header().Set("X-Accel-Buffering", "no")
			}
		}
		var st streamStats
		firstToken := &firstTokenTracker{started: started}
		firstTokenWriter := newFirstTokenWriter(w, firstToken)
		w = firstTokenWriter
		cacheEnabled := key.dataUsageEnabled && s.conversationCacheSettings(ctx).Enabled

		capture := newStreamCaptureWriter(w, cacheEnabled)
		w = capture
		var streamErr error
		if selectedDirectResponses {
			st, streamErr = streamResponseDirect(w, resp)
		} else if providerStreamFn != nil {
			st, streamErr = providerStreamFn(w, resp, ch.provider)
		} else if streamFn != nil {
			// streamFn is format-aware: it converts whatever the upstream actually
			// speaks (chat-completions chunks or Anthropic events) into the client
			// format. For Anthropic-to-Anthropic streams it falls back to relaying
			// the events verbatim.
			st, streamErr = streamFn(w, resp)
		} else if selectedFormat == "anthropic" {
			st, streamErr = streamAnthropicToOpenAI(w, resp, prefill)
		} else if selectedFormat == "commandcode" {
			st, streamErr = streamCommandCodeToOpenAI(w, resp)
		} else {
			st, streamErr = s.streamResponse(w, resp)
		}
		firstTokenWriter.finish()
		status := resp.StatusCode
		deliveredBytes := capture.deliveredBytes

		st.prompt, st.cached, st.completion = st.facts.LegacyTokens()
		total := st.prompt + st.completion
		var walletLog requestLogWrite
		code, detail := "", ""
		contextError := false
		if code, detail, contextError = classifyContextError(streamErr); !contextError {
			switch {
			case streamErr != nil && !capture.wrote && !capture.headerSent:
				// The stream failed before emitting anything: hand the client a clean error.
				code, detail = "upstream_stream_error", streamErr.Error()
			case !capture.wrote && !capture.headerSent:
				// The upstream accepted a 2xx streaming request but never sent a single byte.
				// Relaying that as an empty 200 confuses clients, so convert it into a 502.
				code, detail = "empty_upstream_response", "upstream returned an empty streaming response"
			case streamErr != nil:
				// Headers were already sent; the client saw a partial stream. Record the
				// failure but keep the original status because it is already dispatching.
				code, detail = "upstream_stream_error", streamErr.Error()
			}
		}
		if code != "" {
			if !capture.wrote && !capture.headerSent {
				status = 502
			}
			if st.prompt == 0 {
				st.prompt = len(body) / 3
				total = st.prompt + st.completion
			}
			s.logRequest(ctx, key, ch.id, ch.keyID, model, status, st.prompt, st.completion, total, time.Since(started), code, detail, firstToken.milliseconds())
			if !capture.wrote && !capture.headerSent {
				writeError(w, status, "upstream_error", s.clientUpstreamError(ctx, detail, reliability))
			}
			if !contextError {
				s.channelFailed(ctx, ch.id, ch.keyID, code)
			}
		} else {
			entry := newRequestLogWrite(ctx, key, ch.id, ch.keyID, model, status, st.prompt, st.completion, total, time.Since(started), "", "", firstToken.milliseconds())
			if st.usageComplete && !subscriptionAccess.Covered {
				walletLog = entry
			} else {
				s.writeRequestLog(ctx, entry)
			}
			if streamErr == nil {
				storePrompt(st.prompt)
			}
			s.channelSucceeded(ctx, ch.id, ch.keyID)
			if identity.stable {
				s.bindSessionChannel(affinity, ch)
			}
		}
		if !st.usageComplete {
			bill := incompleteStreamBill(st, pricing, groupMultiplier, deliveredBytes, code, subscriptionAccess)
			if subscriptionAccess.Covered && (code == "" || st.facts.HasUsage()) {
				s.settleSubscriptionBill(ctx, key, model, bill)
			} else {
				s.recordUnsettledUsage(ctx, key, model, bill)
			}
		} else if subscriptionAccess.Covered {
			s.settleSubscriptionFacts(ctx, key, model, st.facts, pricing, groupMultiplier)
		} else {
			reserved = s.settleWalletUsage(ctx, key, reserved, model, st.facts, pricing, groupMultiplier, walletLog)
		}
		// Only cache a stream that ran to completion. A stream interrupted by a
		// client disconnect or an upstream error is partial output and useless for
		// offline analysis, plus dropping it avoids recording half-sent turns.
		if cacheEnabled && !capture.cacheTruncated && streamErr == nil {
			s.storeConversationCache(ctx, key, model, true, body, capture.bytes(), status, time.Since(started).Milliseconds(), firstToken.milliseconds())
		}
		return
	}
	responseLimit := int64(maxUpstreamResponseBody)
	if mediaOptions.kind == "speech" {
		responseLimit = defaultImageBodyMaxBytes
	}
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, responseLimit+1))
	if err == nil && int64(len(responseBody)) > responseLimit {
		err = fmt.Errorf("upstream response exceeds size limit")
	}
	if err != nil {
		prompt := len(body) / 3
		code, detail, contextError := classifyContextError(err)
		if !contextError {
			code, detail = "upstream_read_error", err.Error()
		}
		s.logRequest(ctx, key, ch.id, ch.keyID, model, 502, prompt, 0, prompt, time.Since(started), code, detail)
		clientDetail := "could not read upstream response"
		if contextError {
			clientDetail = detail
		}
		writeError(w, 502, "upstream_error", clientDetail)
		if !contextError {
			s.channelFailed(ctx, ch.id, ch.keyID, "upstream_read_error")
		}
		return
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 && resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotModified && len(responseBody) == 0 {
		prompt := len(body) / 3
		s.logRequest(ctx, key, ch.id, ch.keyID, model, 502, prompt, 0, prompt, time.Since(started), "empty_upstream_response", "upstream returned an empty response")
		writeError(w, 502, "upstream_error", "upstream returned an empty response")
		s.channelFailed(ctx, ch.id, ch.keyID, "empty_upstream_response")
		return
	}
	facts := parseUsageFactsForFormat(responseBody, selectedFormat)
	if mediaOptions.kind != "" && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		facts, err = mediaOptions.responseFacts(responseBody, resp.Header.Get("Content-Type"), pricing)
		if err == nil {
			var actual BillingSnapshot
			actual, err = calculateBill(facts, pricing, groupMultiplier)
			if err == nil && actual.Cost > mediaQuote.Cost {
				err = fmt.Errorf("upstream media usage exceeds the reserved request limit")
			}
		}
		if err == nil && mediaOptions.kind == "video" {
			if ch.provider == "minimax" {
				responseBody, err = miniMaxCreatedVideo(responseBody)
			}
			if err == nil {
				responseBody, err = s.registerVideoTask(ctx, key, ch, model, responseBody)
			}
			if err == nil && mediaOptions.minimaxNative {
				var task struct {
					ID string `json:"id"`
				}
				_ = json.Unmarshal(responseBody, &task)
				responseBody, err = json.Marshal(map[string]string{"task_id": task.ID})
			}
		}
		if err != nil {
			s.logRequest(ctx, key, ch.id, ch.keyID, model, 502, 0, 0, 0, time.Since(started), "invalid_media_response", err.Error())
			writeError(w, 502, "upstream_error", "could not account for upstream media response")
			return
		}
	}
	if imageOptions.image && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		facts, err = imageResponseFacts(responseBody, imageOptions, facts)
		if err != nil {
			s.logRequest(ctx, key, ch.id, ch.keyID, model, 502, 0, 0, 0, time.Since(started), "invalid_image_response", err.Error())
			writeError(w, 502, "upstream_error", "upstream returned an invalid image response")
			return
		}
	}
	if selectedFormat == "anthropic" && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		responseBody, err = anthropicResponseToOpenAI(responseBody, prefill)
		if err != nil {
			s.logRequest(ctx, key, ch.id, ch.keyID, model, 502, 0, 0, 0, time.Since(started), "upstream_convert_error", err.Error())
			writeError(w, 502, "upstream_error", "could not convert upstream response")
			s.channelFailed(ctx, ch.id, ch.keyID, "upstream_convert_error")
			return
		}
	}
	if selectedFormat == "commandcode" && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		responseBody, err = commandCodeStreamToOpenAI(responseBody)
		if err != nil {
			s.logRequest(ctx, key, ch.id, ch.keyID, model, 502, 0, 0, 0, time.Since(started), "upstream_convert_error", err.Error())
			writeError(w, 502, "upstream_error", "could not convert upstream response")
			s.channelFailed(ctx, ch.id, ch.keyID, "upstream_convert_error")
			return
		}
	}
	prompt, _, completion := facts.LegacyTokens()
	total := prompt + completion
	detail := ""
	if resp.StatusCode >= 400 {
		detail = string(responseBody)
		if prompt == 0 && completion == 0 {
			prompt = len(body) / 3
			total = prompt
		}
	}
	entry := newRequestLogWrite(ctx, key, ch.id, ch.keyID, model, resp.StatusCode, prompt, completion, total, time.Since(started), errorCode(resp.StatusCode), detail, nil)
	success := resp.StatusCode >= 200 && resp.StatusCode < 300
	if !success || subscriptionAccess.Covered {
		s.writeRequestLog(ctx, entry)
	}
	if success {
		if subscriptionAccess.Covered {
			s.settleSubscriptionFacts(ctx, key, model, facts, pricing, groupMultiplier)
		} else {
			reserved = s.settleWalletUsage(ctx, key, reserved, model, facts, pricing, groupMultiplier, entry)
		}
		storePrompt(prompt)
		s.channelSucceeded(ctx, ch.id, ch.keyID)
		if identity.stable {
			s.bindSessionChannel(affinity, ch)
		}
		if selectedDirectResponses || selectedPassthrough {
			// Native Responses and JEV responses are already in the client-facing format.
		} else if providerTransform != nil {
			responseBody, err = providerTransform(responseBody, ch.provider)
			if err != nil {
				s.logRequest(ctx, key, ch.id, ch.keyID, model, 502, 0, 0, 0, time.Since(started), "upstream_convert_error", err.Error())
				writeError(w, 502, "upstream_error", "could not convert upstream response")
				return
			}
		} else if transform != nil {
			responseBody, err = transform(responseBody)
			if err != nil {
				s.logRequest(ctx, key, ch.id, ch.keyID, model, 502, 0, 0, 0, time.Since(started), "upstream_convert_error", err.Error())
				writeError(w, 502, "upstream_error", "could not convert upstream response")
				return
			}
		}
	} else if resp.StatusCode >= 400 {
		// Mirror the streaming path: real-request failures are counted and can
		// auto-disable the channel, so a persistently broken upstream is retired.
		// The body the client receives runs through the keyword/URL rewrites;
		// the request log keeps the original upstream text.
		failureReason := "upstream_status_" + strconv.Itoa(resp.StatusCode)
		if reliability.autoDisableStatus(resp.StatusCode) || reliability.autoDisableKeyword(detail) {
			s.autoDisableChannel(ctx, ch.id, ch.keyID, failureReason)
		}
		s.channelFailed(ctx, ch.id, ch.keyID, failureReason)
		if !selectedDirectResponses && !selectedPassthrough {
			responseBody = []byte(s.clientUpstreamError(ctx, detail, reliability))
		}
	}
	if selectedDirectResponses || selectedPassthrough {
		copyResponseHeaders(w.Header(), resp.Header)
	} else if mediaOptions.kind == "speech" && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.Header().Set("Cache-Control", "private, no-store")
	} else {
		w.Header().Set("Content-Type", contentType(resp.Header.Get("Content-Type")))
	}
	w.WriteHeader(resp.StatusCode)
	w.Write(responseBody)
	if mediaOptions.kind == "" {
		s.storeConversationCache(ctx, key, model, false, body, responseBody, resp.StatusCode, time.Since(started).Milliseconds(), nil)
	}
}

// reserveUsage holds the worst-case cost of a request before it is proxied. The whole
// hold — balance check, reserve update and ledger entry — is a single atomic statement:
// PostgreSQL re-evaluates the WHERE clause after taking the row lock, so concurrent
// requests for the same wallet still cannot overspend.
func (s *Service) reserveUsage(ctx context.Context, key keyContext, model string, bodyLen, maxTokens int, pricing pricingRule, groupMultiplier float64) (reservation, error) {
	resolved, ok := resolveGatewayMaxTokens(maxTokens)
	if !ok {
		return reservation{}, errInvalid
	}
	if !pricing.found {
		return reservation{}, errPricingUnavailable
	}
	amount, err := reservationAmount(bodyLen, resolved, pricing, groupMultiplier)
	if err != nil {
		return reservation{}, err
	}
	return s.reserveAmount(ctx, key, model, amount)
}

func (s *Service) reserveAmount(ctx context.Context, key keyContext, model string, amount float64) (reservation, error) {
	if amount == 0 {
		// Zero list prices are allowed only when an explicit enabled rule exists.
		return reservation{}, nil
	}
	if acquired, err := s.reservationWrites.acquire(ctx, key.userID); err != nil {
		return reservation{}, err
	} else if acquired {
		defer s.reservationWrites.release(key.userID)
	}
	id, _ := randomID()
	tag, err := s.db.Exec(ctx, `with held as (
		update user_wallets set reserved=reserved+$1,updated_at=now()
		where user_id=$2 and balance-reserved >= $1
		returning balance
	)
	insert into wallet_ledger(id,user_id,amount,balance_after,kind,request_id,note,settlement_status)
	select $3::uuid,$2,-$1,balance,'reservation',$4::text,$5::text,'not_applicable' from held`, amount, key.userID, id, requestID(ctx), model)
	if err != nil {
		return reservation{}, err
	}
	if tag.RowsAffected() == 0 {
		return reservation{}, errInvalid
	}
	return reservation{amount: amount}, nil
}

func pricingExchangeRate(pricing pricingRule) float64 {
	if pricing.exchangeRate > 0 {
		return pricing.exchangeRate
	}
	return 1
}

func usageCost(prompt, cached, completion int, input, cachedInput, output, multiplier, groupMultiplier float64) float64 {
	if multiplier < 0 {
		multiplier = 1
	}
	if groupMultiplier <= 0 {
		groupMultiplier = 1
	}
	nonCached := prompt - cached
	if nonCached < 0 {
		nonCached = 0
	}
	return (float64(nonCached)*input + float64(cached)*cachedInput + float64(completion)*output) / 1000000 * multiplier * groupMultiplier
}

// tieredUsageCost computes cost with tiered pricing: the total token count (prompt +
// completion) selects the active price band, then the standard formula applies.
func tieredUsageCost(prompt, cached, completion int, pricing pricingRule, input, cachedInput, output float64) float64 {
	multiplier := pricing.multiplier
	if multiplier < 0 {
		multiplier = 1
	}
	totalTokens := int64(prompt) + int64(completion)
	ti, tc, to := pricing.resolveTier(totalTokens, input, cachedInput, output)
	nonCached := prompt - cached
	if nonCached < 0 {
		nonCached = 0
	}
	return (float64(nonCached)*ti + float64(cached)*tc + float64(completion)*to) / 1000000 * multiplier
}

func clampCostToHold(cost, held float64) float64 {
	if cost < 0 {
		return 0
	}
	if held > 0 && cost > held {
		return held
	}
	return cost
}

// settleUsage records the actual call cost as pending. The estimated hold is replaced
// by the actual cost so concurrent requests remain protected until the daily debit runs.
func (s *Service) settleUsage(ctx context.Context, key keyContext, held reservation, model string, prompt, cached, completion int, pricing pricingRule, groupMultiplier float64) reservation {
	return s.settleUsageFacts(ctx, key, held, model, usageFactsFromLegacy(prompt, cached, completion, "upstream"), pricing, groupMultiplier)
}

func (s *Service) settleUsageFacts(ctx context.Context, key keyContext, held reservation, model string, facts UsageFacts, pricing pricingRule, groupMultiplier float64) reservation {
	return s.settleWalletUsage(ctx, key, held, model, facts, pricing, groupMultiplier, nil)
}

func (s *Service) settleWalletUsage(ctx context.Context, key keyContext, held reservation, model string, facts UsageFacts, pricing pricingRule, groupMultiplier float64, entry requestLogWrite) reservation {
	bill, err := calculateBill(facts, pricing, groupMultiplier)
	if err != nil {
		s.writeRequestLog(ctx, entry)
		bill.Status, bill.Error = "unpriced", err.Error()
		s.recordUnsettledUsage(ctx, key, model, bill)
		return held
	}
	if !facts.HasUsage() || bill.Status == "missing_usage" {
		s.writeRequestLog(ctx, entry)
		bill.Status = "missing_usage"
		s.recordUnsettledUsage(ctx, key, model, bill)
		return held
	}
	bill.Status = "settled"
	prompt, cached, completion := bill.Usage.LegacyTokens()
	ledgerID, _ := randomID()
	settlementID, _ := randomID()
	usageID, _ := randomID()
	settleCtx, cancel := detach(ctx, settlementTimeout)
	defer cancel()
	createdAt := time.Now().UTC()
	businessDate := walletBusinessDate(createdAt)
	for attempt := 0; attempt < 2; attempt++ {
		billJSON, _ := json.Marshal(bill)
		tag, err := s.writeWalletSettlement(settleCtx, key.userID, entry, `with existing as (
		select 1 from wallet_settlements where request_id=$5::text
	), settled as (
		update user_wallets set reserved=greatest(0,reserved-$2)+$1,updated_at=now()
		where user_id=$3 and reserved >= $2 and balance-reserved+$2 >= $1
		  and not exists (select 1 from existing)
		returning balance
	), settlement as (
		insert into wallet_settlements(id,ledger_id,user_id,request_id,business_date,amount)
		select $8::uuid,$4::uuid,$3,$5::text,$7::date,$1 from settled
		returning 1
	), ledger as (
		insert into wallet_ledger(id,user_id,amount,balance_after,kind,request_id,note,settlement_status,settlement_date)
		select $4::uuid,$3,-$1,balance,'charge',$5::text,$6::text,'pending',$7::date from settled
		where exists (select 1 from settlement)
	)
	insert into usage_records(id,request_id,user_id,api_key_id,model,prompt_tokens,cached_prompt_tokens,completion_tokens,cost,usage_facts,billing_snapshot,status)
	select $9::uuid,$5::text,$3,$10::uuid,$6::text,$11::int,$12::int,$13::int,$1,$14::jsonb->'usage',$14::jsonb,$15::text from settled
	where exists (select 1 from settlement)
	on conflict(request_id) do update set prompt_tokens=excluded.prompt_tokens,cached_prompt_tokens=excluded.cached_prompt_tokens,
		completion_tokens=excluded.completion_tokens,cost=excluded.cost,usage_facts=excluded.usage_facts,
		billing_snapshot=excluded.billing_snapshot,status=excluded.status
		where usage_records.status not in ('settled','subscription') and excluded.status in ('settled','subscription')`,
			bill.Amount, held.amount, key.userID, ledgerID, requestID(ctx), model, businessDate, settlementID, usageID, key.keyID, prompt, cached, completion, billJSON, bill.Status)
		entry = nil
		if err == nil && tag.RowsAffected() > 0 {
			return reservation{}
		}
		var alreadySettled bool
		if lookupErr := s.db.QueryRow(settleCtx, `select exists(select 1 from wallet_settlements where request_id=$1 and user_id=$2)`, requestID(ctx), key.userID).Scan(&alreadySettled); lookupErr == nil && alreadySettled {
			return reservation{}
		}
		if err == nil && attempt == 0 && held.amount > 0 && bill.Cost > held.amount {
			if capErr := bill.ApplyCap(held.amount); capErr == nil {
				continue
			}
		}
		log.Printf("settleUsageFacts failed request=%s: %v", requestID(ctx), err)
		bill.Status, bill.Error = "settlement_failed", "wallet settlement did not complete"
		s.recordUnsettledUsage(ctx, key, model, bill)
		return held
	}
	return held
}

// computeUsageCost returns the cost of a request under the active pricing rule,
// shared by the wallet settlement and the subscription-covered accounting path.
func computeUsageCost(prompt, cached, completion int, pricing pricingRule, groupMultiplier float64) float64 {
	if !pricing.found {
		return 0
	}
	// Apply time-based pricing, then tiered pricing for the actual token count.
	input, cachedInput, output := pricing.resolvePricing(time.Now())
	var cost float64
	if len(pricing.tiers) > 0 {
		cost = tieredUsageCost(prompt, cached, completion, pricing, input, cachedInput, output)
		if groupMultiplier > 0 {
			cost *= groupMultiplier
		}
	} else {
		cost = usageCost(prompt, cached, completion, input, cachedInput, output, pricing.multiplier, groupMultiplier)
	}
	return cost * pricingExchangeRate(pricing)
}

// settleSubscriptionUsage records the cost of a successful subscription-covered request
// without touching the wallet. The usage_records row feeds the per-period credit quota in
// subscriptionCoversModel, so a subscription's monthly credit cap counts what its requests
// would have cost under normal pricing.
func (s *Service) settleSubscriptionUsage(ctx context.Context, key keyContext, model string, prompt, cached, completion int, pricing pricingRule, groupMultiplier float64) {
	s.settleSubscriptionFacts(ctx, key, model, usageFactsFromLegacy(prompt, cached, completion, "upstream"), pricing, groupMultiplier)
}

func (s *Service) settleSubscriptionFacts(ctx context.Context, key keyContext, model string, facts UsageFacts, pricing pricingRule, groupMultiplier float64) {
	bill, err := calculateBill(facts, pricing, groupMultiplier)
	if err != nil {
		bill.Status, bill.Error = "unpriced", err.Error()
		bill.Cost, bill.Amount = 0, "0.00000000"
	} else if !facts.HasUsage() || bill.Status == "missing_usage" {
		bill.Status = "missing_usage"
	} else {
		bill.Status = "subscription"
	}
	s.settleSubscriptionBill(ctx, key, model, bill)
}

func (s *Service) settleSubscriptionBill(ctx context.Context, key keyContext, model string, bill BillingSnapshot) {
	cost := bill.Amount
	billJSON, _ := json.Marshal(bill)
	prompt, cached, completion := bill.Usage.LegacyTokens()
	// The covering subscription is resolved during the coverage check; its
	// per-period counters must be decremented once per settled request.
	access, _ := ctx.Value(subscriptionCoveredKey{}).(subscriptionAccess)
	usageID, _ := randomID()
	settleCtx, cancel := detach(ctx, settlementTimeout)
	defer cancel()
	// xmax = 0 marks the row this statement inserted rather than the row an
	// ON CONFLICT re-settle updated: a period quota must be spent once per
	// request, even when the first settle wrote a provisional unpriced status.
	_, err := s.db.Exec(settleCtx, `with inserted as (
		insert into usage_records(id,request_id,user_id,api_key_id,model,prompt_tokens,cached_prompt_tokens,completion_tokens,cost,usage_facts,billing_snapshot,status)
		values($1::uuid,$2::text,$3,$4::uuid,$5::text,$6::int,$7::int,$8::int,$9,$11::jsonb->'usage',$11::jsonb,$12)
		on conflict(request_id) do update set prompt_tokens=excluded.prompt_tokens,cached_prompt_tokens=excluded.cached_prompt_tokens,
			completion_tokens=excluded.completion_tokens,cost=excluded.cost,status=excluded.status,
			usage_facts=excluded.usage_facts,billing_snapshot=excluded.billing_snapshot
			where usage_records.status not in ('settled','subscription')
		returning (xmax = 0) as created
	), fresh as (
		select 1 from inserted where created
	), subscription as (
		update user_subscriptions us set
			remaining_requests = case when us.remaining_requests is null then null
				when exists (select 1 from subscription_tier_model_quotas q where q.tier_id=us.tier_id and q.model=$5 and q.max_requests_per_period is not null)
					then us.remaining_requests
				else greatest(0, us.remaining_requests-1) end,
			remaining_credit = case when us.remaining_credit is null then null
				when exists (select 1 from subscription_tier_model_quotas q where q.tier_id=us.tier_id and q.model=$5 and q.max_credit_per_period is not null)
					then us.remaining_credit
				else greatest(0, us.remaining_credit-case when $12 in ('unpriced','missing_usage') then 0 else $9 end) end,
			updated_at=now()
		where us.id=$10 and exists (select 1 from fresh)
		returning 1
	)
	update user_subscription_model_usage set
		remaining_requests = case when remaining_requests is null then null else greatest(0, remaining_requests-1) end,
		remaining_credit = case when remaining_credit is null then null else greatest(0, remaining_credit-$9) end
	where subscription_id=$10 and model=$5 and exists (select 1 from fresh)`,
		usageID, requestID(ctx), key.userID, key.keyID, model, prompt, cached, completion, cost, access.SubscriptionID, billJSON, subscriptionUsageStatus(bill))
	if err != nil {
		log.Printf("settleSubscriptionUsage failed: %v", err)
		return
	}
	var exhausted bool
	var periodStart time.Time
	if err := s.db.QueryRow(settleCtx, `select (remaining_requests=0 or remaining_credit=0 or exists (
		select 1 from user_subscription_model_usage where subscription_id=user_subscriptions.id and model=$2
		and (remaining_requests=0 or remaining_credit=0)
	)),current_period_start from user_subscriptions where id=$1`, access.SubscriptionID, model).Scan(&exhausted, &periodStart); err == nil && exhausted {
		s.notifyQuotaExhausted(settleCtx, key.userID, "subscription", access.SubscriptionID+":"+periodStart.UTC().Format(time.RFC3339Nano))
	}
}

func (s *Service) releaseReservation(ctx context.Context, key keyContext, held reservation) {
	if held.amount == 0 {
		return
	}
	// The client may already have hung up; the hold must be released regardless.
	releaseCtx, cancel := detach(ctx, settlementTimeout)
	defer cancel()
	if acquired, err := s.settlementWrites.acquire(releaseCtx, key.userID); err != nil {
		log.Printf("releaseReservation wait failed request=%s user=%s: %v", requestID(ctx), key.userID, err)
		return
	} else if acquired {
		defer s.settlementWrites.release(key.userID)
	}
	ledgerID, err := randomID()
	if err != nil {
		log.Printf("releaseReservation id failed request=%s user=%s: %v", requestID(ctx), key.userID, err)
		return
	}
	if _, err := s.db.Exec(releaseCtx, `with released as (
		update user_wallets set reserved=greatest(0,reserved-$1),updated_at=now()
		where user_id=$2 and not exists (select 1 from wallet_settlements where request_id=$4::text and user_id=$2)
		returning balance
	)
	insert into wallet_ledger(id,user_id,amount,balance_after,kind,request_id,note,settlement_status)
	select $3::uuid,$2,$1,balance,'release',$4::text,'Reservation released','not_applicable' from released`, held.amount, key.userID, ledgerID, requestID(ctx)); err != nil {
		log.Printf("releaseReservation failed request=%s user=%s: %v", requestID(ctx), key.userID, err)
	}
}

// "total" rows aggregate lifetime usage (no created_at cutoff); day/month/minute
// rows use a rolling window. Cost is summed from usage_records via the shared
// request_id so a key can also be capped on spend.
//
// When a key has no quota limits configured the query returns zero rows. The
// result is cached for a short TTL so the hot path skips the database round-trip
// for the majority of keys that have no quota.
func (s *Service) checkQuota(ctx context.Context, key keyContext, model string) error {
	qk := quotaRouteKey{userID: key.userID, keyID: key.keyID, model: model}
	_, cached, generation := s.quotaAbsentCache.lookupGeneration(qk)
	if cached {
		return nil
	}
	rows, err := s.db.Query(ctx, `with matching_limits as (
		select user_id,api_key_id,model,max_requests,max_tokens,max_cost,"window"
		from quota_limits
		where (user_id=$1 or user_id is null)
		  and (api_key_id=$2 or api_key_id is null)
		  and (model=$3 or model is null)
		  and (max_requests is not null or max_tokens is not null or max_cost is not null)
	)
	select q.max_requests,q.max_tokens,q.max_cost,u.requests,u.tokens,u.cost
	from matching_limits q
	cross join lateral (
		select count(*) as requests,coalesce(sum(rl.total_tokens),0) as tokens,coalesce(sum(ur.cost),0) as cost
		from request_logs rl
		left join usage_records ur on ur.request_id=rl.request_id
		where ((rl.user_id=$1 and q.api_key_id is null and q.user_id is not null)
			  or (rl.api_key_id=$2 and (q.api_key_id is not null or q.user_id is null)))
		  and (q.model is null or rl.model=q.model)
		  and rl.created_at >= case when q."window"='total' then '-infinity'::timestamptz else now() - ('1 '||q."window")::interval end
	) u`, key.userID, key.keyID, model)
	if err != nil {
		return err
	}
	defer rows.Close()
	hasRows := false
	for rows.Next() {
		hasRows = true
		var maxRequests, maxTokens *int64
		var maxCost *float64
		var count, tokens int64
		var cost float64
		if rows.Scan(&maxRequests, &maxTokens, &maxCost, &count, &tokens, &cost) != nil {
			return errInvalid
		}
		if (maxRequests != nil && count >= *maxRequests) || (maxTokens != nil && tokens >= *maxTokens) || (maxCost != nil && cost >= *maxCost) {
			return errInvalid
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !hasRows && s.quotaAbsentCache != nil {
		qk := quotaRouteKey{userID: key.userID, keyID: key.keyID, model: model}
		s.quotaAbsentCache.storeIfGeneration(qk, struct{}{}, generation)
	}
	return nil
}

// channelsForModel returns the candidate channels for a model, memoised for a
// few seconds per (user,group,model). Channel configuration changes rarely; the
// cache removes the 1+N channel and key queries from every proxied request. A
// fresh copy of the slice is returned so the retry loop's credential rotation
// never mutates the shared cache entry.
func (s *Service) channelsForModel(ctx context.Context, key keyContext, model string) ([]channel, error) {
	ck := channelRouteKey{userID: key.userID, groupID: key.groupID, model: model, dataUsageEnabled: key.dataUsageEnabled}
	channels, err := s.channelCache.get(ctx, ck, func(ctx context.Context) ([]channel, error) {
		return s.loadChannelsForModel(ctx, key, model)
	})
	if err != nil {
		return nil, err
	}
	return cloneChannels(channels), nil
}

func (s *Service) loadChannelsForModel(ctx context.Context, key keyContext, model string) ([]channel, error) {
	rows, err := s.db.Query(ctx, `select c.id,c.base_url,c.api_key,coalesce(m.priority,c.priority),coalesce(m.weight,c.weight),coalesce(m.upstream_model,''),
		c.provider,c.upstream_path,c.upstream_format,c.request_overrides,c.ua_pool,coalesce(c.max_concurrency,0),
		c.proxy_url,c.proxy_username,c.proxy_password_encrypted
		from channels c left join model_routes m on m.channel_id=c.id and m.public_model=$1 and m.enabled
		where c.enabled and not c.auto_disabled and (c.cooldown_until is null or c.cooldown_until <= now()) and (not c.shared_data_only or $4) and (c.models ? $1 or m.public_model is not null)
		and (c.user_id=$2 or ($3<>'' and exists(select 1 from channel_groups cg where cg.channel_id=c.id and cg.group_id=nullif($3,'')::uuid))
			or ($3='' and exists(select 1 from channel_groups cg join user_groups ug on ug.group_id=cg.group_id where cg.channel_id=c.id and ug.user_id=$2)))
		order by coalesce(m.priority,c.priority) desc, c.priority desc, c.id`, model, key.userID, key.groupID, key.dataUsageEnabled)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type candidate struct {
		channel   channel
		encrypted string
		proxyErr  bool
	}
	candidates := make([]candidate, 0)
	keysByChannel := make(map[int64][]channelKeyCredential)
	missingIDs := make([]int64, 0)
	missingGenerations := make(map[int64]uint64)
	for rows.Next() {
		var ch channel
		var encrypted string
		var overrides, uaPool []byte
		var proxyURL, proxyUsername, proxyPassword string
		if err := rows.Scan(&ch.id, &ch.baseURL, &encrypted, &ch.priority, &ch.weight, &ch.upstreamModel, &ch.provider, &ch.upstreamPath, &ch.upstreamFormat, &overrides, &uaPool, &ch.maxConcurrency, &proxyURL, &proxyUsername, &proxyPassword); err != nil {
			return nil, err
		}
		if len(overrides) > 0 {
			_ = json.Unmarshal(overrides, &ch.overrides)
		}
		if len(uaPool) > 0 {
			_ = json.Unmarshal(uaPool, &ch.uaPool)
		}
		proxyErr := false
		ch.proxy, err = s.channelProxyValue(proxyURL, proxyUsername, proxyPassword)
		if err != nil {
			proxyErr = true
		}
		candidates = append(candidates, candidate{channel: ch, encrypted: encrypted, proxyErr: proxyErr})
		if keys, ok, generation := s.channelKeyCache.lookupGeneration(ch.id); ok {
			keysByChannel[ch.id] = keys
		} else if _, seen := missingGenerations[ch.id]; !seen {
			missingIDs = append(missingIDs, ch.id)
			missingGenerations[ch.id] = generation
		}
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	if len(missingIDs) > 0 {
		loaded, err := s.loadChannelKeysBatch(ctx, missingIDs)
		if err != nil {
			return nil, err
		}
		for _, id := range missingIDs {
			keysByChannel[id] = loaded[id]
			s.channelKeyCache.storeIfGeneration(id, loaded[id], missingGenerations[id])
		}
	}

	var result []channel
	skipped := 0
	seed := sha256.Sum256([]byte(requestID(ctx)))
	for _, item := range candidates {
		ch := item.channel
		if item.proxyErr {
			skipped++
			continue
		}
		keys := keysByChannel[ch.id]
		if len(keys) > 0 {
			ch.keys = cloneChannelKeys(keys)
			ch.keyIndex = initialKeyIndex(keys, seed[:])
			ch.apiKey = keys[ch.keyIndex].key
			ch.keyID = keys[ch.keyIndex].id
		} else if item.encrypted != "" {
			ch.apiKey, err = channelKeyValue(s.cfg.EncryptionKey, item.encrypted)
			if err != nil {
				skipped++
				continue
			}
		} else {
			skipped++
			continue
		}
		result = append(result, ch)
	}
	if len(result) == 0 {
		if skipped > 0 {
			return nil, errChannelCredentials
		}
		return nil, errInvalid
	}
	priority := result[0].priority
	end := 0
	for end < len(result) && result[end].priority == priority {
		end++
	}
	if end > 1 {
		sum := 0
		for _, ch := range result[:end] {
			sum += ch.weight
		}
		selected := 0
		if sum > 0 {
			pick := int(seed[0])<<8 | int(seed[1])
			pick %= sum
			for i, ch := range result[:end] {
				pick -= ch.weight
				if pick < 0 {
					selected = i
					break
				}
			}
		}
		result[0], result[selected] = result[selected], result[0]
	}
	return result, nil
}

func (s *Service) loadChannelKeysBatch(ctx context.Context, channelIDs []int64) (map[int64][]channelKeyCredential, error) {
	result := make(map[int64][]channelKeyCredential, len(channelIDs))
	if len(channelIDs) == 0 {
		return result, nil
	}
	rows, err := s.db.Query(ctx, `select channel_id,id,key_encrypted,priority from channel_api_keys where channel_id = any($1::bigint[]) and enabled order by channel_id,priority desc,created_at`, channelIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var channelID int64
		var id, encrypted string
		var priority int
		if err := rows.Scan(&channelID, &id, &encrypted, &priority); err != nil {
			return nil, err
		}
		key, err := channelKeyValue(s.cfg.EncryptionKey, encrypted)
		if err != nil {
			continue
		}
		result[channelID] = append(result[channelID], channelKeyCredential{id: id, key: key, priority: priority})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// channelKeys returns every enabled key of a channel in priority order
// (descending priority, then creation time), memoised per channel for the same
// window as the channel lists. Callers receive a fresh copy of the slice.
func (s *Service) channelKeys(ctx context.Context, channelID int64) ([]channelKeyCredential, error) {
	keys, err := s.channelKeyCache.get(ctx, channelID, func(ctx context.Context) ([]channelKeyCredential, error) {
		return s.loadChannelKeys(ctx, channelID)
	})
	if err != nil {
		return nil, err
	}
	return cloneChannelKeys(keys), nil
}

func (s *Service) loadChannelKeys(ctx context.Context, channelID int64) ([]channelKeyCredential, error) {
	krows, err := s.db.Query(ctx, `select id,key_encrypted,priority from channel_api_keys where channel_id=$1 and enabled order by priority desc,created_at`, channelID)
	if err != nil {
		return nil, err
	}
	defer krows.Close()
	var keys []channelKeyCredential
	for krows.Next() {
		var id, enc string
		var priority int
		if krows.Scan(&id, &enc, &priority) != nil {
			continue
		}
		key, err := channelKeyValue(s.cfg.EncryptionKey, enc)
		if err != nil {
			continue
		}
		keys = append(keys, channelKeyCredential{id, key, priority})
	}
	return keys, krows.Err()
}

// initialKeyIndex picks the starting credential for a request deterministically
// from the request seed, preferring the highest-priority group so lower-priority
// keys are only used once the primary group is exhausted (e.g. after keys are
// disabled). Retries rotate from this index through every key in order.
func initialKeyIndex(keys []channelKeyCredential, seed []byte) int {
	if len(keys) <= 1 {
		return 0
	}
	end := 1
	for end < len(keys) && keys[end].priority == keys[0].priority {
		end++
	}
	return int(seed[0]) % end
}

// rotateKey advances a multi-key channel to the next credential in priority
// order for a retry attempt; single-key and legacy channels are unchanged.
func (ch *channel) rotateKey() {
	if len(ch.keys) > 1 {
		ch.keyIndex = (ch.keyIndex + 1) % len(ch.keys)
		ch.apiKey = ch.keys[ch.keyIndex].key
		ch.keyID = ch.keys[ch.keyIndex].id
	}
}

func (s *Service) selectChannelKey(ctx context.Context, channelID int64, fallbackEncrypted string, seed []byte) (string, string, error) {
	keys, err := s.channelKeys(ctx, channelID)
	if err != nil {
		return "", "", err
	}
	if len(keys) > 0 {
		picked := keys[initialKeyIndex(keys, seed)]
		return picked.key, picked.id, nil
	}
	if fallbackEncrypted != "" {
		k, err := channelKeyValue(s.cfg.EncryptionKey, fallbackEncrypted)
		return k, "", err
	}
	return "", "", errInvalid
}

// channelSucceeded clears failure bookkeeping in the background. The WHERE clause makes
// the common case (an already-healthy channel checked recently) touch no rows, which
// keeps a shared channel row from becoming a write hotspot under concurrent traffic.
func (s *Service) channelSucceeded(ctx context.Context, id int64, keyID string) {
	touch := channelTouch{id, keyID}
	if s.channelTouchCache != nil && !s.channelTouchCache.storeOnce(touch, struct{}{}) {
		return
	}
	if !s.background.submit(func(ctx context.Context) {
		if err := s.refreshChannelHealth(ctx, touch); err != nil {
			s.channelTouchCache.invalidate(touch)
		}
	}) {
		s.channelTouchCache.invalidate(touch)
	}
}

// channelFailed counts a failure against the channel or, when the failing key is
// known (multi-key channels), against that key. Three failures on the same key
// trigger an out-of-request verification test of exactly that key. The counters
// are health bookkeeping, so the row lock is taken on the background writer
// instead of inside the retry loop: during an upstream outage every in-flight
// request would otherwise serialize on the same channel row. Dropping a task
// when the queue is saturated only under-counts failures that the next request
// re-counts; the failure_count==3 probe trigger is checked inside the task.
func (s *Service) channelFailed(ctx context.Context, channelID int64, keyID, reason string) {
	touch := channelTouch{channelID, keyID}
	s.channelTouchCache.invalidate(touch)
	s.background.submit(func(taskCtx context.Context) {
		defer s.channelTouchCache.invalidate(touch)
		if keyID != "" {
			var failureCount int
			err := s.db.QueryRow(taskCtx, `update channel_api_keys set failure_count=failure_count+1,last_error=$2,last_checked_at=now() where id=$1 and channel_id=$3 returning failure_count`, keyID, reason, channelID).Scan(&failureCount)
			if err == nil && failureCount == 3 {
				go s.testFailedChannelKey(channelID, keyID)
			}
			return
		}
		var failureCount int
		err := s.db.QueryRow(taskCtx, `update channels set failure_count=failure_count+1,last_error=$2,last_checked_at=now(),cooldown_until=case when failure_count < 1 then now()+interval '5 seconds' when failure_count < 2 then now()+interval '15 seconds' else now()+interval '30 seconds' end,updated_at=now() where id=$1 returning failure_count`, channelID, reason).Scan(&failureCount)
		if err == nil {
			s.invalidateChannels()
		}
		if err == nil && failureCount == 3 {
			go s.testFailedChannel(channelID)
		}
	})
}

// testFailedChannel verifies a newly unhealthy channel outside the client request.
// Used for legacy channels without channel_api_keys rows; multi-key channels go
// through testFailedChannelKey so only the failing key is retired.
func (s *Service) testFailedChannel(id int64) {
	ctx, cancel := context.WithTimeout(context.Background(), healthCheckProbeTimeout)
	defer cancel()
	var baseURL, encrypted, provider, testModel, upstreamPath, upstreamFormat string
	var proxyURL, proxyUsername, proxyPassword string
	var enabled, autoDisable bool
	var uaPool []byte
	if err := s.db.QueryRow(ctx, `select c.base_url,c.api_key,c.provider,c.test_model,c.upstream_path,c.upstream_format,c.enabled,c.ua_pool,c.proxy_url,c.proxy_username,c.proxy_password_encrypted,ss.auto_disable_failed_channels from channels c cross join site_settings ss where c.id=$1 and ss.id=true`, id).Scan(&baseURL, &encrypted, &provider, &testModel, &upstreamPath, &upstreamFormat, &enabled, &uaPool, &proxyURL, &proxyUsername, &proxyPassword, &autoDisable); err != nil || !enabled || !autoDisable {
		return
	}
	proxy, proxyErr := s.channelProxyValue(proxyURL, proxyUsername, proxyPassword)
	if proxyErr != nil {
		s.disableFailedChannel(ctx, id, "", "credential_decryption_failed")
		return
	}
	seed := sha256.Sum256([]byte(strconv.FormatInt(id, 10) + "test"))
	apiKey, _, err := s.selectChannelKey(ctx, id, encrypted, seed[:])
	if err != nil {
		s.disableFailedChannel(ctx, id, "", "credential_decryption_failed")
		return
	}
	s.testFailedCredential(ctx, id, "", baseURL, apiKey, provider, testModel, upstreamPath, upstreamFormat, parsedUAPool(uaPool), proxy)
}

// testFailedChannelKey verifies a channel API key that failed repeatedly, so only
// that key is auto-disabled when the upstream really rejects it.
func (s *Service) testFailedChannelKey(channelID int64, keyID string) {
	ctx, cancel := context.WithTimeout(context.Background(), healthCheckProbeTimeout)
	defer cancel()
	var baseURL, encrypted, provider, testModel, upstreamPath, upstreamFormat string
	var proxyURL, proxyUsername, proxyPassword string
	var enabled, autoDisable bool
	var uaPool []byte
	if err := s.db.QueryRow(ctx, `select c.base_url,k.key_encrypted,c.provider,c.test_model,c.upstream_path,c.upstream_format,c.enabled,c.ua_pool,c.proxy_url,c.proxy_username,c.proxy_password_encrypted,ss.auto_disable_failed_channels from channels c join channel_api_keys k on k.channel_id=c.id cross join site_settings ss where c.id=$1 and k.id=$2 and ss.id=true`, channelID, keyID).Scan(&baseURL, &encrypted, &provider, &testModel, &upstreamPath, &upstreamFormat, &enabled, &uaPool, &proxyURL, &proxyUsername, &proxyPassword, &autoDisable); err != nil || !enabled || !autoDisable {
		return
	}
	proxy, proxyErr := s.channelProxyValue(proxyURL, proxyUsername, proxyPassword)
	if proxyErr != nil {
		s.disableFailedChannel(ctx, channelID, keyID, "credential_decryption_failed")
		return
	}
	apiKey, err := channelKeyValue(s.cfg.EncryptionKey, encrypted)
	if err != nil {
		s.disableFailedChannel(ctx, channelID, keyID, "credential_decryption_failed")
		return
	}
	s.testFailedCredential(ctx, channelID, keyID, baseURL, apiKey, provider, testModel, upstreamPath, upstreamFormat, parsedUAPool(uaPool), proxy)
}

// testFailedCredential probes a channel credential three times using its configured
// health-check request. Success clears the failure bookkeeping for the channel or key;
// three failed attempts auto-disable the credential.
func (s *Service) testFailedCredential(ctx context.Context, channelID int64, keyID, baseURL, apiKey, provider, testModel, upstreamPath, upstreamFormat string, uaPool []string, proxy channelProxy) {
	for attempt := 0; attempt < 3; attempt++ {
		status, _, _, err := s.testChannelWithConfig(ctx, baseURL, apiKey, provider, testModel, upstreamPath, upstreamFormat, uaPool, proxy, healthCheckProbeTimeout)
		if err == nil && status >= 200 && status < 300 {
			if keyID != "" {
				_, _ = s.db.Exec(ctx, `update channel_api_keys set failure_count=0,last_error=null,last_checked_at=now() where id=$1 and channel_id=$2 and enabled`, keyID, channelID)
			} else {
				_, _ = s.db.Exec(ctx, `update channels set failure_count=0,cooldown_until=null,last_error=null,last_checked_at=now() where id=$1 and enabled`, channelID)
			}
			return
		}
	}
	s.disableFailedChannel(ctx, channelID, keyID, "system_test_failed")
}

// disableFailedChannel marks a channel or, when the failing key is known, just
// that channel API key as automatically disabled after repeated failures.
func (s *Service) disableFailedChannel(ctx context.Context, channelID int64, keyID, reason string) {
	if keyID != "" {
		result, err := s.db.Exec(ctx, `update channel_api_keys set enabled=false,failure_count=0,last_error=$1,last_checked_at=now() where id=$2 and channel_id=$3 and enabled and failure_count>=3 and exists(select 1 from channels c where c.id=channel_api_keys.channel_id and c.enabled and c.auto_disable)`, reason, keyID, channelID)
		if err != nil || result.RowsAffected() != 1 {
			return
		}
		s.invalidateChannels()
		s.syncChannelKeyType(ctx, strconv.FormatInt(channelID, 10))
		details, _ := json.Marshal(map[string]string{"reason": reason})
		auditID, _ := randomID()
		_, _ = s.db.Exec(ctx, `insert into audit_logs(id,action,actor,entity_type,entity_id,details,request_method,request_path) values($1,'channel_key.auto_disabled','system','channel_api_key',$2,$3,'SYSTEM','/system/channel-test')`, auditID, keyID, details)
		s.disableChannelIfKeyless(ctx, channelID, reason)
		return
	}
	result, err := s.db.Exec(ctx, `update channels set enabled=false,auto_disabled=true,disabled_reason=$1,last_error=$1,last_checked_at=now(),updated_at=now() where id=$2 and enabled and auto_disable and failure_count>=3`, reason, channelID)
	if err != nil || result.RowsAffected() != 1 {
		return
	}
	s.invalidateChannels()
	details, _ := json.Marshal(map[string]string{"reason": reason})
	auditID, _ := randomID()
	_, _ = s.db.Exec(ctx, `insert into audit_logs(id,action,actor,entity_type,entity_id,details,request_method,request_path) values($1,'channel.auto_disabled','system','channel',$2,$3,'SYSTEM','/system/channel-test')`, auditID, channelID, details)
}
func retryableStatus(status int) bool {
	settings := defaultReliabilitySettings()
	return settings.retryable(status)
}

type streamCaptureWriter struct {
	http.ResponseWriter
	deliveredBytes int64
	buf            *bytes.Buffer
	flusher        http.Flusher
	wrote          bool
	headerSent     bool
	cacheTruncated bool
}

// newStreamCaptureWriter wraps w so the gateway can tell whether an SSE stream
// actually produced any bytes. When store is true the relayed body is buffered for
// the conversation cache; otherwise no copy is kept so long-lived streams stay cheap.
func newStreamCaptureWriter(w http.ResponseWriter, store bool) *streamCaptureWriter {
	c := &streamCaptureWriter{ResponseWriter: w}
	if store {
		c.buf = &bytes.Buffer{}
	}
	if f, ok := w.(http.Flusher); ok {
		c.flusher = f
	}
	return c
}

func (c *streamCaptureWriter) Write(p []byte) (int, error) {
	if len(p) > 0 {
		c.wrote = true
	}
	if c.buf != nil {
		if c.buf.Len() > maxConversationCacheBytes-len(p) {
			c.buf = nil
			c.cacheTruncated = true
		} else {
			_, _ = c.buf.Write(p)
		}
	}
	n, err := c.ResponseWriter.Write(p)
	c.deliveredBytes += int64(n)
	return n, err
}

func (c *streamCaptureWriter) WriteHeader(code int) {
	if !c.headerSent {
		c.headerSent = true
		c.ResponseWriter.WriteHeader(code)
	}
}

func (c *streamCaptureWriter) Flush() {
	if c.flusher != nil {
		c.flusher.Flush()
	}
}

func (c *streamCaptureWriter) bytes() []byte {
	if c.buf == nil {
		return nil
	}
	return c.buf.Bytes()
}

func mayHaveSSEUsage(data []byte) bool {
	if bytes.Contains(data, []byte(`\u`)) || bytes.Contains(data, []byte("Usage")) {
		return true
	}
	for {
		_, rest, found := bytes.Cut(data, []byte("usage"))
		if !found {
			return false
		}
		value, standardKey := bytes.CutPrefix(rest, []byte(`":`))
		if !standardKey || !bytes.HasPrefix(bytes.TrimLeft(value, " \t\r\n"), []byte("null")) {
			return true
		}
		data = rest
	}
}

// streamUsage collects token counts from the SSE chunks that pass through a
// stream. OpenAI streams carry usage in the final chunk's "usage" object (when
// stream_options.include_usage was requested); Anthropic streams carry
// input/cache tokens in the message_start event and output tokens in the
// message_delta event.
func parseSSEUsage(data []byte, st *streamStats) {
	if st == nil || !mayHaveSSEUsage(data) {
		return
	}
	mergeSSEUsage(data, st)
}

func mergeSSEUsage(data []byte, st *streamStats) {
	var chunk usageObject
	if json.Unmarshal(data, &chunk) != nil {
		return
	}
	facts := parseUsageFactsObject(chunk, "")
	if !facts.HasUsage() {
		return
	}
	mergeUsageFacts(&st.facts, facts)
	st.prompt, st.cached, st.completion = st.facts.LegacyTokens()
	st.usageReported = true
	st.promptReported = st.promptReported || facts.promptPresent
	if chunk.text("type") != "message_start" {
		st.completionReported = st.completionReported || facts.outputPresent
	}
	st.usageComplete = st.promptReported && st.completionReported
}

func relaySSELines(body io.Reader, flusher http.Flusher, writeLine func([]byte) error) error {
	reader := bufio.NewReader(body)
	var tracker *firstTokenTracker
	if capture, ok := flusher.(*streamCaptureWriter); ok {
		if timed, ok := capture.ResponseWriter.(*firstTokenWriter); ok {
			tracker = timed.tracker
		}
	}
	flushedOutput := false
	var fragments []byte
	for {
		line, err := reader.ReadSlice('\n')
		if len(fragments)+len(line) > 2<<20 {
			return fmt.Errorf("upstream SSE line exceeds size limit")
		}
		if err == bufio.ErrBufferFull {
			fragments = append(fragments, line...)
			continue
		}
		if len(fragments) != 0 {
			line = append(fragments, line...)
			fragments = line[:0]
		}
		if len(line) > 0 {
			blank := bytes.Equal(line, []byte("\n")) || bytes.Equal(line, []byte("\r\n"))
			if writeErr := writeLine(line); writeErr != nil {
				return writeErr
			}
			next, _ := reader.Peek(reader.Buffered())
			if (blank && !flushedOutput) || bytes.IndexByte(next, '\n') < 0 {
				flusher.Flush()
				if blank && (tracker == nil || !tracker.at.IsZero()) {
					flushedOutput = true
				}
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func streamResponseDirect(w http.ResponseWriter, resp *http.Response) (streamStats, error) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return streamStats{}, fmt.Errorf("streaming unsupported")
	}
	var st streamStats
	err := relaySSELines(resp.Body, flusher, func(line []byte) error {
		if data, ok := bytes.CutPrefix(bytes.TrimSpace(line), []byte("data:")); ok {
			parseSSEUsage(bytes.TrimSpace(data), &st)
		}
		_, err := w.Write(line)
		return err
	})
	return st, err
}

// openAIStreamFinishChunk returns the terminal chat-completions chunk used when
// an upstream closes an otherwise valid stream without sending finish_reason.
func openAIStreamFinishChunk(id, model string) []byte {
	chunk := map[string]any{
		"id": id, "object": "chat.completion.chunk", "model": model,
		"choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"}},
	}
	data, _ := json.Marshal(chunk)
	return []byte("data: " + string(data) + "\n\n")
}

func (s *Service) streamResponse(w http.ResponseWriter, resp *http.Response) (streamStats, error) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, 500, "internal_error", "streaming unsupported")
		return streamStats{}, fmt.Errorf("streaming unsupported")
	}
	w.Header().Set("Content-Type", contentType(resp.Header.Get("Content-Type")))
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	var st streamStats
	var state chatStreamState
	writeFinish := func() error {
		if !state.validChunk || state.finished {
			return nil
		}
		if _, err := w.Write(openAIStreamFinishChunk(state.id, state.model)); err != nil {
			return err
		}
		flusher.Flush()
		state.finished = true
		return nil
	}
	err := relaySSELines(resp.Body, flusher, func(line []byte) error {
		if data, ok := bytes.CutPrefix(line, []byte("data:")); ok {
			data = bytes.TrimSpace(data)
			if bytes.Equal(data, []byte("[DONE]")) {
				if err := writeFinish(); err != nil {
					return err
				}
			} else if len(data) != 0 {
				state.observe(data)
				if state.mayHaveUsage {
					mergeSSEUsage(data, &st)
				}
			}
		}
		if bytes.HasSuffix(line, []byte("\r\n")) {
			line = line[:len(line)-1]
			line[len(line)-1] = '\n'
		} else if line[len(line)-1] != '\n' {
			line = append(bytes.TrimSuffix(line, []byte("\r")), '\n')
		}
		_, err := w.Write(line)
		return err
	})
	if err != nil {
		return st, err
	}
	if err := writeFinish(); err != nil {
		return st, err
	}
	return st, nil
}

// logRequest writes the audit/quota trail. It stays synchronous because usage_records
// has a foreign key onto request_logs, but runs on a detached context so a client that
// hangs up mid-stream does not silently lose its log row (and its quota accounting).
// The api_keys.last_used_at stamp it used to duplicate is now handled by the api
// middleware.
type subscriptionCoveredKey struct{}

func (s *Service) logRequest(ctx context.Context, key keyContext, channelID int64, channelKeyID, model string, status, prompt, completion, total int, d time.Duration, errorCode, detail string, firstTokenMs ...*int) {
	if s.db == nil {
		return
	}
	var firstToken *int
	if len(firstTokenMs) > 0 {
		firstToken = firstTokenMs[0]
	}
	s.writeRequestLog(ctx, newRequestLogWrite(ctx, key, channelID, channelKeyID, model, status, prompt, completion, total, d, errorCode, detail, firstToken))
}

var upstreamURLPattern = regexp.MustCompile(`https?://[^\s"'\])\}]+`)

// classifyContextError maps a context-cancellation or deadline-exceeded error
// (client hangup or an upstream deadline) to a stable error code and a clean,
// channel-agnostic message. The boolean reports whether err is such an error.
// These errors must not count against channel health: the channel itself is
// fine, only the request was cut short.
func classifyContextError(err error) (string, string, bool) {
	if errors.Is(err, context.DeadlineExceeded) {
		return "request_timeout", "upstream request timed out", true
	}
	if errors.Is(err, context.Canceled) {
		return "client_canceled", "request canceled by client", true
	}
	return "", "", false
}

// noChannelAvailableDetail is the generic message relayed to clients when an
// upstream error matches an auto-disable keyword, so the upstream's specific
// account, quota, or token text is never shown verbatim.
const noChannelAvailableDetail = "no channel is currently available"

// clientUpstreamError rewrites an upstream error before it is relayed to the
// client. Errors matching an auto-disable keyword have their message replaced by
// the generic no-channel notice (the OpenAI-style JSON error shape is preserved
// when present, so clients that parse error.message keep working); URLs in any
// other error are swapped for the site's public origin so upstream endpoints are
// never exposed. The request log still records the caller's original detail.
func (s *Service) clientUpstreamError(ctx context.Context, detail string, reliability reliabilitySettings) string {
	if reliability.autoDisableKeyword(detail) {
		return rewriteErrorMessage(detail, noChannelAvailableDetail)
	}
	if upstreamURLPattern.MatchString(detail) {
		if base := s.loadPublicBaseURL(ctx); base != "" {
			detail = rewriteUpstreamURLs(detail, base)
		}
	}
	return detail
}

// rewriteErrorMessage returns a generic OpenAI-style error body when possible;
// no other upstream fields are retained because the matched keyword may appear
// anywhere in the response. Non-JSON bodies are replaced wholesale.
func rewriteErrorMessage(body, message string) string {
	var payload map[string]any
	if json.Unmarshal([]byte(body), &payload) == nil {
		if errObj, ok := payload["error"].(map[string]any); ok {
			generic := map[string]any{"message": message}
			for _, field := range []string{"type", "code", "param"} {
				if value, exists := errObj[field]; exists {
					generic[field] = value
				}
			}
			if out, err := json.Marshal(map[string]any{"error": generic}); err == nil {
				return string(out)
			}
		}
	}
	return message
}

// rewriteUpstreamURLs swaps every URL in an upstream error text for the site's
// public origin. An empty publicBase leaves the text untouched.
func rewriteUpstreamURLs(detail, publicBase string) string {
	if publicBase == "" {
		return detail
	}
	return upstreamURLPattern.ReplaceAllString(detail, publicBase)
}

// sanitizeErrorDetail strips URLs (which would leak upstream endpoints) and bounds the
// length before an upstream error message is stored on the request log.
func sanitizeErrorDetail(detail string) string {
	if len(detail) > 4096 {
		detail = detail[:4096]
	}
	detail = upstreamURLPattern.ReplaceAllString(detail, "[url]")
	detail = strings.Join(strings.Fields(detail), " ")
	if r := []rune(detail); len(r) > 500 {
		detail = string(r[:500])
	}
	return detail
}
func usage(body []byte) (prompt, completion, total, cached int) {
	var v struct {
		Usage struct {
			Prompt              int `json:"prompt_tokens"`
			PromptCamel         int `json:"promptTokens"`
			Completion          int `json:"completion_tokens"`
			CompletionCamel     int `json:"completionTokens"`
			Total               int `json:"total_tokens"`
			TotalCamel          int `json:"totalTokens"`
			Input               int `json:"input_tokens"`
			InputCamel          int `json:"inputTokens"`
			Output              int `json:"output_tokens"`
			OutputCamel         int `json:"outputTokens"`
			PromptTokensDetails struct {
				Cached      int `json:"cached_tokens"`
				CachedCamel int `json:"cachedTokens"`
			} `json:"prompt_tokens_details"`
			InputTokensDetails struct {
				Cached      int `json:"cached_tokens"`
				CachedCamel int `json:"cachedTokens"`
			} `json:"input_tokens_details"`
			CacheReadInputTokens      int `json:"cache_read_input_tokens"`
			CacheReadInputTokensCamel int `json:"cacheReadInputTokens"`
			CacheCreationInputTokens  int `json:"cache_creation_input_tokens"`
			PromptTokenCount          int `json:"promptTokenCount"`
			CandidatesTokenCount      int `json:"candidatesTokenCount"`
			TotalTokenCount           int `json:"totalTokenCount"`
			CachedContentTokenCount   int `json:"cachedContentTokenCount"`
		} `json:"usage"`
		UsageMetadata struct {
			PromptTokenCount        int `json:"promptTokenCount"`
			CandidatesTokenCount    int `json:"candidatesTokenCount"`
			TotalTokenCount         int `json:"totalTokenCount"`
			CachedContentTokenCount int `json:"cachedContentTokenCount"`
		} `json:"usageMetadata"`
		Response struct {
			Usage json.RawMessage `json:"usage"`
		} `json:"response"`
	}
	if json.Unmarshal(body, &v) != nil {
		return 0, 0, 0, 0
	}
	if len(v.Response.Usage) > 0 && string(v.Response.Usage) != "null" {
		var nested struct {
			Prompt             int `json:"prompt_tokens"`
			Completion         int `json:"completion_tokens"`
			Total              int `json:"total_tokens"`
			Input              int `json:"input_tokens"`
			Output             int `json:"output_tokens"`
			Cached             int `json:"cache_read_input_tokens"`
			InputTokensDetails struct {
				Cached int `json:"cached_tokens"`
			} `json:"input_tokens_details"`
		}
		if json.Unmarshal(v.Response.Usage, &nested) == nil {
			if nested.Prompt > 0 {
				v.Usage.Prompt = nested.Prompt
			}
			if nested.Completion > 0 {
				v.Usage.Completion = nested.Completion
			}
			if nested.Total > 0 {
				v.Usage.Total = nested.Total
			}
			if nested.Input > 0 {
				v.Usage.Input = nested.Input
			}
			if nested.Output > 0 {
				v.Usage.Output = nested.Output
			}
			if nested.Cached > 0 {
				v.Usage.CacheReadInputTokens = nested.Cached
			} else if nested.InputTokensDetails.Cached > 0 {
				v.Usage.InputTokensDetails.Cached = nested.InputTokensDetails.Cached
			}
		}
	}
	prompt, completion, total = v.Usage.Prompt, v.Usage.Completion, v.Usage.Total
	if prompt == 0 {
		prompt = v.Usage.PromptCamel
	}
	if completion == 0 {
		completion = v.Usage.CompletionCamel
	}
	if total == 0 {
		total = v.Usage.TotalCamel
	}
	if prompt == 0 {
		prompt = v.Usage.Input
		if prompt == 0 {
			prompt = v.Usage.InputCamel
		}
	}
	if completion == 0 {
		completion = v.Usage.Output
		if completion == 0 {
			completion = v.Usage.OutputCamel
		}
	}
	if completion == 0 && total > prompt {
		completion = total - prompt
	}
	if prompt == 0 {
		prompt = v.Usage.PromptTokenCount
		if prompt == 0 {
			prompt = v.UsageMetadata.PromptTokenCount
		}
	}
	if completion == 0 {
		completion = v.Usage.CandidatesTokenCount
		if completion == 0 {
			completion = v.UsageMetadata.CandidatesTokenCount
		}
	}
	if total == 0 {
		total = v.Usage.TotalTokenCount
		if total == 0 {
			total = v.UsageMetadata.TotalTokenCount
		}
	}
	if cached == 0 {
		cached = v.Usage.CachedContentTokenCount
		if cached == 0 {
			cached = v.UsageMetadata.CachedContentTokenCount
		}
	}
	if total == 0 {
		total = prompt + completion
	}
	if v.Usage.PromptTokensDetails.Cached > cached {
		cached = v.Usage.PromptTokensDetails.Cached
	}
	if cached == 0 {
		cached = v.Usage.PromptTokensDetails.CachedCamel
	}
	if cached == 0 {
		cached = v.Usage.InputTokensDetails.Cached
	}
	if cached == 0 {
		cached = v.Usage.InputTokensDetails.CachedCamel
	}
	if cached == 0 {
		cached = v.Usage.CacheReadInputTokens
		if cached == 0 {
			cached = v.Usage.CacheReadInputTokensCamel
		}
	}
	return prompt, completion, total, cached
}
func errorCode(status int) string {
	if status >= 400 {
		return "upstream_" + http.StatusText(status)
	}
	return ""
}
func isEventStreamContentType(value string) bool {
	mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(value))
	return err == nil && strings.EqualFold(mediaType, "text/event-stream")
}

func contentType(value string) string {
	mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(value))
	if err == nil {
		switch {
		case strings.EqualFold(mediaType, "application/json"):
			return "application/json"
		case strings.EqualFold(mediaType, "text/event-stream"):
			return "text/event-stream"
		}
	}
	return "application/json"
}

func copyResponseHeaders(dst, src http.Header) {
	for name, values := range src {
		switch http.CanonicalHeaderKey(name) {
		case "Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization", "Te", "Trailer", "Transfer-Encoding", "Upgrade", "Content-Length":
			continue
		}
		for _, value := range values {
			dst.Add(name, value)
		}
	}
}
