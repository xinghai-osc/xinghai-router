package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	maxContentPolicyRules      = 1000
	maxContentPolicyTerm       = 512
	maxContentPolicyName       = 200
	maxPolicyScanBytes         = 2 << 20
	maxAuditExcerpt            = 1000
	maxContentPolicyBatchTerms = 1000
)

var policyUUIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

type contentPolicySettings struct {
	Enabled       bool   `json:"request_audit_enabled"`
	StoreMode     string `json:"request_audit_store_mode"`
	RetentionDays int    `json:"request_audit_retention_days"`
	Mode          string `json:"content_policy_mode"`
}

type contentPolicyRule struct {
	ID            string
	Name          string
	Term          string
	Action        string
	CaseSensitive bool
	Enabled       bool
	Priority      int
	// normalizedTerm is the rule's term pre-normalized with its own case
	// sensitivity, computed once when the snapshot is loaded instead of on
	// every evaluated request.
	normalizedTerm string
}

type contentPolicySnapshot struct {
	Settings contentPolicySettings
	Rules    []contentPolicyRule
}

type contentPolicyResult struct {
	Decision       string
	MatchedRuleIDs []string
	Excerpt        string
	ContentHash    string
	ContentLength  int
}

type contentPolicyRuleInput struct {
	Name          *string `json:"name"`
	Term          *string `json:"term"`
	Action        *string `json:"action"`
	CaseSensitive *bool   `json:"case_sensitive"`
	Enabled       *bool   `json:"enabled"`
	Priority      *int    `json:"priority"`
}

type contentPolicySettingsInput struct {
	Enabled       *bool   `json:"request_audit_enabled"`
	StoreMode     *string `json:"request_audit_store_mode"`
	RetentionDays *int    `json:"request_audit_retention_days"`
	Mode          *string `json:"content_policy_mode"`
}

type contentPolicyBatchInput struct {
	Terms         string  `json:"terms"`
	Action        *string `json:"action"`
	CaseSensitive *bool   `json:"case_sensitive"`
	Enabled       *bool   `json:"enabled"`
	Priority      *int    `json:"priority"`
}

func defaultContentPolicySettings() contentPolicySettings {
	return contentPolicySettings{Enabled: true, StoreMode: "hash", RetentionDays: 30, Mode: "off"}
}

func (s *Service) loadContentPolicy(ctx context.Context) (contentPolicySnapshot, error) {
	snapshot := contentPolicySnapshot{Settings: defaultContentPolicySettings()}
	if s.db == nil {
		return snapshot, fmt.Errorf("database is not configured")
	}
	if err := s.db.QueryRow(ctx, `select request_audit_enabled,request_audit_store_mode,request_audit_retention_days,content_policy_mode from site_settings where id=true`).Scan(&snapshot.Settings.Enabled, &snapshot.Settings.StoreMode, &snapshot.Settings.RetentionDays, &snapshot.Settings.Mode); err != nil {
		return snapshot, err
	}
	rows, err := s.db.Query(ctx, `select id,name,term,action,case_sensitive,enabled,priority from content_policy_rules where enabled order by priority asc,created_at asc limit $1`, maxContentPolicyRules)
	if err != nil {
		return snapshot, err
	}
	defer rows.Close()
	for rows.Next() {
		var rule contentPolicyRule
		if rows.Scan(&rule.ID, &rule.Name, &rule.Term, &rule.Action, &rule.CaseSensitive, &rule.Enabled, &rule.Priority) == nil {
			rule.normalizedTerm = normalizePolicyText(rule.Term, rule.CaseSensitive)
			snapshot.Rules = append(snapshot.Rules, rule)
		}
	}
	return snapshot, rows.Err()
}

