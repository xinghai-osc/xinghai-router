export interface User { id: number; email: string; name: string; role: string; enabled: boolean; leaderboard_opt_in: boolean; leaderboard_mask_name: boolean; data_usage_enabled: boolean; max_concurrency: number | null; balance: number; reserved: number; available_asset: number; subscription_values: Record<string, number>; permissions: string[]; groups: string[]; inviter_id: number | null; inviter_email: string | null; inviter_name: string | null; created_at: string }
export interface Page<T> { data: T[]; total: number; page: number; page_size: number }
export type WorkspaceRole = 'owner' | 'admin' | 'member'
export interface Workspace { id: string; name: string; slug: string; owner_id: number; role: WorkspaceRole; is_personal: boolean; created_at: string; updated_at: string }
export interface WorkspaceForm { name: string; slug: string }
export interface WorkspaceMember { user_id: number; email: string; name: string; role: WorkspaceRole; created_at: string }
export interface WorkspaceMemberForm { email: string; role: 'admin' | 'member' }
export interface ApiKey { id: string; user_id: number; name: string; key_prefix: string; group_id: string; group_name: string; subscription_id: string; subscription_name: string; expires_at: string | null; revoked_at: string | null; last_used_at: string | null; created_at: string; revealable: boolean; allowed_models: string[] }
export interface KeyQuotaLimit { id: string; source: 'admin' | 'self_service'; window: 'minute' | 'day' | 'month' | 'total'; max_requests: number | null; max_tokens: number | null; max_cost: number | null; created_at: string }
export interface KeyQuotaUsage { window: string; requests: number; tokens: number; cost: number }
export interface KeyQuota { limits: KeyQuotaLimit[]; usage: KeyQuotaUsage[] }
export interface KeyQuotaForm { window: 'day' | 'month' | 'total'; max_requests?: number | null; max_tokens?: number | null; max_cost?: number | null }
/** `groups` holds group ids, not names — resolve them through /admin/groups. */
export interface RequestOverrides { delete: string[]; set: Record<string, unknown> }
export interface ChannelUsageWindow { window: string; used: number | null; limit: number | null; remaining: number | null; percent: number | null; reset_at?: string; unit?: string }
export interface Channel { id: string; name: string; base_url: string; avg_first_token_ms: number | null; upstream_balance: number | null; upstream_used: number | null; upstream_total: number | null; upstream_currency: string; upstream_usage_windows: ChannelUsageWindow[]; upstream_balance_supported: boolean; upstream_balance_error: string; upstream_balance_fetched_at: string | null; provider: 'openai' | 'openai_chat' | 'ollama' | 'kimi' | 'opencode_go' | 'minimax' | 'anthropic' | 'deepseek' | 'commandcode' | 'jev' | 'custom'; models: string[]; test_model: string; enabled: boolean; auto_disabled: boolean; auto_disable: boolean; disabled_reason: string; priority: number; weight: number; max_concurrency: number | null; last_test_time: string | null; last_error: string | null; response_time_ms: number; used_requests: number; used_tokens: number; groups: string[]; key_type: 'single' | 'multi'; key_count: number; upstream_path: string; upstream_format: string; request_overrides: RequestOverrides; ua_pool: string[]; proxy_url: string; proxy_username: string; has_proxy_password: boolean; created_at: string; updated_at: string; model_routes: ModelRoute[]; user_id: number | null; user_email: string; user_name: string; shared_data_only: boolean }

export interface ChannelKey { id: string; name: string; enabled: boolean; priority: number; last_checked_at: string | null; last_error: string | null; created_at: string; upstream_balance: number | null; upstream_used: number | null; upstream_total: number | null; upstream_currency: string; upstream_usage_windows: ChannelUsageWindow[]; upstream_balance_supported: boolean; upstream_balance_error: string; upstream_balance_fetched_at: string | null }
export interface ChannelKeyForm { name?: string; api_key?: string; priority?: number }
export interface ChannelKeyTestResult { success: boolean; status_code: number; latency_ms: number; reason?: string; auto_disabled: boolean; channel_disabled?: boolean }
export interface ChannelTestKeyResult { key_id: string; success: boolean; status_code: number; latency_ms: number; reason?: string; auto_disabled: boolean }
export interface ChannelTestResult { success: boolean; status_code: number; latency_ms: number; reason?: string; channel_disabled: boolean; keys: ChannelTestKeyResult[] }
export interface MiniMaxBalanceCredentials { configured: boolean; group_id: string }
export interface MiniMaxBalanceCredentialsForm { cookie: string; group_id: string }
export interface ChannelBalance { balance: number | null; used: number | null; total: number | null; currency: string; usage_windows: ChannelUsageWindow[]; supported: boolean; fetched_at: string }

export interface ChannelQuotaLimit { id: string; window: 'minute' | 'day' | 'month'; max_requests: number | null; max_tokens: number | null; created_at: string }
export interface ChannelQuotaUsage { window: string; max_requests: number | null; max_tokens: number | null; requests: number; tokens: number }
export interface ChannelQuota { limits: ChannelQuotaLimit[]; usage: ChannelQuotaUsage[] }
export interface ChannelQuotaForm { window: 'minute' | 'day' | 'month'; max_requests?: number | null; max_tokens?: number | null }
export interface ChannelUsageStats {
  total_requests: number
  success_count: number
  error_count: number
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  total_cost: string
  avg_duration_ms: number
  avg_first_token_ms: number | null
}

export interface ModelRoute { id: string; public_model: string; upstream_model: string; channel_id?: string; priority: number; weight: number; enabled: boolean; hidden: boolean; created_at: string }
export interface ModelRouteForm { public_model: string; upstream_model: string; priority?: number; weight?: number; hidden?: boolean }
export interface Group { id: string; name: string; display_name: string | null; description: string | null; multiplier: number; max_concurrency: number | null; public: boolean; created_at: string }
export interface GroupUpdate { id: string; multiplier: number; max_concurrency: number | null; public: boolean; display_name?: string; description?: string }
export interface RequestLog { request_id: string; user_id: number | null; user_name: string; api_key_id: string | null; key_name: string; channel_id: string | null; channel_name: string; channel_key_id: string | null; channel_key_name: string; group_id: string | null; group_name: string; model: string; status_code: number; prompt_tokens: number | null; completion_tokens: number | null; total_tokens: number | null; duration_ms: number; first_token_ms: number | null; error_code: string | null; error_detail: string; client_ip: string; user_agent: string; request_path: string; upstream_path: string; created_at: string }
export interface Account { id: number; email: string; name: string; role: string; avatar_url: string; permissions: string[]; balance: number; reserved: number; pending_settlement: number; leaderboard_opt_in: boolean; leaderboard_mask_name: boolean; data_usage_enabled: boolean; must_change_password?: boolean }
export interface ImagePrice { size: string; quality: string; price: number }
export interface ThinkingPrice { input_per_million: number; cached_input_per_million: number; output_per_million: number }
export interface ServiceTierPrice { input_per_million: number; cached_input_per_million: number; output_per_million: number }
export interface DimensionPrices {
  cache_write_per_million?: number | null
  cache_write_5m_per_million?: number | null
  cache_write_1h_per_million?: number | null
  audio_input_per_million?: number | null
  audio_output_per_million?: number | null
  image_input_per_million?: number | null
  image_output_per_million?: number | null
  audio_per_million_characters?: number | null
  audio_per_second?: number | null
  video_per_second?: number | null
  tool_per_call?: number | null
  images?: ImagePrice[]
  thinking_prices?: Record<string, ThinkingPrice>
  service_tiers?: Record<string, ServiceTierPrice>
}
export interface UsageFacts {
  input_tokens?: number
  output_tokens?: number
  cache_read_tokens?: number
  cache_write_tokens?: number
  cache_write_5m_tokens?: number
  cache_write_1h_tokens?: number
  image_count?: number
  audio_input_tokens?: number
  audio_output_tokens?: number
  image_input_tokens?: number
  image_output_tokens?: number
  tool_calls?: number
  audio_characters?: number
  audio_seconds?: number
  video_seconds?: number
  usage_source?: string
  pricing_version?: string
  image_size?: string
  image_quality?: string
  thinking_level?: string
}
export interface BillingSnapshot {
  usage: UsageFacts
  cost: number
  amount: string
  computed_amount: string
  status: string
  error?: string
  pricing: {
    version: string
    priced_at: string
    billing_mode: string
    currency: string
    input_per_million: number
    cached_input_per_million: number
    output_per_million: number
    dimension_prices: DimensionPrices
  }
  exchange: { currency: string; base_currency: 'POINTS' | 'CNY'; rate_to_base: number }
  multipliers: { model: number; group: number }
  rounding: { mode: 'HALF_UP'; scale: number }
  adjustment?: { reason: string; limit: string; amount: string }
}
export interface Pricing { id: string; model: string; input_per_million: number; cached_input_per_million: number; output_per_million: number; multiplier: number; currency: string; dimension_prices: DimensionPrices; enabled: boolean; updated_at: string }
export interface PricingTier { id: string; model: string; from_tokens: number; input_per_million: number; cached_input_per_million: number; output_per_million: number; created_at: string }
export interface PricingTierForm { id?: string; model: string; from_tokens: number; input_per_million: number; cached_input_per_million: number; output_per_million: number }
export interface PricingTimeRule { id: string; model: string; name: string; start_minute: number; end_minute: number; weekdays: string; input_per_million: number; cached_input_per_million: number; output_per_million: number; enabled: boolean; created_at: string }
export interface PricingTimeRuleForm { id?: string; model: string; name: string; start_minute: number; end_minute: number; weekdays: string; input_per_million: number; cached_input_per_million: number; output_per_million: number; enabled?: boolean }
export interface ExchangeRate { currency: string; rate_to_base: number; points_per_unit: number; enabled: boolean; updated_at: string }
export interface ExchangeRateForm { currency: string; rate_to_base: number; points_per_unit: number; enabled: boolean }
export interface CatalogGroup { id: string; name: string; multiplier: number; public: boolean; display_name?: string | null }
export interface ModelCatalogMetadata {
  description: string | null
  input_modalities: string[]
  output_modalities: string[]
  context_window: number | null
}
export interface ModelCatalogPerformance {
  requests: number | null
  success_rate: number | null
  avg_latency_ms: number | null
  avg_first_token_ms: number | null
}
export interface CatalogModel {
  id: string
  model: string
  provider: string
  provider_slug: string
  currency: string
  input_per_million: number | null
  cached_input_per_million: number | null
  output_per_million: number | null
  multiplier: number | null
  description: string | null
  input_modalities: string[]
  output_modalities: string[]
  context_window: number | null
  performance: ModelCatalogPerformance | null
  groups: CatalogGroup[]
  requires_data_transfer_consent: boolean
}
export interface ModelReasoningEfforts {
  supported_levels: string[]
  default_level?: string
}
export interface ModelAPICapabilities {
  anthropic_messages?: { system_prompt_update: 'leading-only' | 'in-history' }
}
export interface GatewayModel {
  id: string
  object: 'model'
  created: number
  owned_by: string
  name: string
  input_modalities: string[]
  output_modalities: string[]
  context_window: number
  max_output_tokens: number
  reasoning_efforts?: ModelReasoningEfforts
  api_capabilities?: ModelAPICapabilities
  requires_data_transfer_consent: boolean
}
export interface GatewayModelList {
  object: 'list'
  data: GatewayModel[]
  models: Record<string, GatewayModel>
}
export interface ModelMetadata {
  id: string
  model: string
  name: string
  owned_by: string
  description: string
  input_modalities: string[]
  output_modalities: string[]
  context_window: number | null
  max_output_tokens: number | null
  reasoning_efforts: ModelReasoningEfforts | null
  api_capabilities: ModelAPICapabilities | null
  requires_data_transfer_consent: boolean
  created_at?: string
  updated_at?: string
}
export type ModelMetadataForm = Omit<ModelMetadata, 'id' | 'created_at' | 'updated_at'>
export interface ModelPerformanceGroup { group_id: string; group_name: string; requests: number; tps: number; avg_latency_ms: number; avg_first_token_ms: number | null; success_rate: number }
export interface ModelPerformancePoint { timestamp: string; requests: number; failed_requests: number; tps: number; avg_latency_ms: number | null; avg_first_token_ms: number | null; success_rate: number | null }
export interface ModelPerformanceSeries { group_id: string; points: ModelPerformancePoint[] }
export interface ModelPerformance { model: string; window_hours: number; window_start: string; bucket_minutes: number; groups: ModelPerformanceGroup[]; series: ModelPerformanceSeries[]; updated_at: string }
export interface ModelProvider { id: string; name: string; slug: string; prefixes: string[]; priority: number }
export interface ActiveUsageRequest { request_id: string; model: string; created_at: string; user_id?: string | number; user_name?: string; key_name: string }
export interface UsageRecord { request_id: string; model: string; prompt_tokens: number; cached_prompt_tokens: number; completion_tokens: number; cost: string; status: string; created_at: string; client_ip: string; user_agent: string; error: string; key_name: string; subscription: boolean; duration_ms: number; first_token_ms: number | null; group_name: string; usage_facts: UsageFacts | null; billing_snapshot: Partial<BillingSnapshot> | null; request_path: string; upstream_path: string }

