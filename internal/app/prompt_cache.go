package app

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

// promptPrefixCache stores recent prompts per model so that when the upstream
// reports zero cached tokens for a request whose user-facing prompt overlaps a
// previously-served prompt, the gateway can still surface a cache-friendly amount
// and bill the shared prefix at the cached-input rate. It is deliberately small
// and in-memory only: it is an accounting assist, not a correctness feature.
//
// Keys are a normalized, whitespace-collapsed rendering of the request's
// messages. A new prompt is scored against entries for the same model by common
// prefix length; the best match's cached token estimate is capped by the
// upstream-reported prompt token count.
type promptPrefixCache struct {
	mu      sync.Mutex
	enabled bool
	size    int
	// index bounds matches to recent prompts only.
	grace   time.Duration
	entries map[string]*modelPromptCache
}

type modelPromptCache struct {
	entries []promptCacheEntry
	next    int
	count   int
}

type promptCacheEntry struct {
	key    string
	tokens int64
	stored time.Time
}

const maxPromptKeyBytes = 1 << 20

func newPromptPrefixCache(enabled bool, size int) *promptPrefixCache {
	max := size
	if max < 1 || max > 1<<16 {
		max = 4096
	}
	return &promptPrefixCache{enabled: enabled, size: max, grace: 30 * time.Minute, entries: map[string]*modelPromptCache{}}
}

// cached scans the model's entries and returns a cached-token estimate for the
// given normalized prompt, or 0 when no useful prefix is cached. estimate is
// capped so it never exceeds the upstream-reported prompt token count (when that
// count is known and positive).
func (c *promptPrefixCache) cached(model, normalized string, promptTokens int64) int64 {
	if c == nil || !c.enabled || normalized == "" {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	bucket := c.entries[model]
	if bucket == nil {
		return 0
	}
	now := time.Now()
	best := int64(0)
	for remaining := bucket.count; remaining > 0; remaining-- {
		i := bucket.next - remaining
		if i < 0 {
			i += c.size
		}
		e := bucket.entries[i]
		if now.Sub(e.stored) > c.grace {
			bucket.entries[i] = promptCacheEntry{}
			bucket.count--
			continue
		}
		if e.key == "" || e.tokens <= 0 {
			continue
		}
		shared := promptPrefixTokens(e.key, normalized, e.tokens)
		if shared <= 0 {
			continue
		}
		if shared > best {
			best = shared
		}
	}
	if promptTokens > 0 && best > promptTokens {
		best = promptTokens
	}
	return best
}

// store remembers normalized so later, longer prompts that extend it can be
// billed partly at the cached-input rate. It records the base prompt's full
// token count, not the estimate.
func (c *promptPrefixCache) store(model, normalized string, tokens int64) {
	if c == nil || !c.enabled || normalized == "" || len(normalized) > maxPromptKeyBytes {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	bucket := c.entries[model]
	if bucket == nil {
		bucket = &modelPromptCache{}
		c.entries[model] = bucket
	}
	entry := promptCacheEntry{key: normalized, tokens: tokens, stored: time.Now()}
	if bucket.next == len(bucket.entries) {
		bucket.entries = append(bucket.entries, entry)
	} else {
		bucket.entries[bucket.next] = entry
	}
	bucket.next = (bucket.next + 1) % c.size
	bucket.count = min(bucket.count+1, c.size)
}

// normalizedPrompt renders the chat messages of a request body into a stable key
// for the prefix cache: JSON-encoded message content with whitespace collapsed.
// Requests without messages (or non-JSON bodies) yield "" and are not cached.
func normalizedPrompt(body []byte) string {
	var payload struct {
		Messages promptMessages `json:"messages"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return ""
	}
	return string(payload.Messages)
}

type promptMessages string

var promptBuffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func (p *promptMessages) UnmarshalJSON(raw []byte) error {
	*p = ""
	if len(raw) < 2 || raw[0] != '[' {
		return nil
	}
	compact := promptBuffers.Get().(*bytes.Buffer)
	defer func() {
		if compact.Cap() <= 128<<10 {
			clear(compact.Bytes()[:compact.Cap()])
			compact.Reset()
			promptBuffers.Put(compact)
		}
	}()
	if err := json.Compact(compact, raw); err != nil {
		return err
	}
	if compact.Len()-2 <= maxPromptKeyBytes {
		*p = promptMessages(compact.Bytes()[1 : compact.Len()-1])
	}
	return nil
}

func collapseWhitespace(s string) string {
	var b bytes.Buffer
	b.Grow(len(s))
	inString := false
	escaped := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if escaped {
			b.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' && inString {
			b.WriteByte(ch)
			escaped = true
			continue
		}
		if ch == '"' {
			inString = !inString
			b.WriteByte(ch)
			continue
		}
		if !inString && (ch == ' ' || ch == '\n' || ch == '\t' || ch == '\r') {
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

// promptPrefixTokens returns the cached-token estimate for an incoming prompt
// relative to a stored one. It only scores a pair when one normalized prompt is
// a prefix of the other (the JSON scaffolding shared by every pair must not be
// billed as cached content). A longer incoming prompt extends a cached full
// prompt (everything cached is "already seen"); a shorter one is billed in
// proportion to how much of the cached prompt remains.
func promptPrefixTokens(cachedKey, incoming string, cachedTokens int64) int64 {
	var shorter, longer string
	if len(cachedKey) <= len(incoming) {
		shorter, longer = cachedKey, incoming
	} else {
		shorter, longer = incoming, cachedKey
	}
	if len(shorter) == 0 || !strings.HasPrefix(longer, shorter) {
		return 0
	}
	if len(incoming) >= len(cachedKey) {
		return cachedTokens
	}
	return int64(float64(cachedTokens) * float64(len(incoming)) / float64(len(cachedKey)))
}