func (s *Service) contentPolicy(ctx context.Context) contentPolicySnapshot {
	if s.contentPolicyData != nil {
		snapshot, err := s.contentPolicyData.get(ctx, struct{}{}, func(ctx context.Context) (contentPolicySnapshot, error) {
			return s.loadContentPolicy(ctx)
		})
		if err == nil {
			return snapshot
		}
	} else if snapshot, err := s.loadContentPolicy(ctx); err == nil {
		return snapshot
	}
	return contentPolicySnapshot{Settings: defaultContentPolicySettings()}
}

func normalizePolicyText(value string, caseSensitive bool) string {
	value = strings.TrimSpace(value)
	var normalized strings.Builder
	start, space := 0, -1
	for i, r := range value {
		if (r <= ' ' || r > unicode.MaxASCII) && unicode.IsSpace(r) {
			if space < 0 {
				space = i
			}
			continue
		}
		if space >= 0 && value[space:i] != " " {
			if start == 0 {
				normalized.Grow(len(value))
			}
			normalized.WriteString(value[start:space])
			normalized.WriteByte(' ')
			start = i
		}
		space = -1
	}
	if start > 0 {
		normalized.WriteString(value[start:])
		value = normalized.String()
	}
	if !caseSensitive {
		value = strings.ToLower(value)
	}
	return value
}

var policyTextKeys = map[string]bool{
	"arguments": true, "content": true, "description": true, "function": true,
	"input": true, "input_text": true, "instructions": true, "message": true,
	"messages": true, "name": true, "output": true, "prompt": true, "system": true,
	"text": true, "tool": true, "tool_choice": true, "tool_result": true, "tool_use": true,
	"tools": true,
}

func appendPolicyText(builder *strings.Builder, value any, key string) {
	if builder.Len() < maxPolicyScanBytes {
		appendPolicyValue(builder, nil, value, policyTextKeys[strings.ToLower(key)])
	}
}

func appendPolicyValue(builder *strings.Builder, first *string, value any, selected bool) (full bool) {
	switch item := value.(type) {
	case string:
		if !selected {
			return false
		}
		if first != nil && builder.Len() == 0 {
			if *first == "" && len(item) <= maxPolicyScanBytes {
				*first = item
				return len(item) == maxPolicyScanBytes
			}
			builder.Grow(min(len(*first)+1+len(item), maxPolicyScanBytes))
			builder.WriteString(*first)
		}
		if builder.Len() > 0 {
			builder.WriteByte('\n')
		}
		builder.WriteString(item[:min(len(item), maxPolicyScanBytes-builder.Len())])
		return builder.Len() == maxPolicyScanBytes
	case []any:
		for _, child := range item {
			if appendPolicyValue(builder, first, child, selected) {
				return true
			}
		}
	case map[string]any:
		for childKey, child := range item {
			if policyTextKeys[strings.ToLower(childKey)] && appendPolicyValue(builder, first, child, true) {
				return true
			}
		}
	}
	return false
}

func extractPolicyText(body []byte) string {
	var payload any
	if json.Unmarshal(body, &payload) != nil {
		return ""
	}
	var builder strings.Builder
	var first string
	if root, ok := payload.(map[string]any); ok {
		appendPolicyValue(&builder, &first, root, false)
	}
	if builder.Len() == 0 {
		return first
	}
	return builder.String()
}

func redactPolicyTerm(value, term string, caseSensitive bool) string {
	if term == "" {
		return value
	}
	needle := term
	comparison := value
	if !caseSensitive {
		needle = strings.ToLower(term)
		comparison = strings.ToLower(value)
	}
	var out strings.Builder
	last := 0
	for {
		index := strings.Index(comparison[last:], needle)
		if index < 0 {
			out.WriteString(value[last:])
			return out.String()
		}
		index += last
		out.WriteString(value[last:index])
		out.WriteString("[redacted]")
		last = index + len(term)
	}
}