export interface AccountUsageSummary { requests: number; tokens: number; cost: string }
export interface AccountUsageStats { requests: number; tokens: number; cost: number; rpm: number; tpm: number }
export interface DailyUsageRecord { day: string; requests: number; prompt_tokens: number; completion_tokens: number }
export interface ActivityLog { id: string; type: 'request' | 'login' | 'register' | 'logout' | 'topup' | 'operation'; action: string; user_id: number | null; user_name: string; model: string; group_id: string; group_name: string; status_code: number | null; duration_ms: number | null; first_token_ms: number | null; prompt_tokens: number; completion_tokens: number; total_tokens: number; cost: number; details: Record<string, unknown>; created_at: string }
export interface LedgerEntry { id: string; amount: string; balance_after: string; kind: string; request_id: string | null; note: string | null; created_at: string; settlement_status: 'not_applicable' | 'pending' | 'processing' | 'settled' | 'failed'; settlement_date: string | null; settled_at: string | null; settlement_error?: string; daily?: boolean; business_date?: string | null; call_count?: number }
export interface AdminLedgerEntry extends LedgerEntry { user_id: number; user_email: string; user_name: string }

export type RewardStatus = 'pending' | 'credited' | 'rejected' | 'withdrawn'
export type RiskProbeStatus = 'completed' | 'timeout' | 'unsupported' | 'error' | 'disabled'
export type RiskPurpose = 'register' | 'oauth' | 'checkin'
export interface RiskProbeSettings { enabled: boolean; stun_urls: string[]; timeout_ms: number; notice_version: string }
export interface RiskContextBody { purpose: RiskPurpose; status: RiskProbeStatus; addresses: string[] }
export interface RiskContextResult { id: string; expires_at: string }
export interface RewardRiskSettings {
  enabled: boolean
  auto_ban_enabled: boolean
  webrtc_enabled: boolean
  stun_urls: string[]
  window_hours: number
  username_similarity: number
  similar_accounts: number
  burst_minutes: number
  burst_accounts: number
  registrations_per_ip: number
  checkins_per_ip: number
  checkins_per_browser: number
  invitations_per_inviter: number
  version: number
}
export type RewardRiskSettingsForm = Omit<RewardRiskSettings, 'version'>
export interface RewardRiskClaim { id: string; user_id: number; user_name: string; email: string; origin_user_id: number; source: 'invitation' | 'checkin'; source_id: string; amount: string; status: RewardStatus; reasons: string[]; created_at: string; updated_at: string }
export interface RewardRiskEvent { id: string; user_id: number; user_name: string; email: string; action: string; decision: 'allow' | 'review' | 'ban'; reasons: string[]; details: Record<string, unknown>; created_at: string }
export interface RewardRiskBan { id: string; user_id: number; user_name: string; email: string; rule_version: number; details: Record<string, unknown>; observation_id: string | null; banned_at: string; released_at: string | null; released_by: number | null; release_reason: string }
export interface CheckinResult { checked_in: boolean; already_checked_in: boolean; checkin_date: string; streak?: number; reward?: number; reward_status: RewardStatus; scheduled_reward?: number }
export interface CheckinEntry { checkin_date: string; streak: number; reward: string; reward_status: RewardStatus; created_at: string }
export interface CheckinStatus { checked_in: boolean; data: CheckinEntry[] }
export interface AdminCheckin { user_id: number; email: string; user_name: string; checkin_date: string; streak: number; reward: string; created_at: string }
export interface PaymentOrder { order_no: string; payment_type: string; amount: string; status: 'pending' | 'paid' | 'failed' | 'expired'; provider_trade_no?: string; paid_at: string | null; created_at: string }
export interface PaymentMethod { id: string; code: string; name: string; enabled: boolean; created_at: string | null }
export interface PaymentSettings { enabled: boolean; base_url: string; merchant_id: string; has_merchant_key: boolean; public_base_url: string; methods: PaymentMethod[] }
export interface ModelRanking { rank: number; previous_rank?: number; model_name: string; vendor: string; total_tokens: number; share: number; growth_pct: number }
export interface VendorRanking { rank: number; vendor: string; total_tokens: number; share: number; growth_pct: number; models_count: number; top_model: string }
export interface RankingMover { model_name: string; vendor: string; rank_delta: number; current_rank: number; growth_pct: number }
export interface UserRanking { rank: number; name: string; total_tokens: number; total_cost: number; share: number; growth_pct: number; requests: number; top_model: string }
export type RankingPeriod = 'today' | 'week' | 'month' | 'year'
export interface Rankings { period: string; models: ModelRanking[]; vendors: VendorRanking[]; top_movers: RankingMover[]; top_droppers: RankingMover[]; users: UserRanking[]; total_tokens: number; updated_at: string }
export type FeaturedLocale = 'zh' | 'zh-Hant' | 'en'
export type FeaturedCopyField = 'badge' | 'title' | 'body' | 'cta'
export type FeaturedCopy = Record<FeaturedLocale, Record<FeaturedCopyField, string>>
export interface SiteSettings { frontend_version?: import('./frontend-version').FrontendVersion; name: string; points_name: string; icon_url: string; announcement: string; homepage_video_url?: string; contact_email?: string; api_base_urls: string[]; auto_disable_failed_channels: boolean; maintenance_mode?: boolean; invitations_enabled?: boolean; registration_email_whitelist_enabled?: boolean; registration_email_alias_blocked?: boolean; featured_enabled: boolean; featured_model: string; featured_copy: FeaturedCopy; captcha_provider?: string; geetest_enabled?: boolean; geetest_captcha_id?: string; corptcha_site_id?: string; email_verification_enabled?: boolean; oauth_providers?: string[]; risk_probe?: RiskProbeSettings }
export interface AdminSiteSettings { frontend_version?: import('./frontend-version').FrontendVersion; name: string; points_name: string; icon_url: string; announcement: string; homepage_video_url: string; contact_email: string; api_base_urls: string[]; auto_disable_failed_channels: boolean; maintenance_mode: boolean; featured_enabled: boolean; featured_model: string; featured_copy: FeaturedCopy; captcha_provider: string; geetest_captcha_id: string; has_geetest_captcha_key: boolean; corptcha_site_id: string; has_corptcha_secret: boolean; smtp_host: string; smtp_port: string; smtp_username: string; has_smtp_password: boolean; smtp_from: string; public_base_url: string; invitations_enabled: boolean; inviter_reward: string; invitee_reward: string; checkin_base_reward: string; checkin_streak_bonus: string; checkin_max_bonus_days: number; registration_email_whitelist_enabled: boolean; registration_email_whitelist: string[]; registration_email_alias_blocked: boolean }
export interface Notification { id: string; title: string; content: string; enabled: boolean; sort_order: number; created_at: string; updated_at: string }
export interface NotificationForm { title: string; content: string; enabled: boolean; sort_order: number }
export interface Invitation { id: string; name: string; email: string; reward: string; inviter_reward_status: string; invitee_reward_status: string; created_at: string }
export interface InvitationSummary { enabled: boolean; code: string; inviter_reward: string; invitee_reward: string; data: Invitation[] }
export interface ReliabilitySettings { retry_count: number; retry_status_codes: string; health_check_mode: 'off' | 'scheduled_all' | 'passive_recovery'; health_check_interval_minutes: number; health_check_auto_recover: boolean; health_check_channel_ids: string; auto_disable_on_test_failure: boolean; auto_disable_slow_seconds: number; auto_disable_status_codes: string; auto_disable_keywords: string; request_body_timeout_seconds: number }
export interface ContentPolicySettings { request_audit_enabled: boolean; request_audit_store_mode: 'none' | 'hash' | 'excerpt'; request_audit_retention_days: number; content_policy_mode: 'off' | 'audit' | 'block' }
export interface ContentPolicyRule { id: string; name: string; term: string; action: 'block' | 'audit'; case_sensitive: boolean; enabled: boolean; priority: number; created_at: string; updated_at: string }
export interface ContentPolicyBatchResult { created: number; skipped: number }
export interface RequestContentAudit { id: string; request_id: string; user_id: number | null; api_key_id: string; model: string; endpoint: string; decision: 'allow' | 'audit' | 'block'; matched_rule_ids: string[]; request_bytes: number; content_length: number; content_hash: string; excerpt: string; created_at: string }

export interface ConversationCacheSettings { conversation_cache_enabled: boolean; conversation_cache_retain: boolean; conversation_cache_retention_hours: number }