func (s *Service) contentHash(value string) string {
	mac := hmac.New(sha256.New, []byte(s.cfg.EncryptionKey))
	buf := make([]byte, min(len(value), 4096))
	for len(value) > 0 {
		n := copy(buf, value)
		_, _ = mac.Write(buf[:n])
		value = value[n:]
	}
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Service) evaluateContentPolicy(snapshot contentPolicySnapshot, body []byte) contentPolicyResult {
	// With auditing off and no storage requested, nothing can be recorded and
	// no rule can match, so the full-body extraction and normalization are
	// skipped entirely. This is the default configuration.
	if snapshot.Settings.Mode == "off" && snapshot.Settings.StoreMode == "none" {
		return contentPolicyResult{Decision: "allow", MatchedRuleIDs: []string{}}
	}
	text := extractPolicyText(body)
	result := contentPolicyResult{Decision: "allow", MatchedRuleIDs: []string{}, ContentLength: len([]byte(text))}
	casePreserved := normalizePolicyText(text, true)
	normalized := strings.ToLower(casePreserved)
	if snapshot.Settings.Mode == "off" {
		if snapshot.Settings.StoreMode == "hash" || snapshot.Settings.StoreMode == "excerpt" {
			result.ContentHash = s.contentHash(normalized)
		}
		if snapshot.Settings.StoreMode == "excerpt" {
			result.Excerpt = normalized
		}
		if len([]rune(result.Excerpt)) > maxAuditExcerpt {
			result.Excerpt = string([]rune(result.Excerpt)[:maxAuditExcerpt])
		}
		return result
	}
	for _, rule := range snapshot.Rules {
		if !rule.Enabled {
			continue
		}
		term := rule.normalizedTerm
		if term == "" && rule.Term != "" {
			// Rules built outside loadContentPolicy (tests, direct construction)
			// carry no pre-normalized term; derive it on the spot.
			term = normalizePolicyText(rule.Term, rule.CaseSensitive)
		}
		comparison := normalized
		if rule.CaseSensitive {
			comparison = casePreserved
		}
		if term == "" || !strings.Contains(comparison, term) {
			continue
		}
		result.MatchedRuleIDs = append(result.MatchedRuleIDs, rule.ID)
		if snapshot.Settings.Mode == "block" && rule.Action == "block" {
			result.Decision = "block"
		} else if result.Decision == "allow" {
			result.Decision = "audit"
		}
		if snapshot.Settings.StoreMode == "excerpt" && result.Excerpt == "" {
			result.Excerpt = normalized
		}
	}
	if snapshot.Settings.StoreMode == "hash" || snapshot.Settings.StoreMode == "excerpt" {
		result.ContentHash = s.contentHash(normalized)
	}
	if len([]rune(result.Excerpt)) > maxAuditExcerpt {
		result.Excerpt = string([]rune(result.Excerpt)[:maxAuditExcerpt])
	}
	for _, rule := range snapshot.Rules {
		if containsString(result.MatchedRuleIDs, rule.ID) {
			result.Excerpt = redactPolicyTerm(result.Excerpt, normalizePolicyText(rule.Term, false), false)
		}
	}
	return result
}
func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func (s *Service) recordContentAudit(ctx context.Context, key keyContext, model, endpoint string, requestBytes int, result contentPolicyResult, settings contentPolicySettings) {
	if s.db == nil || s.background == nil || !settings.Enabled {
		return
	}
	id, err := randomID()
	if err != nil {
		return
	}
	storedHash, storedExcerpt := result.ContentHash, result.Excerpt
	if settings.StoreMode == "none" {
		storedHash, storedExcerpt = "", ""
	}
	enqueueBackground(s.background, s.background.audits, []any{id, requestID(ctx), key.userID, key.keyID, model, endpoint,
		result.Decision, result.MatchedRuleIDs, requestBytes, result.ContentLength, storedHash, storedExcerpt})
}

func (s *Service) enforceContentPolicy(ctx context.Context, key keyContext, model, endpoint string, body []byte) (bool, context.Context) {
	snapshot := s.contentPolicy(ctx)
	result := s.evaluateContentPolicy(snapshot, body)
	s.recordContentAudit(ctx, key, model, endpoint, len(body), result, snapshot.Settings)
	return result.Decision != "block", ctx
}

func (s *Service) getContentPolicySettings(w http.ResponseWriter, r *http.Request) {
	snapshot, err := s.loadContentPolicy(r.Context())
	if err != nil {
		snapshot.Settings = defaultContentPolicySettings()
	}
	writeJSON(w, http.StatusOK, snapshot.Settings)
}

func validContentPolicySettings(settings contentPolicySettings) bool {
	return (settings.StoreMode == "none" || settings.StoreMode == "hash" || settings.StoreMode == "excerpt") && (settings.Mode == "off" || settings.Mode == "audit" || settings.Mode == "block") && settings.RetentionDays >= 1 && settings.RetentionDays <= 3650
}

func (s *Service) updateContentPolicySettings(w http.ResponseWriter, r *http.Request) {
	var in contentPolicySettingsInput
	if decode(r, &in) != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid content policy settings")
		return
	}
	current, err := s.loadContentPolicy(r.Context())
	if err != nil {
		current.Settings = defaultContentPolicySettings()
	}
	if in.Enabled != nil {
		current.Settings.Enabled = *in.Enabled
	}
	if in.StoreMode != nil {
		current.Settings.StoreMode = strings.TrimSpace(*in.StoreMode)
	}
	if in.RetentionDays != nil {
		current.Settings.RetentionDays = *in.RetentionDays
	}
	if in.Mode != nil {
		current.Settings.Mode = strings.TrimSpace(*in.Mode)
	}
	if !validContentPolicySettings(current.Settings) {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid content policy settings")
		return
	}
	if _, err := s.db.Exec(r.Context(), `update site_settings set request_audit_enabled=$1,request_audit_store_mode=$2,request_audit_retention_days=$3,content_policy_mode=$4,updated_at=now() where id=true`, current.Settings.Enabled, current.Settings.StoreMode, current.Settings.RetentionDays, current.Settings.Mode); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not save content policy settings")
		return
	}
	s.contentPolicyData.clear()
	s.audit(r, "content_policy.settings_updated", "site_settings", "content_policy", map[string]any{"enabled": current.Settings.Enabled, "store_mode": current.Settings.StoreMode, "retention_days": current.Settings.RetentionDays, "mode": current.Settings.Mode})
	writeJSON(w, http.StatusOK, current.Settings)
}

func contentPolicyRuleResponseFrom(rule contentPolicyRule, createdAt, updatedAt any) map[string]any {
	return map[string]any{"id": rule.ID, "name": rule.Name, "term": rule.Term, "action": rule.Action, "case_sensitive": rule.CaseSensitive, "enabled": rule.Enabled, "priority": rule.Priority, "created_at": createdAt, "updated_at": updatedAt}
}