export interface ConversationLog {
  id: string
  request_id: string
  user_id: number | null
  api_key_id: string
  model: string
  status_code: number
  stream: boolean
  duration_ms: number
  first_token_ms: number | null
  created_at: string
}

export interface ConversationLogDetail extends ConversationLog {
  request_body: unknown
  response_body: unknown
}

export interface SessionAffinity {
  session: string
  session_prefix: string
  session_length: number
  user_id: number
  user_name: string
  group_id: string
  group_name: string
  model: string
  channel_id: number
  channel_name: string
  channel_key_id: string
  channel_key_name: string
  expires_at: string
}

export interface SessionAffinityPurgeResult { ok: boolean; removed: number }

export interface PaymentRedirect { order_no: string; amount: string; status: 'pending' | 'paid'; pay_url?: string; subscription_id?: string }
export interface BalanceSubscriptionResult { order_no: string; subscription_id: string; amount: string; points: string; status: 'paid'; balance: string }

export interface AccountGroups { data: string[]; groups: Group[]; user_groups: string[]; user_group: string }

export interface UsageLog {
  request_id: string
  user_id: number | null
  user_name: string
  api_key_id: string | null
  key_name: string
  channel_id: string | null
  channel_name: string
  channel_key_id: string | null
  channel_key_name: string
  group_id: string
  group_name: string
  model: string
  status_code: number
  prompt_tokens: number | null
  completion_tokens: number | null
  total_tokens: number | null
  cached_prompt_tokens: number
  duration_ms: number
  first_token_ms: number | null
  error_code: string | null
  error_detail: string
  client_ip: string
  user_agent: string
  request_path: string
  upstream_path: string
  cost: string
  subscription: boolean
  usage_facts?: { reasoning_effort?: string; reasoning_tokens?: number }
  created_at: string
  usage_facts: UsageFacts | null
  billing_snapshot: Partial<BillingSnapshot> | null
}

export type UsageLogPage = Page<UsageLog> | { data: UsageLog[]; page: number; page_size: number; has_more: boolean }

export interface UsageStats {
  rpm: number
  tpm: number
  total_requests: number
  success_count: number
  error_count: number
  prompt_tokens: number
  cached_prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  total_cost: string
  avg_duration_ms: number
  avg_first_token_ms: number | null
  breakdown?: UsageStatBreakdown[]
}

export interface UsageStatsRow {
  key: string
  name: string
  total_tokens: number
  prompt_tokens: number
  completion_tokens: number
  cache_hit_tokens: number
  cache_hit_rate: number
  uncached_input_tokens: number
  cache_write_tokens: number
  requests: number
  cost: number
}

export type UsageStatsPage = Page<UsageStatsRow>

export type ConcurrencyScope = 'channel' | 'user' | 'group'

export interface ConcurrencyStatusEntry {
  id: string
  name: string
  email?: string
  limit: number
  /** In-flight count the limit is enforced against (shared across replicas in cluster mode). */
  current: number
  /** This replica's own in-flight count; all that is knowable without a limit. */
  local: number
}

export interface ConcurrencyStatusScope {
  scope: ConcurrencyScope
  limit: number
  current: number
  /** Entries listed only because they have requests in flight, with no limit set. */
  unlimited: number
  entries: ConcurrencyStatusEntry[]
}

export interface ConcurrencyStatus {
  deployment_mode: 'single' | 'cluster'
  /** True when the counts are shared by every replica, false when process-local. */
  shared: boolean
  generated_at: string
  scopes: ConcurrencyStatusScope[]
}

export interface UsageStatBreakdown {
  period: string
  requests: number
  prompt_tokens: number
  cached_prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  avg_first_token_ms: number | null
  cost: string
}

export type BillingPeriod = 'hour' | 'day' | 'week' | 'month' | 'year'

export type OveragePolicy = 'allow_wallet' | 'block'

export interface SubscriptionPlanModelQuota {
  model: string
  max_requests_per_period: number | null
  max_credit_per_period: number | null
}

export interface SubscriptionModelUsage {
  model: string
  requests: number
  credit: number
}

export interface SubscriptionTierPrice {
  id: string
  billing_period: BillingPeriod
  price: string
  currency: string
  points_price: string
  credit_amount: string
  max_requests_per_period: number | null
  max_credit_per_period: number | null
  enabled: boolean
  sort_order: number
}