func (s *Service) listContentPolicyRules(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(), `select id,name,term,action,case_sensitive,enabled,priority,created_at,updated_at from content_policy_rules order by priority asc,created_at asc limit $1`, maxContentPolicyRules)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var rule contentPolicyRule
		var createdAt, updatedAt any
		if rows.Scan(&rule.ID, &rule.Name, &rule.Term, &rule.Action, &rule.CaseSensitive, &rule.Enabled, &rule.Priority, &createdAt, &updatedAt) == nil {
			data = append(data, contentPolicyRuleResponseFrom(rule, createdAt, updatedAt))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func validPolicyRule(rule contentPolicyRule) bool {
	return strings.TrimSpace(rule.Name) != "" && len([]rune(rule.Name)) <= maxContentPolicyName && strings.TrimSpace(rule.Term) != "" && len([]rune(rule.Term)) <= maxContentPolicyTerm && (rule.Action == "block" || rule.Action == "audit") && rule.Priority >= 0 && rule.Priority <= 100000
}

func (s *Service) createContentPolicyRule(w http.ResponseWriter, r *http.Request) {
	var in contentPolicyRuleInput
	if decode(r, &in) != nil || in.Name == nil || in.Term == nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "name and term are required")
		return
	}
	rule := contentPolicyRule{Name: strings.TrimSpace(*in.Name), Term: strings.TrimSpace(*in.Term), Action: "block", Enabled: true, Priority: 100}
	if in.Action != nil {
		rule.Action = strings.TrimSpace(*in.Action)
	}
	if in.CaseSensitive != nil {
		rule.CaseSensitive = *in.CaseSensitive
	}
	if in.Enabled != nil {
		rule.Enabled = *in.Enabled
	}
	if in.Priority != nil {
		rule.Priority = *in.Priority
	}
	if !validPolicyRule(rule) {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid content policy rule")
		return
	}
	id, _ := randomID()
	actor := accountFromContext(r).userID
	if _, err := s.db.Exec(r.Context(), `insert into content_policy_rules(id,name,term,action,case_sensitive,enabled,priority,created_by,updated_by) values($1,$2,$3,$4,$5,$6,$7,nullif($8,'')::bigint,nullif($8,'')::bigint)`, id, rule.Name, rule.Term, rule.Action, rule.CaseSensitive, rule.Enabled, rule.Priority, actor); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create content policy rule")
		return
	}
	s.contentPolicyData.clear()
	s.audit(r, "content_policy.rule_created", "content_policy_rule", id, map[string]any{"name": rule.Name, "action": rule.Action, "enabled": rule.Enabled})
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func parsePolicyTerms(raw string) []string {
	seen := map[string]bool{}
	terms := []string{}
	for _, line := range strings.Split(raw, "\n") {
		term := strings.TrimSpace(line)
		if term == "" || strings.HasPrefix(term, "#") || seen[term] {
			continue
		}
		seen[term] = true
		terms = append(terms, term)
	}
	return terms
}

func (s *Service) batchCreateContentPolicyRules(w http.ResponseWriter, r *http.Request) {
	var in contentPolicyBatchInput
	if decode(r, &in) != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid content policy batch")
		return
	}
	terms := parsePolicyTerms(in.Terms)
	if len(terms) == 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", "no content policy terms provided")
		return
	}
	if len(terms) > maxContentPolicyBatchTerms {
		writeError(w, http.StatusBadRequest, "invalid_request", "too many content policy terms in one batch")
		return
	}
	rule := contentPolicyRule{Name: terms[0], Term: terms[0], Action: "block", Enabled: true, Priority: 100}
	if in.Action != nil {
		rule.Action = strings.TrimSpace(*in.Action)
	}
	if in.CaseSensitive != nil {
		rule.CaseSensitive = *in.CaseSensitive
	}
	if in.Enabled != nil {
		rule.Enabled = *in.Enabled
	}
	if in.Priority != nil {
		rule.Priority = *in.Priority
	}
	for _, term := range terms {
		rule.Term = term
		rule.Name = term
		if !validPolicyRule(rule) {
			writeError(w, http.StatusBadRequest, "invalid_request", "invalid content policy term: "+term)
			return
		}
	}
	var current int
	if err := s.db.QueryRow(r.Context(), `select count(*) from content_policy_rules`).Scan(&current); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	rows, err := s.db.Query(r.Context(), `select term from content_policy_rules where term = any($1::text[])`, terms)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	defer rows.Close()
	existing := map[string]bool{}
	for rows.Next() {
		var term string
		if rows.Scan(&term) == nil {
			existing[term] = true
		}
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	toInsert := []string{}
	for _, term := range terms {
		if !existing[term] {
			toInsert = append(toInsert, term)
		}
	}
	skipped := len(terms) - len(toInsert)
	if len(toInsert) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"created": 0, "skipped": skipped})
		return
	}
	if current+len(toInsert) > maxContentPolicyRules {
		writeError(w, http.StatusBadRequest, "invalid_request", "content policy rule limit reached")
		return
	}
	ids := make([]string, 0, len(toInsert))
	names := make([]string, 0, len(toInsert))
	actions := make([]string, 0, len(toInsert))
	caseSensitive := make([]bool, 0, len(toInsert))
	enabled := make([]bool, 0, len(toInsert))
	priorities := make([]int, 0, len(toInsert))
	for _, term := range toInsert {
		id, err := randomID()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "could not generate rule id")
			return
		}
		ids = append(ids, id)
		names = append(names, term)
		actions = append(actions, rule.Action)
		caseSensitive = append(caseSensitive, rule.CaseSensitive)
		enabled = append(enabled, rule.Enabled)
		priorities = append(priorities, rule.Priority)
	}
	actor := accountFromContext(r).userID
	if _, err := s.db.Exec(r.Context(), `insert into content_policy_rules(id,name,term,action,case_sensitive,enabled,priority,created_by,updated_by) select id,name,term,action,case_sensitive,enabled,priority,nullif($8,'')::bigint,nullif($8,'')::bigint from unnest($1::uuid[],$2::text[],$3::text[],$4::text[],$5::bool[],$6::bool[],$7::int[]) as t(id,name,term,action,case_sensitive,enabled,priority)`, ids, names, toInsert, actions, caseSensitive, enabled, priorities, actor); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create content policy rules")
		return
	}
	s.contentPolicyData.clear()
	s.audit(r, "content_policy.rules_batch_created", "content_policy_rule", "", map[string]any{"created": len(toInsert), "skipped": skipped, "action": rule.Action, "enabled": rule.Enabled, "priority": rule.Priority})
	writeJSON(w, http.StatusCreated, map[string]any{"created": len(toInsert), "skipped": skipped})
}