export interface SubscriptionTier {
  id: string
  subscription_id: string
  level: number
  name: string
  description: string
  credit_amount: string
  group_id: string
  group_name: string
  model_whitelist: string[]
  max_requests_per_period: number | null
  max_credit_per_period: number | null
  overage_policy: OveragePolicy
  model_quotas: SubscriptionPlanModelQuota[]
  prices: SubscriptionTierPrice[]
  sort_order: number
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface SubscriptionProduct {
  id: string
  name: string
  description: string
  sort_order: number
  enabled: boolean
  tiers: SubscriptionTier[]
  created_at: string
  updated_at: string
}

export interface UserSubscription {
  id: string
  user_id: number
  subscription_id: string
  product_name: string
  tier_id: string
  tier_name: string
  tier_level: number
  display_name: string
  status: 'pending' | 'active' | 'expired' | 'cancelled'
  current_period_start: string | null
  current_period_end: string | null
  auto_renew: boolean
  cancelled_at: string | null
  created_at: string
  updated_at: string
  price: string
  currency: string
  billing_period: BillingPeriod
  credit_amount: string
  group_id: string
  group_name: string
  model_whitelist: string[]
  max_requests_per_period: number | null
  max_credit_per_period: number | null
  overage_policy: OveragePolicy
  model_quotas: SubscriptionPlanModelQuota[]
  usage_requests: number
  usage_credit: number
  model_usage: SubscriptionModelUsage[]
  reset_card_count: number
}

/** Quote for moving a running subscription instance to a higher tier of the same product. */
export interface SubscriptionUpgrade {
  subscription_id: string
  product_id: string
  from_tier_id: string
  from_tier_name: string
  from_display_name: string
  from_tier_level: number
  to_tier_id: string
  billing_period: BillingPeriod
  currency: string
  amount: string
  points_amount: string
  credit_amount: string
  current_period_start: string | null
  current_period_end: string | null
}

export interface SubscriptionOrder {
  id: string
  order_no: string
  subscription_id: string
  tier_id: string
  plan_name: string
  provider: string
  payment_type: string
  amount: string
  billing_period: BillingPeriod
  status: 'pending' | 'paid' | 'failed' | 'expired'
  provider_trade_no?: string
  period_kind: 'new' | 'renewal' | 'upgrade'
  paid_at: string | null
  created_at: string
}

export interface OrderRecord {
  order_no: string
  order_type: 'payment' | 'subscription'
  plan_name: string
  payment_type: string
  amount: string
  status: 'pending' | 'paid' | 'failed' | 'expired'
  provider_trade_no?: string
  period_kind: string
  paid_at: string | null
  created_at: string
}

export interface AdminOrder extends OrderRecord {
  user_id: number
  user_email: string
  user_name: string
}

export interface InvoiceSettings { enabled: boolean; need_pay_tax: boolean }

export type RedemptionRewardType = 'balance' | 'subscription'

export interface RedemptionCode {
  id: string
  batch_id: string
  code: string
  reward_type: RedemptionRewardType
  amount: string
  tier_id: string
  tier_name: string
  billing_period: BillingPeriod
  period_days: number | null
  max_uses: number
  used_count: number
  expires_at: string | null
  enabled: boolean
  note: string
  redeemed_by: number | null
  redeemed_at: string | null
  created_at: string
  updated_at: string
}

export interface RedemptionCodeRedemption {
  id: string
  code_id: string
  code: string
  user_id: number
  user_email: string
  user_name: string
  amount: string
  tier_id: string
  tier_name: string
  subscription_id: string
  created_at: string
}

export interface RedemptionCodeForm {
  reward_type: RedemptionRewardType
  amount: string
  tier_id: string
  billing_period: BillingPeriod
  period_days: number | null
  max_uses: number
  quantity: number
  expires_at: string
  note: string
}

export interface RedemptionResult {
  reward_type: RedemptionRewardType
  amount?: string
  subscription_id?: string
  tier_id?: string
  tier_name?: string
}

export interface RedemptionCodeUpdate {
  enabled?: boolean
  expires_at?: string | null
  note?: string
  max_uses?: number
}

export interface ResetCard {
  id: string
  batch_id: string
  subscription_id: string
  user_id: number
  user_email: string
  user_name: string
  tier_id: string
  tier_name: string
  enabled: boolean
  expires_at: string | null
  note: string
  used_by: number | null
  used_at: string | null
  created_at: string
  updated_at: string
}

export interface ResetCardForm {
  subscription_id: string
  quantity: number
  expires_at: string
  note: string
}

export interface ResetCardUpdate {
  enabled?: boolean
  expires_at?: string | null
  note?: string
}

export interface ResetCardByPlanForm {
  tier_id: string
  status: string
  quantity: number
  expires_at: string
  note: string
}

export interface ResetCardAllForm {
  status: string
  quantity: number
  expires_at: string
  note: string
}

export interface AccountResetCard {
  id: string
  subscription_id: string
  enabled: boolean
  expires_at: string | null
  note: string
  used_at: string | null
  created_at: string
  available: boolean
}
export interface AdminInvoiceSettings { enabled: boolean; base_url: string; client_id: string; has_client_secret: boolean; need_pay_tax: boolean }
export interface AdminInvoiceSettingsForm { enabled: boolean; base_url: string; client_id: string; client_secret: string; need_pay_tax: boolean }
export interface InvoiceEligibleOrder { order_no: string; invoice_no: string; order_type: 'payment' | 'subscription'; plan_name: string; amount: string; paid_at: string | null }
export interface InvoiceCheckout { taxOrderNo: string; payUrl: string }
export interface InvoiceValidatedOrder { platformOrderId: number | null; orderNo: string; externalNo: string; productName: string; amount: string; currency: string; paidAt: string; verifiedAt: string; transactionId?: string }
export interface InvoiceValidation {
  orders: InvoiceValidatedOrder[]
  totalAmount: string
  currency: string
  taxAmount: string
  taxPaidAmount: string
  taxDueAmount: string
  taxPayments: Record<string, InvoiceCheckout>
  taxOrderNo: string
  payUrl: string
}
export interface InvoiceApplication {
  id: string
  application_id: string
  status: 'pending' | 'approved' | 'rejected' | 'completed' | 'canceled'
  buyer_type: 'individual' | 'company'
  title: string
  recipient_email: string
  total_amount: string
  currency: string
  need_pay_tax: boolean
  created_at: string
}
export interface InvoiceCreateResult { id: string; application_id: string; status: 'pending' }
export interface InvoiceTaxStatus { paid: boolean }

export interface AdminSubscription {
  id: string
  user_id: number
  email: string
  user_name: string
  tier_id: string
  subscription_id: string
  product_name: string
  tier_level: number
  tier_name: string
  display_name: string
  plan_name: string
  status: 'pending' | 'active' | 'expired' | 'cancelled'
  current_period_start: string | null
  current_period_end: string | null
  auto_renew: boolean
  cancelled_at: string | null
  created_at: string
  updated_at: string
  max_requests_per_period: number | null
  max_credit_per_period: number | null
  remaining_requests: number | null
  remaining_credit: number | null
  model_quota_count: number
  billing_period: BillingPeriod
}

export interface AdminUserSubscriptionModelUsage {
  model: string
  max_requests_per_period: number | null
  max_credit_per_period: number | null
  remaining_requests: number | null
  remaining_credit: number | null
}

export interface AdminUserSubscription {
  id: string
  tier_id: string
  subscription_id: string
  product_name: string
  tier_level: number
  tier_name: string
  display_name: string
  status: 'pending' | 'active' | 'expired' | 'cancelled'
  current_period_start: string | null
  current_period_end: string | null
  auto_renew: boolean
  cancelled_at: string | null
  created_at: string
  updated_at: string
  max_requests_per_period: number | null
  max_credit_per_period: number | null
  remaining_requests: number | null
  remaining_credit: number | null
  billing_period: BillingPeriod
  price: string
  currency: string
  model_usage: AdminUserSubscriptionModelUsage[]
}

export interface AdminCreateSubscriptionForm {
  tier_id: string
  billing_period: BillingPeriod
  period_days: number | null
  start_at: string
  end_at: string
  auto_renew: boolean
}

export interface AdminUpdateSubscriptionForm {
  status?: string
  current_period_start?: string | null
  current_period_end?: string | null
  auto_renew?: boolean
  remaining_requests?: number
  remaining_credit?: number
}

export interface PublicActivityItem {
  model: string
  status_code: number
  duration_ms: number
  first_token_ms: number | null
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  created_at: string
}

export interface AuditLog {
  id: string
  action: string
  actor: string
  entity_type: string
  entity_id: string
  details: Record<string, unknown> | null
  client_ip: string
  forwarded_for: string
  user_agent: string
  browser: string
  browser_version: string
  operating_system: string
  operating_system_version: string
  device_type: string
  is_bot: boolean
  request_method: string
  request_path: string
  request_id: string
  created_at: string
}

export interface OAuthProvider {
  id: string
  client_id: string
  enabled: boolean
  has_client_secret: boolean
  created_at: string
  updated_at: string
}

export interface OAuthProviderForm {
  client_id: string
  client_secret: string
  enabled: boolean
}

export interface OAuthConnection {
  provider: string
  provider_username: string
  provider_avatar_url: string
  created_at: string
}

export interface Cluster {
  id: string
  name: string
  description: string
  endpoint: string
  enabled: boolean
  manager_id: number | null
  instance_count: number
  created_at: string
  updated_at: string
}
export interface Node {
  id: string
  cluster_id: string
  cluster_name: string
  name: string
  address: string
  endpoint: string
  enabled: boolean
  ssh_host: string
  ssh_port: number
  ssh_user: string
  ssh_auth_method: 'password' | 'private_key'
  ssh_host_key: string
  has_ssh_host_key: boolean
  deploy_path: string
  router_image: string
  deploy_status: 'idle' | 'pending' | 'running' | 'success' | 'failed'
  deploy_message: string
  deploy_started_at: string | null
  deploy_finished_at: string | null
  created_at: string
}
export interface NodeForm {
  name: string
  address?: string
  ssh_host: string
  ssh_port: number
  ssh_user: string
  ssh_auth_method: 'password' | 'private_key'
  ssh_password?: string
  ssh_private_key?: string
  ssh_passphrase?: string
  ssh_host_key: string
  deploy_path?: string
  router_image?: string
  deploy?: boolean
}
export interface Instance {
  id: string
  cluster_id: string
  name: string
  address: string
  endpoint: string
  enabled: boolean
  created_at: string
}
export interface ClusterResponsibility { id: string; cluster_id?: string; instance_id?: string; responsibility?: string; created_at?: string; [key: string]: unknown }
export interface ClusterForm { name: string; endpoint?: string; description?: string; enabled?: boolean }
export interface InstanceForm { name: string; address: string; metadata?: Record<string, unknown>; enabled?: boolean }

export interface MigrationRequest {
  id: string
  status: 'idle' | 'running' | 'completed' | 'failed'
  source_driver: string
  step: string
  current: number
  total: number
  detail: string
  error: string
  started_at: string | null
  finished_at: string | null
  created_at: string
}

export function clearLegacySession(): void {
  if (!import.meta.client) return
  document.cookie = 'xinghai.admin-token=; Path=/; Max-Age=0; SameSite=Strict'
  try {
    localStorage.removeItem('xinghai.admin-token')
    sessionStorage.removeItem('xinghai.admin-token')
  } catch {
    return
  }
}

type ReauthenticationHandler = () => Promise<boolean>
let reauthenticationHandler: ReauthenticationHandler | null = null
let sessionExpiredHandler: (() => void) | null = null
let sessionGeneration = 0
let verificationGeneration = 0
let verificationRequest: Promise<SessionResult> | null = null

export function setReauthenticationHandler(handler: ReauthenticationHandler | null): void {
  if (import.meta.client) reauthenticationHandler = handler
}

export function setSessionExpiredHandler(handler: (() => void) | null): void {
  if (import.meta.client) sessionExpiredHandler = handler
}

let workspaceScopeId: string | null = null
let workspaceGeneration = 0
let workspaceController: AbortController | null = null

export function setWorkspaceRequestScope(id: string | null): void {
  if (!import.meta.client) return
  workspaceController?.abort()
  workspaceGeneration += 1
  workspaceScopeId = id
  workspaceController = id ? new AbortController() : null
}

function isWorkspaceRequest(path: string): boolean {
  return /^\/account\/(?:keys|usage)(?:\/|\?|$)/.test(path)
}

export function invalidateSessionRequests(): void {
  if (!import.meta.client) return
  sessionGeneration += 1
  setWorkspaceRequestScope(null)
}

interface CachedResponse<T> {
  expiresAt: number
  value: T
}

const publicCachePrefix = 'xinghai-api-cache:'
const publicCache = new Map<string, Promise<unknown>>()
const maxPublicCacheBytes = 1_000_000

function readPublicCache<T>(key: string): T | undefined {
  if (!import.meta.client) return undefined
  try {
    const raw = sessionStorage.getItem(`${publicCachePrefix}${key}`)
    if (!raw) return undefined
    const cached = JSON.parse(raw) as CachedResponse<T>
    if (!cached || cached.expiresAt <= Date.now()) {
      sessionStorage.removeItem(`${publicCachePrefix}${key}`)
      return undefined
    }
    return cached.value
  } catch {
    return undefined
  }
}

function writePublicCache<T>(key: string, value: T, ttl: number): void {
  if (!import.meta.client) return
  try {
    const cached: CachedResponse<T> = { expiresAt: Date.now() + ttl, value }
    const serialized = JSON.stringify(cached)
    if (serialized.length > maxPublicCacheBytes) return
    sessionStorage.setItem(`${publicCachePrefix}${key}`, serialized)
  } catch {
    // Storage can be unavailable or full; the network response remains usable.
  }
}

export function cachedPublic<T>(key: string, loader: () => Promise<T>, ttl: number): Promise<T> {
  if (!import.meta.client) return loader()
  const cached = readPublicCache<T>(key)
  if (cached !== undefined) return Promise.resolve(cached)

  const running = publicCache.get(key)
  if (running) return running as Promise<T>

  const request = loader()
    .then((value) => {
      writePublicCache(key, value, ttl)
      return value
    })
    .finally(() => publicCache.delete(key))
  publicCache.set(key, request)
  return request
}

export function clearPublicCache(key: string): void {
  if (!import.meta.client) return
  try {
    sessionStorage.removeItem(`${publicCachePrefix}${key}`)
  } catch {
    // Storage can be unavailable; the short cache lifetime remains the fallback.
  }
}

/**
 * API error carrying the backend's stable `code` (e.g. "email_not_allowed",
 * "invalid_credentials") alongside the human-readable message, so views can map
 * known codes to translated strings while still falling back to the raw message.
 */
export class ApiError extends Error {
  code: string
  status: number
  requestId: string
  constructor(message: string, status: number, code = '', requestId = '') {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
    this.requestId = requestId
  }
}

async function request(path: string, init: RequestInit = {}, retried = false): Promise<Response> {
  const generation = sessionGeneration
  const verification = verificationGeneration
  const headers = new Headers(init.headers)
  headers.delete('Authorization')
  headers.set('X-Xinghai-Request', '1')
  if (init.body && !headers.has('Content-Type')) headers.set('Content-Type', 'application/json')
  const scoped = isWorkspaceRequest(path)
  if (scoped) {
    if (!import.meta.client || !workspaceScopeId || !workspaceController) throw new DOMException('Workspace is not ready', 'AbortError')
    headers.set('X-Workspace-ID', workspaceScopeId)
  } else {
    headers.delete('X-Workspace-ID')
  }
  const workspaceRevision = workspaceGeneration
  const controller = scoped ? new AbortController() : null
  const abort = () => controller?.abort()
  const scopeSignal = scoped ? workspaceController?.signal : undefined
  const signals = [init.signal, scopeSignal].filter((signal): signal is AbortSignal => Boolean(signal))
  for (const signal of signals) {
    if (signal.aborted) abort()
    else signal.addEventListener('abort', abort, { once: true })
  }
  let response: Response
  try {
    response = await fetch(`/api${path}`, { ...init, headers, signal: controller?.signal ?? init.signal, credentials: 'same-origin' })
  } finally {
    for (const signal of signals) signal.removeEventListener('abort', abort)
  }
  const stale = () => scoped && (workspaceRevision !== workspaceGeneration || generation !== sessionGeneration)
  if (stale()) throw new DOMException('Workspace changed', 'AbortError')
  if (response.ok) return response

  const contentType = response.headers.get('content-type') ?? ''
  const body: unknown = contentType.includes('json') ? await response.json().catch(() => null) : await response.text().catch(() => '')
  if (stale()) throw new DOMException('Workspace changed', 'AbortError')
  const root = body && typeof body === 'object' ? body as Record<string, unknown> : null
  const error = root?.error && typeof root.error === 'object' ? root.error as Record<string, unknown> : null
  const code = typeof error?.code === 'string' ? error.code : typeof error?.type === 'string' ? error.type : ''
  const requestId = typeof error?.request_id === 'string' && error.request_id ? error.request_id : response.headers.get('x-request-id') ?? ''
  const messageValue = typeof error?.message === 'string' ? error.message : typeof error?.detail === 'string' ? error.detail : typeof root?.message === 'string' ? root.message : typeof body === 'string' && body.trim() ? body.trim() : response.statusText || `HTTP ${response.status}`
  const message = messageValue.length > 500 ? `${messageValue.slice(0, 500)}…` : messageValue
  const failure = new ApiError(message, response.status, code, requestId)
  if (response.status === 403 && code === 'reauthentication_required' && !retried && !path.startsWith('/auth/') && import.meta.client && reauthenticationHandler && generation === sessionGeneration) {
    const verified = verification !== verificationGeneration || await reauthenticationHandler()
    if (stale()) throw new DOMException('Workspace changed', 'AbortError')
    if (verified && generation === sessionGeneration && !init.signal?.aborted) return request(path, init, true)
  }
  if (response.status === 401 && !path.startsWith('/auth/') && generation === sessionGeneration && import.meta.client) {
    if (verificationRequest) await verificationRequest.catch(() => undefined)
    if (stale()) throw new DOMException('Workspace changed', 'AbortError')
    if (verification !== verificationGeneration) {
      if (!retried && generation === sessionGeneration && ['GET', 'HEAD'].includes((init.method ?? 'GET').toUpperCase()) && !init.signal?.aborted) return request(path, init, true)
      throw failure
    }
  }
  if (response.status === 401 && path !== '/account/me' && !path.startsWith('/auth/') && generation === sessionGeneration && import.meta.client) {
    sessionExpiredHandler?.()
    if (/^\/console(?:\/|$)/.test(window.location.pathname)) {
      const current = window.location.pathname + window.location.search
      window.location.assign(`/auth?redirect=${encodeURIComponent(current)}`)
    }
  }
  throw failure
}

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const revision = workspaceGeneration
  const generation = sessionGeneration
  const response = await request(path, init)
  const result = response.status === 204 ? undefined as T : await response.json() as T
  if (isWorkspaceRequest(path) && (revision !== workspaceGeneration || generation !== sessionGeneration)) throw new DOMException('Workspace changed', 'AbortError')
  return result
}