func (s *Service) updateContentPolicyRule(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if !policyUUIDPattern.MatchString(id) {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid rule id")
		return
	}
	var in contentPolicyRuleInput
	if decode(r, &in) != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid content policy rule")
		return
	}
	var rule contentPolicyRule
	if err := s.db.QueryRow(r.Context(), `select id,name,term,action,case_sensitive,enabled,priority from content_policy_rules where id=$1`, id).Scan(&rule.ID, &rule.Name, &rule.Term, &rule.Action, &rule.CaseSensitive, &rule.Enabled, &rule.Priority); err != nil {
		writeError(w, http.StatusNotFound, "not_found", "content policy rule not found")
		return
	}
	if in.Name != nil {
		rule.Name = strings.TrimSpace(*in.Name)
	}
	if in.Term != nil {
		rule.Term = strings.TrimSpace(*in.Term)
	}
	if in.Action != nil {
		rule.Action = strings.TrimSpace(*in.Action)
	}
	if in.CaseSensitive != nil {
		rule.CaseSensitive = *in.CaseSensitive
	}
	if in.Enabled != nil {
		rule.Enabled = *in.Enabled
	}
	if in.Priority != nil {
		rule.Priority = *in.Priority
	}
	if !validPolicyRule(rule) {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid content policy rule")
		return
	}
	actor := accountFromContext(r).userID
	if _, err := s.db.Exec(r.Context(), `update content_policy_rules set name=$1,term=$2,action=$3,case_sensitive=$4,enabled=$5,priority=$6,updated_by=nullif($7,'')::bigint,updated_at=now() where id=$8`, rule.Name, rule.Term, rule.Action, rule.CaseSensitive, rule.Enabled, rule.Priority, actor, id); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not update content policy rule")
		return
	}
	s.contentPolicyData.clear()
	s.audit(r, "content_policy.rule_updated", "content_policy_rule", id, map[string]any{"name": rule.Name, "action": rule.Action, "enabled": rule.Enabled})
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Service) deleteContentPolicyRule(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if !policyUUIDPattern.MatchString(id) {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid rule id")
		return
	}
	if _, err := s.db.Exec(r.Context(), `delete from content_policy_rules where id=$1`, id); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not delete content policy rule")
		return
	}
	s.contentPolicyData.clear()
	s.audit(r, "content_policy.rule_deleted", "content_policy_rule", id, nil)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Service) listRequestContentAudits(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := atoiOrDefault(q.Get("page"), 1)
	pageSize := atoiOrDefault(q.Get("page_size"), 50)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	where := []string{"1=1"}
	args := []any{}
	arg := 1
	add := func(condition string, value any) {
		where = append(where, condition+"$"+strconv.Itoa(arg))
		args = append(args, value)
		arg++
	}
	if value := strings.TrimSpace(q.Get("user_id")); value != "" {
		if _, err := strconv.ParseInt(value, 10, 64); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", "invalid user id")
			return
		}
		add("user_id=", value)
	}
	if value := strings.TrimSpace(q.Get("model")); value != "" {
		add("model=", value)
	}
	if value := strings.TrimSpace(q.Get("decision")); value == "allow" || value == "audit" || value == "block" {
		add("decision=", value)
	}
	if value := strings.TrimSpace(q.Get("request_id")); value != "" {
		add("request_id like ", value+"%")
	}
	if value := strings.TrimSpace(q.Get("rule_id")); value != "" {
		if !policyUUIDPattern.MatchString(value) {
			writeError(w, http.StatusBadRequest, "invalid_request", "invalid rule id")
			return
		}
		where = append(where, "$"+strconv.Itoa(arg)+"=any(matched_rule_ids)")
		args = append(args, value)
		arg++
	}
	if value := strings.TrimSpace(q.Get("start")); value != "" {
		if parsed, err := time.Parse(time.RFC3339, value); err == nil {
			add("created_at>=", parsed)
		}
	}
	if value := strings.TrimSpace(q.Get("end")); value != "" {
		if parsed, err := time.Parse(time.RFC3339, value); err == nil {
			add("created_at<=", parsed)
		}
	}
	whereClause := " where " + strings.Join(where, " and ")
	var total int
	if err := s.db.QueryRow(r.Context(), `select count(*) from request_content_audits`+whereClause, args...).Scan(&total); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	query := `select id,request_id,coalesce(user_id::text,''),coalesce(api_key_id::text,''),model,endpoint,decision,matched_rule_ids,request_bytes,content_length,content_hash,excerpt,created_at from request_content_audits` + whereClause + ` order by created_at desc limit $` + strconv.Itoa(arg) + ` offset $` + strconv.Itoa(arg+1)
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Query(r.Context(), query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id, requestID, userID, apiKeyID, model, endpoint, decision, hash, excerpt string
		var ruleIDs []string
		var requestBytes, contentLength int
		var createdAt any
		if rows.Scan(&id, &requestID, &userID, &apiKeyID, &model, &endpoint, &decision, &ruleIDs, &requestBytes, &contentLength, &hash, &excerpt, &createdAt) == nil {
			data = append(data, map[string]any{"id": id, "request_id": requestID, "user_id": userID, "api_key_id": apiKeyID, "model": model, "endpoint": endpoint, "decision": decision, "matched_rule_ids": ruleIDs, "request_bytes": requestBytes, "content_length": contentLength, "content_hash": hash, "excerpt": excerpt, "created_at": createdAt})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data, "total": total, "page": page, "page_size": pageSize})
}

func (s *Service) cleanupContentAudits(ctx context.Context) {
	if s.db == nil {
		return
	}
	settings := s.contentPolicy(ctx).Settings
	if settings.RetentionDays < 1 {
		return
	}
	_, _ = s.db.Exec(ctx, `delete from request_content_audits where created_at < now() - make_interval(days => $1)`, settings.RetentionDays)
}