async function get<T>(path: string, signal?: AbortSignal): Promise<T> { return api<T>(path, { signal }) }
async function post<T>(path: string, body?: unknown): Promise<T> { return api<T>(path, { method: 'POST', body: body === undefined ? undefined : JSON.stringify(body) }) }
async function put<T>(path: string, body?: unknown): Promise<T> { return api<T>(path, { method: 'PUT', body: body === undefined ? undefined : JSON.stringify(body) }) }
async function send(path: string, method: 'POST' | 'PUT' | 'DELETE', body?: unknown): Promise<void> { await api<unknown>(path, { method, body: body === undefined ? undefined : JSON.stringify(body) }) }

async function download(path: string): Promise<Blob> {
  const response = await request(path)
  return response.blob()
}

export interface SessionResult { expires_at: string }

export interface LoginBody { email: string; password: string; code?: string; captcha_id?: string; lot_number?: string; captcha_output?: string; pass_token?: string; gen_time?: string; captcha_token?: string; captcha_purpose?: string }
export interface RegisterBody { risk_context_id?: string; name: string; email: string; password: string; code?: string; invitation_code?: string; captcha_id?: string; lot_number?: string; captcha_output?: string; pass_token?: string; gen_time?: string; captcha_token?: string; captcha_purpose?: string }
export interface KeyForm { user_id?: number; name: string; expires_at: string; group_id: string; subscription_id: string; allowed_models?: string[] }
export interface AccountKeyForm { name: string; expires_at: string; group_id: string; subscription_id: string; allowed_models?: string[] }
export interface ChannelForm { name: string; provider: string; base_url: string; key_type: 'single' | 'multi'; api_keys: string; models: string[]; test_model?: string; priority: number; groups: string[]; upstream_path?: string; upstream_format?: string; model_routes?: ModelRouteForm[]; auto_disable: boolean; request_overrides?: RequestOverrides; ua_pool?: string[]; proxy_url?: string; proxy_username?: string; proxy_password?: string; user_email?: string; max_concurrency?: number | null; shared_data_only: boolean }
export interface ProviderForm { name: string; slug: string; prefixes: string[]; priority: number; id?: string }
export interface PaymentSettingsForm { enabled: boolean; base_url: string; merchant_id: string; merchant_key: string; public_base_url: string }
export interface PaymentMethodForm { code: string; name: string; enabled: boolean }
export interface PricingForm { model: string; input_per_million: number; cached_input_per_million: number; output_per_million: number; multiplier: number; currency: string; dimension_prices?: DimensionPrices }
export interface NewApiPricingForm { base_url: string; api_key: string; price_per_quota_unit: number; currency?: string }
export interface SubscriptionTierPriceForm { id: string; billing_period: BillingPeriod; price: string; currency: string; credit_amount: string; max_requests_per_period: number | null; max_credit_per_period: number | null; enabled: boolean; sort_order: number }
export interface SubscriptionTierForm { id: string; level: number; name: string; description: string; credit_amount: string; group_id: string; model_whitelist: string[]; max_requests_per_period: number | null; max_credit_per_period: number | null; overage_policy: OveragePolicy; model_quotas: SubscriptionPlanModelQuota[]; prices: SubscriptionTierPriceForm[]; sort_order: number; enabled: boolean }
export interface SubscriptionProductForm { name: string; description: string; sort_order: number; enabled: boolean; tiers: SubscriptionTierForm[] }
export interface UserUpdate { id?: number; name?: string; email?: string; role?: string; enabled?: boolean; password?: string; balance?: number | null; note?: string; permissions?: string[]; groups?: string[]; leaderboard_opt_in?: boolean; leaderboard_mask_name?: boolean; data_usage_enabled?: boolean; max_concurrency?: number | null; inviter_id?: number | null }
export interface UserBatchUpdateForm { enabled?: boolean; role?: string; permissions?: string[]; groups?: string[]; leaderboard_opt_in?: boolean; leaderboard_mask_name?: boolean; data_usage_enabled?: boolean; max_concurrency?: number | null }
export interface UserCreate { name: string; email: string; password: string; role: string; enabled: boolean; permissions: string[]; groups: string[] }
export interface MigrateForm { source_dsn: string; source_driver: string }
export interface MigrateResult { message: string }
/**
 * `status` is the Go zero value ('') until the first migration runs, and the
 * timestamps are always present as the Go zero time ('0001-01-01T00:00:00Z')
 * rather than omitted — `omitempty` has no effect on time.Time.
 */
export interface MigrationStatus {
  id: string
  status: '' | 'idle' | 'running' | 'completed' | 'failed'
  step: string
  current: number
  total: number
  detail?: string
  error?: string
  started_at: string
  finished_at: string
}

/**
 * PUT /admin/site-settings rejects unknown fields, so the read-only `has_*`
 * indicators must not be echoed back in the update body.
 */
type RecoverySetting = 'smtp_host' | 'smtp_port' | 'smtp_username' | 'smtp_from' | 'public_base_url'
type RewardSetting = 'inviter_reward' | 'invitee_reward' | 'checkin_base_reward' | 'checkin_streak_bonus'
export type SiteSettingsForm =
  Omit<AdminSiteSettings, 'has_geetest_captcha_key' | 'has_corptcha_secret' | 'has_smtp_password' | RecoverySetting | RewardSetting>
  & Partial<Pick<AdminSiteSettings, RecoverySetting>>
  & Record<RewardSetting, number>
  & { geetest_captcha_key: string; corptcha_secret: string; smtp_password?: string }

export interface LegalVersions { terms_version: string; privacy_version: string }
export interface LegalConsent extends LegalVersions { accepted_at: string | null }
export interface DataTransferConsent { terms_version: string; document: string; accepted: boolean; accepted_at: string | null }

export const endpoints = {
  getLegalConsent: () => get<LegalConsent>('/account/legal-consent'),
  acceptLegalConsent: (versions: LegalVersions) => put<LegalConsent>('/account/legal-consent', versions),
  getDataTransferConsent: () => get<DataTransferConsent>('/account/data-transfer-consent'),
  acceptDataTransferConsent: (termsVersion: string) => put<DataTransferConsent>('/account/data-transfer-consent', { terms_version: termsVersion }),
  getSiteSettings: () => cachedPublic('site-settings', () => get<SiteSettings>('/site-settings'), 5 * 60 * 1000),
  getAccount: () => get<Account>('/account/me'),
  getWorkspaces: () => get<{ data: Workspace[]; current_id: string }>('/account/workspaces'),
  createWorkspace: (form: WorkspaceForm) => post<Workspace>('/account/workspaces', form),
  updateWorkspace: (id: string, form: WorkspaceForm) => put<Workspace>(`/account/workspaces/${encodeURIComponent(id)}`, form),
  deleteWorkspace: (id: string) => send(`/account/workspaces/${encodeURIComponent(id)}`, 'DELETE'),
  selectWorkspace: (id: string) => post<{ workspace_id: string }>(`/account/workspaces/${encodeURIComponent(id)}/select`),
  getWorkspaceMembers: (id: string) => get<{ data: WorkspaceMember[] }>(`/account/workspaces/${encodeURIComponent(id)}/members`),
  addWorkspaceMember: (id: string, form: WorkspaceMemberForm) => post<WorkspaceMember>(`/account/workspaces/${encodeURIComponent(id)}/members`, form),
  updateWorkspaceMember: (id: string, userId: number, role: 'admin' | 'member') => put<WorkspaceMember>(`/account/workspaces/${encodeURIComponent(id)}/members/${encodeURIComponent(userId)}`, { role }),
  removeWorkspaceMember: (id: string, userId: number) => send(`/account/workspaces/${encodeURIComponent(id)}/members/${encodeURIComponent(userId)}`, 'DELETE'),
  getAccountKeys: () => get<{ data: ApiKey[] }>('/account/keys'),
  getAccountUsage: (query = '') => get<{ data: UsageRecord[]; stats: AccountUsageStats }>(`/account/usage${query}`),
  getActiveAccountUsage: () => get<{ data: ActiveUsageRequest[] }>('/account/usage/active'),
  getActiveAdminUsage: () => get<{ data: ActiveUsageRequest[] }>('/admin/usage-active'),
  getAccountUsageDaily: (days: number, offsetMinutes: number) => get<{ data: DailyUsageRecord[] }>(`/account/usage/daily?days=${days}&offset=${offsetMinutes}`),
  getAccountUsageSummary: () => get<AccountUsageSummary>('/account/usage/summary'),
  getAccountLedger: () => get<{ data: LedgerEntry[] }>('/account/ledger'),
  getCheckinStatus: () => get<CheckinStatus>('/account/checkin'),
  checkin: (body?: Record<string, string>) => post<CheckinResult>('/account/checkin', body ?? {}),
  getAccountGroups: () => get<AccountGroups>('/account/groups'),
  getAccountPayments: () => get<{ enabled: boolean; payment_methods: PaymentMethod[]; data: PaymentOrder[] }>('/account/payments'),
  getAccountPayment: (orderNo: string) => get<PaymentOrder>(`/account/payments/${encodeURIComponent(orderNo)}`),
  createAccountPayment: (amount: string, type: string) => post<PaymentRedirect>('/account/payments', { amount, type }),
  getAccountSubscriptions: () => get<{ data: UserSubscription[] }>('/account/subscriptions'),
  createAccountSubscription: (tierId: string, billingPeriod: BillingPeriod, paymentType: string, autoRenew: boolean) => post<PaymentRedirect>('/account/subscriptions', { tier_id: tierId, billing_period: billingPeriod, payment_type: paymentType, auto_renew: autoRenew }),
  createBalanceSubscription: (tierId: string, billingPeriod: BillingPeriod) => post<BalanceSubscriptionResult>('/account/subscriptions/balance', { tier_id: tierId, billing_period: billingPeriod }),
  getSubscriptionUpgradeQuote: (tierId: string, billingPeriod: BillingPeriod) => get<{ data: SubscriptionUpgrade | null }>(`/account/subscription-upgrade?tier_id=${encodeURIComponent(tierId)}&billing_period=${encodeURIComponent(billingPeriod)}`),
  cancelAccountSubscription: (id: string) => send(`/account/subscriptions/${encodeURIComponent(id)}/cancel`, 'POST'),
  getAccountSubscriptionOrders: () => get<{ data: SubscriptionOrder[] }>('/account/subscription-orders'),
  getAccountSubscriptionOrder: (orderNo: string) => get<SubscriptionOrder>(`/account/subscription-orders/${encodeURIComponent(orderNo)}`),
  getAccountOrders: () => get<{ data: OrderRecord[] }>('/account/orders'),
  redeemCode: (code: string) => post<RedemptionResult>('/account/redeem', { code }),
  getAccountRedemptions: () => get<{ data: RedemptionCodeRedemption[] }>('/account/redemptions'),
  useResetCard: (subscriptionId: string) => post<{ used: boolean; card_id: string }>(`/account/subscriptions/${encodeURIComponent(subscriptionId)}/reset`),
  getAccountResetCards: () => get<{ data: AccountResetCard[] }>('/account/reset-cards'),
  getAccountInvitations: () => get<InvitationSummary>('/account/invitations'),
  getInvoiceSettings: () => get<InvoiceSettings>('/account/invoice/settings'),
  getInvoiceEligibleOrders: () => get<{ data: InvoiceEligibleOrder[] }>('/account/invoices/eligible-orders'),
  validateInvoiceOrders: (orderNos: string[], needPayTax: boolean, taxOrderNos: string[] = []) => post<InvoiceValidation>('/account/invoices/validate', { orderNos, needPayTax, ...(taxOrderNos.length ? { taxOrderNos } : {}) }),
  getInvoiceTaxStatus: (taxOrderNo: string) => post<InvoiceTaxStatus>('/account/invoices/tax-status', { taxOrderNo }),
  createInvoiceApplication: (body: Record<string, unknown>) => post<InvoiceCreateResult>('/account/invoices', body),
  getInvoices: (sync = false) => get<{ data: InvoiceApplication[] }>(`/account/invoices${sync ? '?sync=1' : ''}`),
  cancelInvoice: (id: string) => post<{ id: string; status: string }>(`/account/invoices/${encodeURIComponent(id)}/cancel`),
  downloadInvoicePDF: (id: string) => download(`/account/invoices/${encodeURIComponent(id)}/pdf`),
  getAdminInvoiceSettings: () => get<AdminInvoiceSettings>('/admin/invoice-settings'),
  updateAdminInvoiceSettings: (form: AdminInvoiceSettingsForm) => put<AdminInvoiceSettings>('/admin/invoice-settings', form),
  updateAccountProfile: (avatarUrl: string) => send('/account/profile', 'PUT', { avatar_url: avatarUrl }),
  changeAccountPassword: (currentPassword: string, newPassword: string) => send('/account/password', 'PUT', { current_password: currentPassword, new_password: newPassword }),
  revokeAccountKey: (id: string) => send(`/account/keys/${encodeURIComponent(id)}/revoke`, 'POST'),
  updateAccountPreferences: (leaderboardOptIn: boolean, leaderboardMaskName: boolean, dataUsageEnabled: boolean) => send('/account/preferences', 'PUT', { leaderboard_opt_in: leaderboardOptIn, leaderboard_mask_name: leaderboardMaskName, data_usage_enabled: dataUsageEnabled }),
  createAccountKey: (form: AccountKeyForm) => post<{ key: string }>('/account/keys', form),
  updateAccountKey: (id: string, form: AccountKeyForm) => send(`/account/keys/${encodeURIComponent(id)}`, 'PUT', form),
  revealAccountKey: (id: string) => get<{ key: string }>(`/account/keys/${encodeURIComponent(id)}/secret`),
  setAccountKeyModels: (id: string, allowedModels: string[]) => send(`/account/keys/${encodeURIComponent(id)}/models`, 'PUT', { allowed_models: allowedModels }),
  getKeyQuota: (id: string) => get<KeyQuota>(`/account/keys/${encodeURIComponent(id)}/quota`),
  upsertKeyQuota: (id: string, form: KeyQuotaForm) => post<{ id: string }>(`/account/keys/${encodeURIComponent(id)}/quota`, form),
  deleteKeyQuota: (id: string, window: string) => send(`/account/keys/${encodeURIComponent(id)}/quota?window=${encodeURIComponent(window)}`, 'DELETE'),

  getActivityLogs: (query = '') => get<{ data: ActivityLog[] }>(`/activity-logs${query}`),
  getPublicActivity: () => get<{ data: PublicActivityItem[] }>('/public/activity'),
  getPublicRankings: (period: RankingPeriod) => cachedPublic(`rankings:${period}`, () => get<Rankings>(`/rankings?period=${encodeURIComponent(period)}`), 30 * 1000),
  getModelCatalog: () => get<{ data: CatalogModel[]; groups: CatalogGroup[] }>('/model-catalog'),
  getModelPerformance: (model: string) => get<ModelPerformance>(`/model-performance?model=${encodeURIComponent(model)}`),
  getAdminModelMetadata: () => get<{ data: ModelMetadata[] }>('/admin/model-metadata'),
  createAdminModelMetadata: (form: ModelMetadataForm) => post<{ id: string; model: string }>('/admin/model-metadata', form),
  updateAdminModelMetadata: (id: string, form: ModelMetadataForm) => put<{ id: string; model: string }>(`/admin/model-metadata/${encodeURIComponent(id)}`, form),
  deleteAdminModelMetadata: (id: string) => send(`/admin/model-metadata/${encodeURIComponent(id)}`, 'DELETE'),
  getPublicSubscriptionPlans: () => cachedPublic('subscription-plans', () => get<{ data: SubscriptionProduct[] }>('/subscription-plans'), 5 * 60 * 1000),

  createRiskContext: (body: RiskContextBody) => post<RiskContextResult>('/auth/risk-context', body),
  getRewardRiskSettings: () => get<RewardRiskSettings>('/admin/reward-risk/settings'),
  updateRewardRiskSettings: (form: RewardRiskSettingsForm) => put<RewardRiskSettings>('/admin/reward-risk/settings', form),
  getRewardRiskClaims: (query = '') => get<Page<RewardRiskClaim>>(`/admin/reward-risk/claims${query}`),
  getRewardRiskEvents: (query = '') => get<Page<RewardRiskEvent>>(`/admin/reward-risk/events${query}`),
  getRewardRiskBans: (query = '') => get<Page<RewardRiskBan>>(`/admin/reward-risk/bans${query}`),
  approveRewardRiskClaim: (id: string, reason?: string) => post<{ id: string; status: RewardStatus }>(`/admin/reward-risk/claims/${encodeURIComponent(id)}/approve`, { reason }),
  rejectRewardRiskClaim: (id: string, reason?: string) => post<{ id: string; status: RewardStatus }>(`/admin/reward-risk/claims/${encodeURIComponent(id)}/reject`, { reason }),
  unbanRewardRiskUser: (id: number, caseId: string, reason: string) => post<{ ok: true }>(`/admin/reward-risk/users/${encodeURIComponent(id)}/unban`, { case_id: caseId, reason }),
  login: (body: LoginBody) => post<SessionResult>('/auth/login', body),
  register: (body: RegisterBody) => post<SessionResult>('/auth/register', body),
  reauthenticate: (password: string, signal?: AbortSignal) => {
    const generation = sessionGeneration
    const request = api<SessionResult>('/auth/reauthenticate', { method: 'POST', body: JSON.stringify({ password }), signal })
      .then((result) => {
        if (generation === sessionGeneration) verificationGeneration += 1
        return result
      })
      .finally(() => { if (verificationRequest === request) verificationRequest = null })
    verificationRequest = request
    return request
  },
  logout: () => send('/auth/logout', 'POST'),
  sendEmailCode: (email: string, captcha?: Record<string, string>) => send('/auth/email-code', 'POST', { email, ...captcha }),
  requestPasswordReset: (email: string, captcha?: Record<string, string>) => send('/auth/password-reset/request', 'POST', { email, ...captcha }),
  confirmPasswordReset: (token: string, password: string) => send('/auth/password-reset/confirm', 'POST', { token, password }),

  getAdminClusters: () => get<{ data: Cluster[] }>('/admin/clusters'),
  createAdminCluster: (form: ClusterForm) => post<{ id: string }>('/admin/clusters', form),
  updateAdminCluster: (id: string, form: ClusterForm) => put<unknown>(`/admin/clusters/${encodeURIComponent(id)}`, form),
  deleteAdminCluster: (id: string) => send(`/admin/clusters/${encodeURIComponent(id)}`, 'DELETE'),
  syncAdminCluster: (id: string) => post<unknown>(`/admin/clusters/${encodeURIComponent(id)}/sync`),
  getAdminNodes: () => get<{ data: Node[] }>('/admin/nodes'),
  createAdminNode: (clusterId: string, form: NodeForm) => post<{ id: string; status: Node['deploy_status'] }>(`/admin/clusters/${encodeURIComponent(clusterId)}/nodes`, form),
  updateAdminNode: (id: string, form: Partial<NodeForm>) => put<{ id: string }>(`/admin/nodes/${encodeURIComponent(id)}`, form),
  deployAdminNode: (id: string) => post<{ id: string; status: Node['deploy_status'] }>(`/admin/nodes/${encodeURIComponent(id)}/deploy`),
  deleteAdminNode: (id: string) => send(`/admin/nodes/${encodeURIComponent(id)}`, 'DELETE'),
  getAdminInstances: () => get<{ data: Instance[] }>('/admin/instances'),
  createAdminInstance: (clusterId: string, form: InstanceForm) => post<{ id: string }>(`/admin/clusters/${encodeURIComponent(clusterId)}/instances`, form),
  updateAdminInstance: (clusterId: string, id: string, form: InstanceForm) => put<unknown>(`/admin/clusters/${encodeURIComponent(clusterId)}/instances/${encodeURIComponent(id)}`, form),
  deleteAdminInstance: (clusterId: string, id: string) => send(`/admin/clusters/${encodeURIComponent(clusterId)}/instances/${encodeURIComponent(id)}`, 'DELETE'),
  getClusterResponsibilities: () => get<{ data: ClusterResponsibility[] }>('/admin/cluster-responsibilities'),
  createClusterResponsibility: (form: Record<string, unknown>) => post<{ id: string }>('/admin/cluster-responsibilities', form),

  getAdminUsers: (query = '') => get<Page<User>>(`/admin/users${query}`),
  getAdminCheckins: (query = '') => get<Page<AdminCheckin>>(`/admin/checkins${query}`),
  withdrawAdminCheckin: (userId: number, date: string) => post<{ withdrawn: boolean; reward: number }>(`/admin/users/${encodeURIComponent(userId)}/checkins/${encodeURIComponent(date)}/withdraw`),
  createUser: (form: UserCreate) => post<{ id: number }>('/admin/users', form),
  updateUser: (id: number, update: UserUpdate) => send(`/admin/users/${encodeURIComponent(id)}`, 'PUT', update),
  batchUpdateUsers: (userIds: number[], update: UserBatchUpdateForm) => post<{ affected: number; user_ids: number[] }>('/admin/users/batch-update', { user_ids: userIds, ...update }),
  getAdminGroups: (query = '') => get<Page<Group>>(`/admin/groups${query}`),
  createGroup: (name: string, multiplier: number, maxConcurrency: number | null, publicGroup: boolean, displayName = '', description = '') => send('/admin/groups', 'POST', { name, multiplier, max_concurrency: maxConcurrency, public: publicGroup, display_name: displayName, description }),
  updateGroup: (id: string, multiplier: number, maxConcurrency: number | null, publicGroup: boolean, displayName = '', description = '') => send(`/admin/groups/${encodeURIComponent(id)}`, 'PUT', { multiplier, max_concurrency: maxConcurrency, public: publicGroup, display_name: displayName, description }),
  deleteGroup: (id: string) => send(`/admin/groups/${encodeURIComponent(id)}`, 'DELETE'),
  importGroups: (entries: Record<string, number>) => send('/admin/groups/import', 'POST', entries),
  batchUpdateGroups: (groups: GroupUpdate[]) => post<{ affected: number }>('/admin/groups/batch-update', { groups }),
  getAdminKeys: (query = '') => get<Page<ApiKey>>(`/admin/keys${query}`),
  createKey: (form: KeyForm) => post<{ key: string }>('/admin/keys', form),
  revokeKey: (id: string) => send(`/admin/keys/${encodeURIComponent(id)}/revoke`, 'POST'),
  revealKey: (id: string) => get<{ key: string }>(`/admin/keys/${encodeURIComponent(id)}/secret`),
  setKeyModels: (id: string, allowedModels: string[]) => send(`/admin/keys/${encodeURIComponent(id)}/models`, 'PUT', { allowed_models: allowedModels }),
  getAdminChannels: (query = '') => get<Page<Channel>>(`/admin/channels${query}`),
  batchToggleChannels: (ids: string[], enabled: boolean) => post<{ affected: number }>('/admin/channels/batch-status', { ids, enabled }),
  createChannel: (form: ChannelForm) => send('/admin/channels', 'POST', form),
  copyChannel: (id: string, form?: { name?: string }) => post<{ id: string; name: string; enabled: boolean }>(`/admin/channels/${encodeURIComponent(id)}/copy`, form),
  fetchChannelModels: (baseUrl: string, apiKey: string, upstreamFormat?: string, provider?: string, proxyUrl?: string, proxyUsername?: string, proxyPassword?: string, channelId?: string) => post<{ models: string[] }>('/admin/channels/models', { base_url: baseUrl, api_key: apiKey, upstream_format: upstreamFormat, provider, proxy_url: proxyUrl, proxy_username: proxyUsername, proxy_password: proxyPassword, channel_id: channelId }),
  updateChannel: (id: string, form: ChannelForm) => send(`/admin/channels/${encodeURIComponent(id)}`, 'PUT', form),
  updateChannelGroups: (id: string, groups: string[]) => send(`/admin/channels/${encodeURIComponent(id)}/groups`, 'PUT', { groups }),
  toggleChannel: (id: string, enabled: boolean) => send(`/admin/channels/${encodeURIComponent(id)}/status`, 'POST', { enabled }),
  getChannelKeys: (id: string) => get<{ data: ChannelKey[] }>(`/admin/channels/${encodeURIComponent(id)}/keys`),
  createChannelKey: (id: string, form: ChannelKeyForm) => post<{ id: string }>(`/admin/channels/${encodeURIComponent(id)}/keys`, form),
  deleteChannelKey: (channelId: string, keyId: string) => send(`/admin/channels/${encodeURIComponent(channelId)}/keys/${encodeURIComponent(keyId)}`, 'DELETE'),
  toggleChannelKey: (channelId: string, keyId: string, enabled: boolean) => send(`/admin/channels/${encodeURIComponent(channelId)}/keys/${encodeURIComponent(keyId)}/status`, 'POST', { enabled }),
  updateChannelKey: (channelId: string, keyId: string, form: { name?: string; priority?: number }) => send(`/admin/channels/${encodeURIComponent(channelId)}/keys/${encodeURIComponent(keyId)}`, 'PUT', form),
  revealChannelKey: (channelId: string, keyId: string) => get<{ key: string }>(`/admin/channels/${encodeURIComponent(channelId)}/keys/${encodeURIComponent(keyId)}/secret`),
  testChannelKey: (channelId: string, keyId: string) => post<ChannelKeyTestResult>(`/admin/channels/${encodeURIComponent(channelId)}/keys/${encodeURIComponent(keyId)}/test`),
  testChannel: (id: string) => post<ChannelTestResult>(`/admin/channels/${encodeURIComponent(id)}/test`),
  refreshChannelBalance: (id: string, keyId?: string) => post<ChannelBalance>(`/admin/channels/${encodeURIComponent(id)}/balance${keyId ? `?key_id=${encodeURIComponent(keyId)}` : ''}`),
  getMiniMaxBalanceCredentials: (id: string) => get<MiniMaxBalanceCredentials>(`/admin/channels/${encodeURIComponent(id)}/minimax-balance-credentials`),
  saveMiniMaxBalanceCredentials: (id: string, form: MiniMaxBalanceCredentialsForm) => put<unknown>(`/admin/channels/${encodeURIComponent(id)}/minimax-balance-credentials`, form),
  deleteMiniMaxBalanceCredentials: (id: string) => send(`/admin/channels/${encodeURIComponent(id)}/minimax-balance-credentials`, 'DELETE'),
  migrateChannelKeys: (id: string) => post<{ migrated: boolean }>(`/admin/channels/${encodeURIComponent(id)}/keys/migrate`),
  getAdminProviders: () => get<{ data: ModelProvider[] }>('/admin/providers'),
  saveProvider: (form: ProviderForm) => send('/admin/providers', 'POST', form),
  removeProvider: (id: string) => send(`/admin/providers/${encodeURIComponent(id)}`, 'DELETE'),
  getAdminPricing: () => get<{ data: Pricing[] }>('/admin/pricing'),
  savePricing: (form: PricingForm) => send('/admin/pricing', 'POST', form),
  getAdminExchangeRates: () => get<{ data: ExchangeRate[] }>('/admin/exchange-rates'),
  saveExchangeRate: (form: ExchangeRateForm) => send('/admin/exchange-rates', 'POST', form),
  syncNewApiPricing: (form: NewApiPricingForm) => post<{ synced: number; skipped: number }>('/admin/pricing/newapi/sync', form),
  getAdminPricingTiers: (model: string) => get<{ data: PricingTier[] }>(`/admin/pricing/tiers?model=${encodeURIComponent(model)}`),
  savePricingTier: (form: PricingTierForm) => send('/admin/pricing/tiers', 'POST', form),
  deletePricingTier: (id: string, model: string) => send(`/admin/pricing/tiers/${encodeURIComponent(id)}?model=${encodeURIComponent(model)}`, 'DELETE'),
  getAdminPricingTimeRules: (model: string) => get<{ data: PricingTimeRule[] }>(`/admin/pricing/time-rules?model=${encodeURIComponent(model)}`),
  savePricingTimeRule: (form: PricingTimeRuleForm) => send('/admin/pricing/time-rules', 'POST', form),
  deletePricingTimeRule: (id: string, model: string) => send(`/admin/pricing/time-rules/${encodeURIComponent(id)}?model=${encodeURIComponent(model)}`, 'DELETE'),
  getAdminReliabilitySettings: () => get<ReliabilitySettings>('/admin/reliability-settings'),
  updateReliabilitySettings: (form: ReliabilitySettings) => put<ReliabilitySettings>('/admin/reliability-settings', form),
  getContentPolicySettings: () => get<ContentPolicySettings>('/admin/content-policy/settings'),
  updateContentPolicySettings: (form: Partial<ContentPolicySettings>) => put<ContentPolicySettings>('/admin/content-policy/settings', form),
  getContentPolicyRules: () => get<{ data: ContentPolicyRule[] }>('/admin/content-policy/rules'),
  createContentPolicyRule: (form: Omit<ContentPolicyRule, 'id' | 'created_at' | 'updated_at'>) => post<{ id: string }>('/admin/content-policy/rules', form),
  updateContentPolicyRule: (id: string, form: Partial<Omit<ContentPolicyRule, 'id' | 'created_at' | 'updated_at'>>) => put<{ id: string }>(`/admin/content-policy/rules/${encodeURIComponent(id)}`, form),
  deleteContentPolicyRule: (id: string) => send(`/admin/content-policy/rules/${encodeURIComponent(id)}`, 'DELETE'),
  batchCreateContentPolicyRules: (form: { terms: string; action: ContentPolicyRule['action']; enabled?: boolean; priority?: number }) => post<ContentPolicyBatchResult>('/admin/content-policy/rules/batch', form),

  getConversationCacheSettings: () => get<ConversationCacheSettings>('/admin/conversation-cache/settings'),
  updateConversationCacheSettings: (form: ConversationCacheSettings) => put<ConversationCacheSettings>('/admin/conversation-cache/settings', form),
  getConversationLogs: (query = '') => get<Page<ConversationLog>>(`/admin/conversation-cache${query}`),
  getConversationLogDetail: (id: string) => get<ConversationLogDetail>(`/admin/conversation-cache/${encodeURIComponent(id)}`),
  getSessionAffinity: (query = '') => get<Page<SessionAffinity>>(`/admin/session-affinity${query}`),
  deleteSessionAffinity: (session: string, userId = 0) => api<SessionAffinityPurgeResult>(`/admin/session-affinity/${encodeURIComponent(session)}${userId ? `?user_id=${encodeURIComponent(userId)}` : ''}`, { method: 'DELETE' }),
  clearSessionAffinity: (userId = 0) => api<SessionAffinityPurgeResult>('/admin/session-affinity', { method: 'DELETE', body: JSON.stringify({ user_id: userId }) }),
  getAdminSiteSettings: () => get<AdminSiteSettings>('/admin/site-settings'),
  updateAdminSiteSettings: (form: SiteSettingsForm) => put<AdminSiteSettings>('/admin/site-settings', form),
  getNotifications: () => get<{ data: Notification[] }>('/notifications'),
  getAdminNotifications: () => get<{ data: Notification[] }>('/admin/notifications'),
  createNotification: (form: NotificationForm) => post<Notification>('/admin/notifications', form),
  updateNotification: (id: string, form: NotificationForm) => put<Notification>(`/admin/notifications/${encodeURIComponent(id)}`, form),
  deleteNotification: (id: string) => send(`/admin/notifications/${encodeURIComponent(id)}`, 'DELETE'),
  getAdminOrders: (query = '') => get<Page<AdminOrder>>(`/admin/orders${query}`),
  getAdminWalletLedger: (query = '') => get<Page<AdminLedgerEntry>>(`/admin/wallet-ledger${query}`),
  getAdminPaymentSettings: () => get<PaymentSettings>('/admin/payment-settings'),
  updateAdminPaymentSettings: (form: PaymentSettingsForm) => put<PaymentSettings>('/admin/payment-settings', form),
  createPaymentMethod: (form: PaymentMethodForm) => send('/admin/payment-methods', 'POST', form),
  updatePaymentMethod: (id: string, form: PaymentMethodForm) => send(`/admin/payment-methods/${encodeURIComponent(id)}`, 'PUT', form),
  deletePaymentMethod: (id: string) => send(`/admin/payment-methods/${encodeURIComponent(id)}`, 'DELETE'),
  getAdminSubscriptionProducts: () => get<{ data: SubscriptionProduct[] }>('/admin/subscription-products'),
  createSubscriptionProduct: (form: SubscriptionProductForm) => send('/admin/subscription-products', 'POST', form),
  updateSubscriptionProduct: (id: string, form: SubscriptionProductForm) => send(`/admin/subscription-products/${encodeURIComponent(id)}`, 'PUT', form),
  deleteSubscriptionProduct: (id: string, force = false) => send(`/admin/subscription-products/${encodeURIComponent(id)}${force ? '?force=1' : ''}`, 'DELETE'),
  getAdminSubscriptions: () => get<{ data: AdminSubscription[] }>('/admin/subscriptions'),
  batchExtendSubscriptions: (tierId: string, days: number, status: 'active' | 'inactive' | 'all') => post<{ affected: number; renewed: number }>('/admin/subscriptions/extend', { tier_id: tierId, days, status }),
  resetActiveSubscriptionQuotas: (status: 'active' | 'inactive' | 'all') => post<{ affected: number; status: string }>('/admin/subscriptions/reset-quotas', { status }),
  resetAdminSubscriptionQuota: (id: string) => post<{ ok: boolean }>(`/admin/subscriptions/${encodeURIComponent(id)}/reset-quotas`),
  getAdminUserSubscriptions: (userId: number) => get<{ data: AdminUserSubscription[] }>(`/admin/users/${encodeURIComponent(userId)}/subscriptions`),
  createAdminUserSubscription: (userId: number, form: AdminCreateSubscriptionForm) => post<{ id: string }>(`/admin/users/${encodeURIComponent(userId)}/subscriptions`, form),
  updateAdminSubscription: (id: string, form: AdminUpdateSubscriptionForm) => send(`/admin/subscriptions/${encodeURIComponent(id)}`, 'PUT', form),
  voidAdminSubscription: (id: string) => send(`/admin/subscriptions/${encodeURIComponent(id)}/void`, 'POST'),
  deleteAdminSubscription: (id: string) => send(`/admin/subscriptions/${encodeURIComponent(id)}`, 'DELETE'),
  runMigration: (form: MigrateForm) => post<MigrateResult>('/admin/migrate', form),
  getMigrationStatus: () => get<MigrationStatus>('/admin/migrate'),

  getUsageLogs: (query = '', signal?: AbortSignal) => get<Page<UsageLog>>(`/admin/usage-logs${query}`, signal),
  getUsageLogPage: (params: string, signal?: AbortSignal) => get<UsageLogPage>(`/admin/usage-logs?include_total=0&${params}`, signal),
  getUsageStats: (query = '', signal?: AbortSignal) => get<UsageStats>(`/admin/usage-stats${query}`, signal),
  getConcurrencyStatus: () => get<ConcurrencyStatus>('/admin/concurrency'),
  getUsageStatsByDimension: (query = '') => get<UsageStatsPage>(`/admin/usage-stats${query}`),
  getRequestAudits: (query = '') => get<{ data: RequestContentAudit[]; total: number; page: number; page_size: number }>(`/admin/request-audits${query}`),

  getRequestLogs: (signal?: AbortSignal) => get<{ data: RequestLog[] }>('/admin/request-logs', signal),
  getAuditLogs: () => get<{ data: AuditLog[] }>('/admin/audit-logs'),
  getModelRoutes: () => get<{ data: ModelRoute[] }>('/admin/model-routes'),
  createModelRoute: (form: Record<string, unknown>) => send('/admin/model-routes', 'POST', form),
  updateModelRoute: (id: string, form: Record<string, unknown>) => send(`/admin/model-routes/${encodeURIComponent(id)}`, 'PUT', form),
  getChannelRoutes: (channelId: string) => get<{ data: ModelRoute[] }>(`/admin/channels/${encodeURIComponent(channelId)}/routes`),
  createChannelRoute: (channelId: string, form: ModelRouteForm) => post<{ id: string }>(`/admin/channels/${encodeURIComponent(channelId)}/routes`, form),
  updateChannelRoute: (channelId: string, routeId: string, form: Record<string, unknown>) => send(`/admin/channels/${encodeURIComponent(channelId)}/routes/${encodeURIComponent(routeId)}`, 'PUT', form),
  deleteChannelRoute: (channelId: string, routeId: string) => send(`/admin/channels/${encodeURIComponent(channelId)}/routes/${encodeURIComponent(routeId)}`, 'DELETE'),
  getChannelQuota: (channelId: string) => get<ChannelQuota>(`/admin/channels/${encodeURIComponent(channelId)}/quota`),
  upsertChannelQuota: (channelId: string, form: ChannelQuotaForm) => post<{ id: string }>(`/admin/channels/${encodeURIComponent(channelId)}/quota`, form),
  deleteChannelQuota: (channelId: string, window: string) => send(`/admin/channels/${encodeURIComponent(channelId)}/quota?window=${encodeURIComponent(window)}`, 'DELETE'),
  getChannelUsageStats: (channelId: string) => get<ChannelUsageStats>(`/admin/channels/${encodeURIComponent(channelId)}/usage-stats`),
  getGroupNames: () => get<{ data: string[] }>('/group'),
  setAccountKeyGroup: (id: string, groupId: string) => send(`/account/keys/${encodeURIComponent(id)}/group`, 'PUT', { group_id: groupId }),
  setKeyGroup: (id: string, groupId: string) => send(`/admin/keys/${encodeURIComponent(id)}/group`, 'PUT', { group_id: groupId }),
  setUserRole: (id: number, role: string) => send(`/admin/users/${encodeURIComponent(id)}/role`, 'POST', { role }),
  setUserPermissions: (id: number, permissions: string[]) => send(`/admin/users/${encodeURIComponent(id)}/permissions`, 'PUT', { permissions }),
  setUserGroups: (id: number, groups: string[]) => send(`/admin/users/${encodeURIComponent(id)}/groups`, 'PUT', { groups }),
  adjustBalance: (userId: number, amount: number, note: string) => send('/admin/wallets/adjustments', 'POST', { user_id: userId, amount, note }),
  getRedemptionCodes: (query = '') => get<Page<RedemptionCode>>(`/admin/redemption-codes${query}`),
  createRedemptionCodes: (form: RedemptionCodeForm) => post<{ batch_id: string; codes: string[] }>('/admin/redemption-codes', form),
  updateRedemptionCode: (id: string, form: RedemptionCodeUpdate) => send(`/admin/redemption-codes/${encodeURIComponent(id)}`, 'PUT', form),
  deleteRedemptionCode: (id: string) => send(`/admin/redemption-codes/${encodeURIComponent(id)}`, 'DELETE'),
  getRedemptionCodeRedemptions: (id: string) => get<Page<RedemptionCodeRedemption>>(`/admin/redemption-codes/${encodeURIComponent(id)}/redemptions`),
  getResetCards: (query = '') => get<Page<ResetCard>>(`/admin/reset-cards${query}`),
  createResetCards: (form: ResetCardForm) => post<{ batch_id: string; quantity: number }>('/admin/reset-cards', form),
  createResetCardsByPlan: (form: ResetCardByPlanForm) => post<{ batch_id: string; subscriptions: number; quantity: number }>('/admin/reset-cards/by-plan', form),
  createResetCardsAll: (form: ResetCardAllForm) => post<{ batch_id: string; subscriptions: number; quantity: number }>('/admin/reset-cards/all', form),
  updateResetCard: (id: string, form: ResetCardUpdate) => send(`/admin/reset-cards/${encodeURIComponent(id)}`, 'PUT', form),
  deleteResetCard: (id: string) => send(`/admin/reset-cards/${encodeURIComponent(id)}`, 'DELETE'),
  resetAdminUserQuota: (userId: number) => post<{ reset_subscriptions: number }>(`/admin/users/${encodeURIComponent(userId)}/reset-quotas`),
  getMigrationRequests: () => get<{ data: MigrationRequest[] }>('/admin/migrate/requests'),

  getOAuthProviders: () => get<{ data: OAuthProvider[] }>('/admin/oauth/providers'),
  saveOAuthProvider: (provider: string, form: OAuthProviderForm) => send(`/admin/oauth/providers/${encodeURIComponent(provider)}`, 'POST', form),
  deleteOAuthProvider: (provider: string) => send(`/admin/oauth/providers/${encodeURIComponent(provider)}`, 'DELETE'),

  getOAuthConnections: () => get<{ data: OAuthConnection[] }>('/account/oauth/connections'),
  unlinkOAuthConnection: (provider: string) => send(`/account/oauth/${encodeURIComponent(provider)}/unlink`, 'POST'),
}
