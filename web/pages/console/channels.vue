<script setup lang="ts">
import type { Component } from 'vue'
import { MoreHorizontal, Server, KeyRound, Play, ArrowRightLeft, BarChart3, X, ListChecks, SortAsc, Eye, EyeOff, Sparkles, Cpu, Moon, SquareTerminal, Hexagon, Brain, Plug, WalletCards, Copy, Command, ChevronDown, ChevronRight } from 'lucide-vue-next'
import { endpoints, type Channel, type ChannelForm, type ChannelKey, type ChannelKeyTestResult, type ChannelQuota, type ChannelQuotaForm, type ChannelTestResult, type ChannelUsageStats, type ChannelUsageWindow, type Group, type ModelRoute, type ModelRouteForm, type SubscriptionProduct } from '~/src/api'
import { formatCompact, formatNumber, formatMoney, formatDateTime } from '~/src/format'

definePageMeta({ layout: 'console', middleware: 'console-auth' })

const { t } = useI18n()
const { can } = useAccount()
const { toast } = useToast()
const { busy, error: actionError, run } = useAction()

const allowed = computed(() => can('channels.read'))
const canManage = computed(() => can('channels.manage'))

const PROVIDERS = ['openai', 'openai_chat', 'ollama', 'kimi', 'opencode_go', 'minimax', 'anthropic', 'deepseek', 'commandcode', 'jev', 'custom']
const KEY_TYPES = [
  { value: 'single', label: t('admin.singleKey') },
  { value: 'multi', label: t('admin.multiKey') },
]

const PROVIDER_ICONS: Record<string, Component> = {
  openai: Sparkles,
  openai_chat: Sparkles,
  ollama: Cpu,
  kimi: Moon,
  opencode_go: SquareTerminal,
  minimax: Sparkles,
  anthropic: Hexagon,
  deepseek: Brain,
  commandcode: Command,
  jev: ListChecks,
  custom: Plug,
}

const page = ref(1)
const pageSize = ref('50')

function pageQuery(): string {
  const params = new URLSearchParams()
  params.set('page', String(page.value))
  params.set('page_size', pageSize.value)
  return `?${params.toString()}`
}

const channels = useResource(() => endpoints.getAdminChannels(pageQuery()), { data: [] as Channel[], total: 0, page: 1, page_size: 50 })

watch(page, () => { void channels.refresh() })
watch(pageSize, async () => {
  if (page.value !== 1) page.value = 1
  else await channels.refresh()
})
const groups = useResource(
  () => (can('users.read') ? endpoints.getAdminGroups('?page_size=100') : Promise.resolve({ data: [] as Group[], total: 0, page: 1, page_size: 100 })),
  { data: [] as Group[], total: 0, page: 1, page_size: 100 },
)
const subscriptionProducts = useResource(
  () => endpoints.getPublicSubscriptionPlans(),
  { data: [] as SubscriptionProduct[] },
)
const expandedChannelGroups = ref<Set<string>>(new Set())

const search = ref('')
const modelFilter = ref('')
const statusFilter = ref('all')
const typeFilter = ref('all')
const groupFilter = ref('all')
const selected = ref<Set<string>>(new Set())
const batchMode = ref(false)
const idSort = ref(false)
const sensitiveVisible = ref(true)

const filtersActive = computed(() => Boolean(search.value || modelFilter.value || [statusFilter.value, typeFilter.value, groupFilter.value].some(value => value !== 'all')))
function resetFilters() {
  search.value = ''
  modelFilter.value = ''
  statusFilter.value = 'all'
  typeFilter.value = 'all'
  groupFilter.value = 'all'
}

const STATUS_OPTIONS = computed(() => [
  { value: 'all', label: t('common.all') },
  { value: 'enabled', label: t('common.enabled') },
  { value: 'disabled', label: t('common.disabled') },
  { value: 'auto_disabled', label: t('admin.autoDisabled') },
])
const typeOptions = computed(() => [
  { value: 'all', label: t('common.all') },
  ...PROVIDERS.map(value => ({ value, label: t(`admin.provider_${value}`) })),
])
const providerOptions = computed(() => PROVIDERS.map(value => ({ value, label: t(`admin.provider_${value}`) })))
const formatOptions = computed(() => [
  { value: '', label: t('admin.formatAuto') },
  { value: 'openai', label: t('admin.formatOpenAI') },
  { value: 'openai_chat', label: t('admin.formatOpenAIChat') },
  { value: 'anthropic', label: t('admin.formatAnthropic') },
  { value: 'jev', label: t('admin.formatJEV') },
])
function formatRelativeTime(value: string | null): string {
  if (!value) return t('admin.neverTested')
  const time = new Date(value).getTime()
  if (Number.isNaN(time)) return t('admin.neverTested')
  const diff = Math.max(0, Date.now() - time)
  const seconds = Math.floor(diff / 1000)
  if (seconds < 60) return t('admin.timeJustNow')
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return t('admin.timeMinutesAgo', { count: minutes })
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return t('admin.timeHoursAgo', { count: hours })
  const days = Math.floor(hours / 24)
  return t('admin.timeDaysAgo', { count: days })
}

function formatUpstreamBalance(value: number, currency: string): string {
  return currency === 'credits' ? t('admin.minimaxCredits', { value: formatNumber(value) }) : `${currency} ${formatNumber(value)}`
}

function formatDuration(ms: number): string {
  if (!ms) return '—'
  if (ms >= 1000) return `${(ms / 1000).toFixed(1)}s`
  return `${Math.round(ms)}ms`
}

function usageWindowLabel(window: ChannelUsageWindow): string {
  if (window.window === 'rolling') return t('admin.opencodeUsageRolling')
  if (window.window === 'weekly') return t('admin.opencodeUsageWeekly')
  if (window.window === 'monthly') return t('admin.opencodeUsageMonthly')
  return window.window
}

function usageWindowText(window: ChannelUsageWindow): string {
  const percent = typeof window.percent === 'number' ? `${window.percent.toFixed(window.percent % 1 ? 1 : 0)}%` : '-'
  if (!window.reset_at) return `${usageWindowLabel(window)} ${percent}`
  return `${usageWindowLabel(window)} ${percent} · ${formatDateTime(window.reset_at)}`
}

function usageWindows(value: ChannelUsageWindow[] | null | undefined): ChannelUsageWindow[] {
  return value ?? []
}

function responseTone(ms: number): 'success' | 'warn' | 'danger' | 'neutral' {
  if (!ms) return 'neutral'
  if (ms < 500) return 'success'
  if (ms < 1500) return 'warn'
  return 'danger'
}

function toggleSelected(id: string) {
  const next = new Set(selected.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selected.value = next
}

const groupOptions = computed(() => groups.data.value.data)
const groupNames = computed(() => new Map(groupOptions.value.map(group => [group.id, group.display_name || group.name])))
const groupSubscriptionMap = computed(() => {
  const result = new Map<string, { productId: string; productName: string; tierName: string; groupName: string }>()
  for (const product of subscriptionProducts.data.value.data) {
    for (const tier of product.tiers) {
      if (!tier.group_id) continue
      result.set(tier.group_id, {
        productId: product.id,
        productName: product.name,
        tierName: tier.name,
        groupName: tier.group_name || groupNames.value.get(tier.group_id) || tier.group_id,
      })
    }
  }
  return result
})

function channelGroupDisplay(channel: Channel) {
  const products = new Map<string, { name: string; groups: { id: string; label: string }[] }>()
  const standalone: { id: string; label: string }[] = []
  for (const id of channel.groups) {
    const subscription = groupSubscriptionMap.value.get(id)
    if (!subscription) {
      standalone.push({ id, label: groupNames.value.get(id) ?? id })
      continue
    }
    const entry = products.get(subscription.productId) ?? { name: subscription.productName, groups: [] }
    entry.groups.push({ id, label: `${subscription.tierName} · ${subscription.groupName}` })
    products.set(subscription.productId, entry)
  }
  return [
    ...[...products].map(([id, product]) => ({ id, label: product.name, groups: product.groups })),
    ...standalone.map(group => ({ id: group.id, label: group.label, groups: [] as { id: string; label: string }[] })),
  ]
}

function toggleChannelGroups(key: string) {
  const next = new Set(expandedChannelGroups.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  expandedChannelGroups.value = next
}

const groupFilterOptions = computed(() => [
  { value: 'all', label: t('common.all') },
  ...groupOptions.value.map(group => ({ value: group.id, label: group.display_name || group.name })),
])
const keyTypeOptions = computed(() => KEY_TYPES)

const filtered = computed(() => {
  const term = search.value.trim().toLowerCase()
  const model = modelFilter.value.trim().toLowerCase()
  let list = channels.data.value.data.filter(channel => {
    if (term && !(channel.name.toLowerCase().includes(term) || channel.id.includes(term) || channel.base_url.toLowerCase().includes(term))) return false
    if (model && !channel.models.some(m => m.toLowerCase().includes(model))) return false
    if (statusFilter.value === 'enabled' && !channel.enabled) return false
    if (statusFilter.value === 'disabled' && channel.enabled) return false
    if (statusFilter.value === 'auto_disabled' && !channel.auto_disabled) return false
    if (typeFilter.value !== 'all' && channel.provider !== typeFilter.value) return false
    if (groupFilter.value !== 'all' && !channel.groups.includes(groupFilter.value)) return false
    return true
  })
  if (idSort.value) {
    list = [...list].sort((a, b) => Number(a.id) - Number(b.id))
  }
  return list
})

const allSelected = computed(() => filtered.value.length > 0 && filtered.value.every(ch => selected.value.has(ch.id)))

function toggleAll() {
  if (allSelected.value) selected.value.clear()
  else selected.value = new Set(filtered.value.map(ch => ch.id))
}

const batchConfirmOpen = ref(false)
const batchEnabled = ref(false)

function openBatchToggle(enabled: boolean) {
  batchEnabled.value = enabled
  batchConfirmOpen.value = true
}

async function confirmBatchToggle() {
  const ids = [...selected.value]
  const enabled = batchEnabled.value
  const ok = await run(() => endpoints.batchToggleChannels(ids, enabled))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.batchToggleDone', { action: enabled ? t('common.enable') : t('common.disable'), count: ids.length }))
  batchConfirmOpen.value = false
  selected.value.clear()
  await channels.refresh()
}

const copyConfirmOpen = ref(false)
const copyTarget = ref<Channel | null>(null)
const copyName = ref('')

function openCopy(channel: Channel) {
  copyTarget.value = channel
  copyName.value = `${channel.name} (copy)`.slice(0, 100)
  copyConfirmOpen.value = true
}

async function confirmCopy() {
  const target = copyTarget.value
  if (!target) return
  const name = copyName.value.trim()
  const ok = await run(() => endpoints.copyChannel(target.id, name ? { name } : undefined))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.channelCopied'))
  copyConfirmOpen.value = false
  copyTarget.value = null
  await channels.refresh()
}

const dialogOpen = ref(false)
const editingId = ref('')
const formError = ref('')
const fetching = ref(false)
const form = reactive({
  name: '',
  provider: 'openai',
  base_url: '',
  key_type: 'single' as 'single' | 'multi',
  api_keys: '',
  models: '',
  test_model: '',
  priority: '0',
  groups: [] as string[],
  user_email: '',
  auto_disable: true,
  shared_data_only: false,
  max_concurrency: '',
  upstream_path: '',
  upstream_format: '',
  delete_fields: '',
  set_fields: '',
  ua_pool: '',
  proxy_url: '',
  proxy_username: '',
  proxy_password: '',
})

const keyDraft = ref('')
const keyInputError = ref('')
const keyChips = computed(() => parseApiKeys(form.api_keys))
const savedKeyCount = computed(() => channels.data.value.data.find(channel => channel.id === editingId.value)?.key_count ?? 0)
const savedProxyPassword = computed(() => channels.data.value.data.find(channel => channel.id === editingId.value)?.has_proxy_password ?? false)

function addKey() {
  keyInputError.value = ''
  const incoming = parseApiKeys(keyDraft.value)
  if (!incoming.length) return
  const keys = keyChips.value
  if (incoming.some(key => key.length > 4096)) {
    keyInputError.value = t('admin.apiKeyInvalid')
    return
  }
  if (incoming.some(key => keys.includes(key))) {
    keyInputError.value = t('admin.duplicateApiKey')
    return
  }
  if (form.key_type === 'single' && keys.length + incoming.length > 1) {
    keyInputError.value = t('admin.singleKeyOnlyOne')
    return
  }
  form.api_keys = [...keys, ...incoming].join('\n')
  keyDraft.value = ''
}

function removeKey(index: number) {
  form.api_keys = keyChips.value.filter((_, i) => i !== index).join('\n')
  keyInputError.value = ''
}

const keysDialogOpen = ref(false)
const keysChannelId = ref('')
const keysChannelName = ref('')
const channelKeys = useResource(() => Promise.resolve({ data: [] as ChannelKey[] }), { data: [] as ChannelKey[] })

const keyDialogOpen = ref(false)
const editingKeyId = ref('')
const keyFormError = ref('')
const keyForm = reactive({
  name: '',
  api_key: '',
  priority: '100',
})

const keyRevealOpen = ref(false)
const revealingKey = ref<ChannelKey | null>(null)
const revealedSecret = ref('')
const revealError = ref('')

function openRevealKey(key: ChannelKey) {
  revealingKey.value = key
  revealedSecret.value = ''
  revealError.value = ''
  keyRevealOpen.value = true
  loadRevealedSecret()
}

async function loadRevealedSecret() {
  const target = revealingKey.value
  if (!target) return
  revealError.value = ''
  const ok = await run(async () => {
    revealedSecret.value = (await endpoints.revealChannelKey(keysChannelId.value, target.id)).key
  })
  if (!ok) revealError.value = t('console.keyRevealFailed')
}

function openCreateKey() {
  editingKeyId.value = ''
  keyFormError.value = ''
  keyForm.name = ''
  keyForm.api_key = ''
  keyForm.priority = '100'
  keyDialogOpen.value = true
}

function openEditKey(key: ChannelKey) {
  editingKeyId.value = key.id
  keyFormError.value = ''
  keyForm.name = key.name
  keyForm.api_key = ''
  keyForm.priority = String(key.priority)
  keyDialogOpen.value = true
}

async function saveKey() {
  keyFormError.value = ''
  const name = keyForm.name.trim()
  if (name.length > 100) {
    keyFormError.value = t('admin.nameRequired')
    return
  }
  const priority = Number(keyForm.priority)
  if (!Number.isInteger(priority) || priority < -10000 || priority > 10000) {
    keyFormError.value = t('admin.priorityInvalid')
    return
  }
  if (!editingKeyId.value) {
    const apiKey = keyForm.api_key.trim()
    if (!apiKey || apiKey.length > 4096) {
      keyFormError.value = t('admin.apiKeyRequired')
      return
    }
    const ok = await run(() => endpoints.createChannelKey(keysChannelId.value, { name, api_key: apiKey, priority }))
    if (!ok) { keyFormError.value = actionError.value || t('common.actionFailed'); return }
    toast.success(t('admin.keyCreated'))
  } else {
    if (!name) {
      keyFormError.value = t('admin.nameRequired')
      return
    }
    const apiKey = keyForm.api_key.trim()
    if (apiKey && apiKey.length > 4096) {
      keyFormError.value = t('admin.apiKeyInvalid')
      return
    }
    const ok = await run(() => endpoints.updateChannelKey(keysChannelId.value, editingKeyId.value, { name, priority, ...(apiKey ? { api_key: apiKey } : {}) }))
    if (!ok) { keyFormError.value = actionError.value || t('common.actionFailed'); return }
    toast.success(t('admin.keySaved'))
  }
  keyDialogOpen.value = false
  const refreshed = await endpoints.getChannelKeys(keysChannelId.value)
  channelKeys.data.value.data = refreshed.data
  await channels.refresh()
}

async function toggleKey(key: ChannelKey) {
  const ok = await run(() => endpoints.toggleChannelKey(keysChannelId.value, key.id, !key.enabled))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(key.enabled ? t('admin.keyDisabled') : t('admin.keyEnabled'))
  const refreshed = await endpoints.getChannelKeys(keysChannelId.value)
  channelKeys.data.value.data = refreshed.data
  await channels.refresh()
}

async function deleteKey(key: ChannelKey) {
  if (!confirm(t('admin.confirmDeleteKey'))) return
  const ok = await run(() => endpoints.deleteChannelKey(keysChannelId.value, key.id))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.keyDeleted'))
  const refreshed = await endpoints.getChannelKeys(keysChannelId.value)
  channelKeys.data.value.data = refreshed.data
  await channels.refresh()
}

const routesDialogOpen = ref(false)
const routesChannelId = ref('')
const routesChannelName = ref('')
const channelRoutes = useResource(() => Promise.resolve({ data: [] as ModelRoute[] }), { data: [] as ModelRoute[] })
const routeDialogOpen = ref(false)
const editingRouteId = ref('')
const routeFormError = ref('')
const routeForm = reactive({
  public_model: '',
  upstream_model: '',
  priority: '0',
  weight: '100',
  hidden: false,
})

function updateProvider(provider: string) {
  form.provider = provider
  if (provider !== 'custom') form.upstream_path = ''
  if (provider === 'jev' && !form.base_url.trim()) form.base_url = 'https://api.typesafe.ai'
  if (provider === 'minimax' && !form.base_url.trim()) form.base_url = 'https://api.minimax.cn'
}

function openCreate() {
  editingId.value = ''
  formError.value = ''
  form.name = ''
  form.provider = 'openai'
  form.base_url = ''
  form.key_type = 'single'
  form.api_keys = ''
  keyDraft.value = ''
  keyInputError.value = ''
  form.models = ''
  form.test_model = ''
  form.priority = '0'
  form.groups = []
  form.user_email = ''
  form.auto_disable = true
  form.shared_data_only = false
  form.max_concurrency = ''
  form.upstream_path = ''
  form.upstream_format = ''
  form.delete_fields = ''
  form.set_fields = ''
  form.ua_pool = ''
  form.proxy_url = ''
  form.proxy_username = ''
  form.proxy_password = ''
  dialogOpen.value = true
}

function openEdit(channel: Channel) {
  editingId.value = channel.id
  formError.value = ''
  form.name = channel.name
  form.provider = channel.provider
  form.base_url = channel.base_url
  form.key_type = channel.key_type
  form.api_keys = ''
  keyDraft.value = ''
  keyInputError.value = ''
  form.models = channel.models.join('\n')
  form.test_model = channel.test_model ?? ''
  form.priority = String(channel.priority)
  form.groups = [...channel.groups]
  form.user_email = channel.user_email ?? ''
  form.auto_disable = channel.auto_disable
  form.shared_data_only = channel.shared_data_only
  form.max_concurrency = channel.max_concurrency ? String(channel.max_concurrency) : ''
  form.upstream_path = channel.upstream_path ?? ''
  form.upstream_format = channel.upstream_format ?? ''
  form.delete_fields = (channel.request_overrides?.delete ?? []).join('\n')
  const setFields = channel.request_overrides?.set ?? {}
  form.set_fields = Object.keys(setFields).length ? JSON.stringify(setFields, null, 2) : ''
  form.ua_pool = (channel.ua_pool ?? []).join('\n')
  form.proxy_url = channel.proxy_url ?? ''
  form.proxy_username = channel.proxy_username ?? ''
  form.proxy_password = ''
  dialogOpen.value = true
}

function parseModels(value: string): string[] {
  const seen = new Set<string>()
  for (const entry of value.split(/[\n,]/)) {
    const model = entry.trim()
    if (model) seen.add(model)
  }
  return [...seen]
}

function parseApiKeys(value: string): string[] {
  const seen = new Set<string>()
  for (const entry of value.split('\n')) {
    const key = entry.trim()
    if (key) seen.add(key)
  }
  return [...seen]
}

function parseOverrideFields(value: string): string[] {
  const seen = new Set<string>()
  for (const entry of value.split(/[\n,]/)) {
    const field = entry.trim()
    if (field) seen.add(field)
  }
  return [...seen]
}

function parseUAPool(value: string): string[] {
  const seen = new Set<string>()
  for (const entry of value.split('\n')) {
    const ua = entry.trim()
    if (ua) seen.add(ua)
  }
  return [...seen]
}

/** Returns null when the text is non-empty but not a JSON object. */
function parseOverrideSet(value: string): Record<string, unknown> | null {
  const trimmed = value.trim()
  if (!trimmed) return {}
  let parsed: unknown
  try {
    parsed = JSON.parse(trimmed)
  } catch {
    return null
  }
  if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) return null
  return parsed as Record<string, unknown>
}

const parsedOverrides = computed(() => parseOverrideSet(form.set_fields))
const upstreamServiceTier = computed({
  get() {
    const tier = parsedOverrides.value?.service_tier
    return typeof tier === 'string' ? tier : ''
  },
  set(tier: string) {
    if (!parsedOverrides.value) return
    const fields = { ...parsedOverrides.value }
    if (tier) fields.service_tier = tier
    else delete fields.service_tier
    form.set_fields = Object.keys(fields).length ? JSON.stringify(fields, null, 2) : ''
  },
})

function validateUpstreamPath(value: string): string {
  if (!value) return ''
  if (new TextEncoder().encode(value).length > 2048 || !value.startsWith('/') || value.startsWith('//') || value.includes('?') || value.includes('#') || value.includes('\\') || [...value].some(char => {
    const code = char.charCodeAt(0)
    return code < 0x20 || code === 0x7f
  })) return t('admin.upstreamPathInvalid')
  return ''
}

function validateBaseUrl(value: string): string {
  if (!value) return t('admin.baseUrlRequired')
  let parsed: URL
  try {
    parsed = new URL(value)
  } catch {
    return t('admin.baseUrlInvalid')
  }
  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
    return t('admin.baseUrlInvalid')
  }
  if (/\/v1\/?$/.test(parsed.pathname)) return t('admin.baseUrlTrailingV1')
  return ''
}

function validateProxyUrl(value: string): string {
  if (!value) return ''
  if (new TextEncoder().encode(value).length > 2048) return t('admin.proxyUrlInvalid')
  let parsed: URL
  try {
    parsed = new URL(value)
  } catch {
    return t('admin.proxyUrlInvalid')
  }
  if (!['http:', 'https:', 'socks5:', 'socks5h:'].includes(parsed.protocol)) return t('admin.proxyUrlInvalid')
  if (parsed.username || parsed.password) return t('admin.proxyUrlCredentials')
  if (!parsed.port) return t('admin.proxyUrlPort')
  if (parsed.pathname !== '' && parsed.pathname !== '/') return t('admin.proxyUrlInvalid')
  if (parsed.search || parsed.hash) return t('admin.proxyUrlInvalid')
  return ''
}

async function fetchModels() {
  if (keyDraft.value.trim()) addKey()
  if (keyInputError.value) { formError.value = keyInputError.value; return }
  const baseUrl = form.base_url.trim()
  const apiKey = parseApiKeys(form.api_keys)[0] || ''
  formError.value = ''
  if (!baseUrl || !apiKey) { formError.value = t('admin.fetchModelsNeedInput'); return }
  const urlError = validateBaseUrl(baseUrl)
  if (urlError) { formError.value = urlError; return }

  fetching.value = true
  try {
    const result = await endpoints.fetchChannelModels(baseUrl, apiKey, form.upstream_format, form.provider, form.proxy_url.trim(), form.proxy_username.trim(), form.proxy_password, editingId.value || undefined)
    form.models = result.models.join('\n')
    toast.success(t('admin.fetchModelsDone', { count: result.models.length }))
  } catch (cause) {
    formError.value = cause instanceof Error ? cause.message : t('common.actionFailed')
  } finally {
    fetching.value = false
  }
}

async function save() {
  formError.value = ''
  if (keyDraft.value.trim()) addKey()
  if (keyInputError.value) { formError.value = keyInputError.value; return }
  const name = form.name.trim()
  if (!name) { formError.value = t('admin.nameRequired'); return }

  const baseUrl = form.base_url.trim().replace(/\/+$/, '')
  const urlError = validateBaseUrl(baseUrl)
  if (urlError) { formError.value = urlError; return }

  const proxyUrl = form.proxy_url.trim()
  const proxyUrlError = validateProxyUrl(proxyUrl)
  if (proxyUrlError) { formError.value = proxyUrlError; return }
  const proxyUsername = form.proxy_username.trim()
  const proxyPassword = form.proxy_password
  if (!proxyUrl && (proxyUsername || proxyPassword)) {
    formError.value = t('admin.proxyCredentialsRequireUrl')
    return
  }
  if (proxyUrl && !proxyUsername && proxyPassword) {
    formError.value = t('admin.proxyPasswordNeedsUsername')
    return
  }
  if (proxyUsername.length > 256 || new TextEncoder().encode(proxyPassword).length > 2048) {
    formError.value = t('admin.proxyCredentialsInvalid')
    return
  }

  const models = parseModels(form.models)
  if (!models.length) { formError.value = t('admin.modelsRequired'); return }

  const upstreamPath = form.upstream_path.trim()
  const upstreamPathError = validateUpstreamPath(upstreamPath)
  if (upstreamPathError) { formError.value = upstreamPathError; return }

  const testModel = form.test_model.trim()
  if (testModel && testModel.length > 200) { formError.value = t('admin.testModelInvalid'); return }

  const apiKeys = parseApiKeys(form.api_keys)
  if (!editingId.value && !apiKeys.length) { formError.value = t('admin.apiKeyRequired'); return }
  if (apiKeys.length && form.key_type === 'single' && apiKeys.length > 1) {
    formError.value = t('admin.singleKeyOnlyOne')
    return
  }

  const priority = Number(form.priority)
  if (!Number.isInteger(priority) || priority < -10000 || priority > 10000) {
    formError.value = t('admin.priorityInvalid')
    return
  }

  const rawConcurrency = String(form.max_concurrency ?? '').trim()
  const maxConcurrency = rawConcurrency === '' ? null : Number(rawConcurrency)
  if (maxConcurrency !== null && (!Number.isInteger(maxConcurrency) || maxConcurrency < 0 || maxConcurrency > 10000)) {
    formError.value = t('admin.channelConcurrencyInvalid')
    return
  }

  const overrideFields = parseOverrideFields(form.delete_fields)
  const overrideSet = parsedOverrides.value
  if (overrideSet === null) {
    formError.value = t('admin.requestOverridesInvalid')
    return
  }
  if ('service_tier' in overrideSet && !/^[a-z][a-z0-9_-]{0,31}$/.test(upstreamServiceTier.value)) {
    formError.value = t('admin.upstreamServiceTierInvalid')
    return
  }
  const overrideSetKeys = Object.keys(overrideSet)
  if (overrideFields.length > 50 || overrideSetKeys.length > 50
    || overrideFields.some(field => field.length > 100)
    || overrideSetKeys.some(key => !key.trim() || key.length > 100)) {
    formError.value = t('admin.requestOverridesInvalid')
    return
  }

  const uaPool = parseUAPool(form.ua_pool)
  if (uaPool.length > 200 || uaPool.some(ua => ua.length > 512)) {
    formError.value = t('admin.uaPoolInvalid')
    return
  }

  const payload: ChannelForm = {
    name,
    provider: form.provider,
    base_url: baseUrl,
    key_type: form.key_type,
    api_keys: apiKeys.join('\n'),
    models,
    test_model: testModel,
    priority,
    groups: [...form.groups],
    auto_disable: form.auto_disable,
    shared_data_only: form.shared_data_only,
    max_concurrency: maxConcurrency,
    upstream_path: form.provider === 'custom' ? upstreamPath : '',
    upstream_format: form.upstream_format,
    request_overrides: { delete: overrideFields, set: overrideSet },
    ua_pool: uaPool,
    proxy_url: proxyUrl,
    proxy_username: proxyUrl ? proxyUsername : '',
  }
  if (!editingId.value || proxyPassword) {
    payload.proxy_password = proxyPassword
  }
  if (form.user_email.trim()) {
    payload.user_email = form.user_email.trim()
  } else {
    payload.user_email = ''
  }
  if (!apiKeys.length) {
    delete (payload as Partial<ChannelForm>).api_keys
  }

  const id = editingId.value

  const ok = await run(async () => {
    if (!id) return endpoints.createChannel(payload)
    await endpoints.updateChannel(id, payload)
    await endpoints.updateChannelGroups(id, payload.groups)
  })
  if (!ok) { formError.value = actionError.value || t('common.actionFailed'); return }

  toast.success(t('admin.channelSaved'))
  dialogOpen.value = false
  await channels.refresh()
}

async function toggle(channel: Channel, enabled: boolean) {
  const ok = await run(() => endpoints.toggleChannel(channel.id, enabled))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(enabled ? t('admin.channelEnabled') : t('admin.channelDisabled'))
  await channels.refresh()
}

async function openKeys(channel: Channel) {
  keysChannelId.value = channel.id
  keysChannelName.value = channel.name
  channelKeys.data.value.data = []
  const ok = await run(async () => {
    const result = await endpoints.getChannelKeys(channel.id)
    channelKeys.data.value.data = result.data
  })
  if (ok) keysDialogOpen.value = true
}

async function testKey(key: ChannelKey) {
  let result: ChannelKeyTestResult | undefined
  const ok = await run(async () => {
    result = await endpoints.testChannelKey(keysChannelId.value, key.id)
  })
  if (!ok || !result) { toast.error(actionError.value || t('common.actionFailed')); return }
  if (result.success) {
    toast.success(t('admin.keyTestSuccess', { status_code: result.status_code, latency_ms: result.latency_ms }))
  } else if (result.auto_disabled) {
    if (result.channel_disabled) {
      toast.error(t('admin.keyTestFailedAndChannelDisabled', { reason: result.reason ?? '' }))
    } else {
      toast.error(t('admin.keyTestFailedAndDisabled', { reason: result.reason ?? '' }))
    }
  } else {
    toast.error(t('admin.keyTestFailed', { status_code: result.status_code, reason: result.reason ?? '' }))
  }
  const refreshed = await endpoints.getChannelKeys(keysChannelId.value)
  channelKeys.data.value.data = refreshed.data
  await channels.refresh()
}

const balanceChannelId = ref<string | null>(null)
async function refreshBalance(channel: Channel) {
  balanceChannelId.value = channel.id
  const ok = await run(async () => {
    await endpoints.refreshChannelBalance(channel.id)
  })
  balanceChannelId.value = null
  if (!ok) { toast.error(t('admin.channelBalanceUnavailable')); return }
  toast.success(t('admin.channelBalanceUpdated'))
  await channels.refresh()
}

const balanceKeyId = ref<string | null>(null)
async function queryKeyBalance(key: ChannelKey) {
  balanceKeyId.value = key.id
  const ok = await run(async () => {
    const result = await endpoints.refreshChannelBalance(keysChannelId.value, key.id)
    if (result) {
      key.upstream_balance = result.balance
      key.upstream_used = result.used
      key.upstream_total = result.total
      key.upstream_currency = result.currency
      key.upstream_usage_windows = result.usage_windows
      key.upstream_balance_supported = result.supported
      key.upstream_balance_error = ''
      key.upstream_balance_fetched_at = result.fetched_at
    }
  })
  balanceKeyId.value = null
  if (!ok) { toast.error(t('admin.keyBalanceUnavailable')); return }
  toast.success(t('admin.keyBalanceUpdated'))
  await channels.refresh()
}

const testingChannelId = ref<string | null>(null)
async function testChannelRow(channel: Channel) {
  let result: ChannelTestResult | undefined
  testingChannelId.value = channel.id
  const ok = await run(async () => {
    result = await endpoints.testChannel(channel.id)
  })
  testingChannelId.value = null
  if (!ok || !result) { toast.error(actionError.value || t('common.actionFailed')); return }
  const failedKeys = result.keys.filter(k => !k.success)
  if (result.success) {
    if (failedKeys.length > 0) {
      toast.warn(t('admin.channelTestPartial', { passed: result.keys.length - failedKeys.length, disabled: failedKeys.length }))
    } else {
      toast.success(t('admin.channelTestSuccess', { status_code: result.status_code, latency_ms: result.latency_ms }))
    }
  } else if (result.channel_disabled) {
    toast.error(t('admin.channelTestFailedAndDisabled', { reason: result.reason ?? '', disabled: failedKeys.length }))
  } else {
    toast.error(t('admin.channelTestFailed', { status_code: result.status_code, reason: result.reason ?? '' }))
  }
  await channels.refresh()
}

function resetRouteForm() {
  routeFormError.value = ''
  routeForm.public_model = ''
  routeForm.upstream_model = ''
  routeForm.priority = '0'
  routeForm.weight = '100'
  routeForm.hidden = false
}

function openRoutes(channel: Channel) {
  routesChannelId.value = channel.id
  routesChannelName.value = channel.name
  channelRoutes.data.value.data = channel.model_routes ?? []
  routesDialogOpen.value = true
}

async function refreshRoutes() {
  if (!routesChannelId.value) return
  const result = await endpoints.getChannelRoutes(routesChannelId.value)
  channelRoutes.data.value.data = result.data
  await channels.refresh()
}

function openCreateRoute() {
  editingRouteId.value = ''
  resetRouteForm()
  routeDialogOpen.value = true
}

function openEditRoute(route: ModelRoute) {
  editingRouteId.value = route.id
  routeFormError.value = ''
  routeForm.public_model = route.public_model
  routeForm.upstream_model = route.upstream_model
  routeForm.priority = String(route.priority)
  routeForm.weight = String(route.weight)
  routeForm.hidden = route.hidden
  routeDialogOpen.value = true
}

async function saveRoute() {
  routeFormError.value = ''
  const publicModel = routeForm.public_model.trim()
  const upstreamModel = routeForm.upstream_model.trim()
  if (!publicModel || !upstreamModel) {
    routeFormError.value = t('admin.modelRequired')
    return
  }
  const priority = Number(routeForm.priority)
  const weight = Number(routeForm.weight)
  if (!Number.isInteger(priority) || priority < -10000 || priority > 10000) {
    routeFormError.value = t('admin.priorityInvalid')
    return
  }
  if (!Number.isInteger(weight) || weight < 0 || weight > 10000) {
    routeFormError.value = t('admin.weightInvalid')
    return
  }

  const payload: ModelRouteForm = {
    public_model: publicModel,
    upstream_model: upstreamModel,
    priority,
    weight,
    hidden: routeForm.hidden,
  }

  const ok = await run(async () => {
    if (!editingRouteId.value) {
      await endpoints.createChannelRoute(routesChannelId.value, payload)
    } else {
      await endpoints.updateChannelRoute(routesChannelId.value, editingRouteId.value, payload)
    }
  })
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.modelRouteSaved'))
  routeDialogOpen.value = false
  await refreshRoutes()
}

async function toggleRouteHidden(route: ModelRoute) {
  const ok = await run(() => endpoints.updateChannelRoute(routesChannelId.value, route.id, { hidden: !route.hidden }))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  await refreshRoutes()
}

async function toggleRouteEnabled(route: ModelRoute) {
  const ok = await run(() => endpoints.updateChannelRoute(routesChannelId.value, route.id, { enabled: !route.enabled }))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  await refreshRoutes()
}

async function deleteRoute(route: ModelRoute) {
  if (!confirm(t('admin.confirmDeleteModelRoute'))) return
  const ok = await run(() => endpoints.deleteChannelRoute(routesChannelId.value, route.id))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.modelRouteDeleted'))
  await refreshRoutes()
}

const usageDialogOpen = ref(false)
const usageChannelId = ref('')
const usageChannelName = ref('')
const usageTab = ref('stats')
const usageTabs = computed(() => [
  { value: 'stats', label: t('admin.channelUsage') },
  { value: 'quota', label: t('admin.channelQuota') },
])
const EMPTY_USAGE_STATS: ChannelUsageStats = {
  total_requests: 0, success_count: 0, error_count: 0,
  prompt_tokens: 0, completion_tokens: 0, total_tokens: 0,
  total_cost: '0', avg_duration_ms: 0, avg_first_token_ms: null,
}
const channelUsageStats = useResource(
  () => usageChannelId.value ? endpoints.getChannelUsageStats(usageChannelId.value) : Promise.resolve(EMPTY_USAGE_STATS),
  { data: EMPTY_USAGE_STATS },
)
const channelQuota = useResource(
  () => usageChannelId.value ? endpoints.getChannelQuota(usageChannelId.value) : Promise.resolve({ limits: [], usage: [] } as ChannelQuota),
  { data: { limits: [], usage: [] } as ChannelQuota },
)

const usageStatTiles = computed(() => [
  { key: 'statRequests', value: formatNumber(channelUsageStats.data.value.total_requests) },
  { key: 'statSuccess', value: formatNumber(channelUsageStats.data.value.success_count) },
  { key: 'statErrors', value: formatNumber(channelUsageStats.data.value.error_count) },
  { key: 'statPromptTokens', value: formatCompact(channelUsageStats.data.value.prompt_tokens) },
  { key: 'statCompletionTokens', value: formatCompact(channelUsageStats.data.value.completion_tokens) },
  { key: 'statTotalTokens', value: formatCompact(channelUsageStats.data.value.total_tokens) },
  { key: 'statCost', value: formatMoney(channelUsageStats.data.value.total_cost, 4) },
  { key: 'statAvgDuration', value: t('admin.durationMs', { value: Math.round(channelUsageStats.data.value.avg_duration_ms) }) },
  { key: 'statAvgFirstToken', value: channelUsageStats.data.value.avg_first_token_ms == null ? t('common.none') : t('admin.firstTokenMs', { value: Math.round(channelUsageStats.data.value.avg_first_token_ms) }) },
])

const QUOTA_WINDOWS = [
  { value: 'minute', label: t('admin.quotaWindowMinute') },
  { value: 'day', label: t('admin.quotaWindowDay') },
  { value: 'month', label: t('admin.quotaWindowMonth') },
]

const quotaDialogOpen = ref(false)
const editingQuotaWindow = ref('')
const quotaFormError = ref('')
const quotaForm = reactive({
  window: 'day' as 'minute' | 'day' | 'month',
  max_requests: '',
  max_tokens: '',
})

async function openUsage(channel: Channel) {
  usageChannelId.value = channel.id
  usageChannelName.value = channel.name
  usageTab.value = 'stats'
  usageDialogOpen.value = true
  await Promise.all([channelUsageStats.refresh(), channelQuota.refresh()])
}

function openCreateQuota() {
  editingQuotaWindow.value = ''
  quotaFormError.value = ''
  quotaForm.window = 'day'
  quotaForm.max_requests = ''
  quotaForm.max_tokens = ''
  quotaDialogOpen.value = true
}

function openEditQuota(limit: { window: string; max_requests: number | null; max_tokens: number | null }) {
  editingQuotaWindow.value = limit.window
  quotaFormError.value = ''
  quotaForm.window = limit.window as 'minute' | 'day' | 'month'
  quotaForm.max_requests = limit.max_requests != null ? String(limit.max_requests) : ''
  quotaForm.max_tokens = limit.max_tokens != null ? String(limit.max_tokens) : ''
  quotaDialogOpen.value = true
}

async function saveQuota() {
  quotaFormError.value = ''
  const maxRequests = String(quotaForm.max_requests ?? '').trim()
  const maxTokens = String(quotaForm.max_tokens ?? '').trim()
  if (!maxRequests && !maxTokens) {
    quotaFormError.value = t('admin.quotaLimitInvalid')
    return
  }
  const form: ChannelQuotaForm = { window: quotaForm.window }
  if (maxRequests) {
    const val = Number(maxRequests)
    if (!Number.isInteger(val) || val < 0 || val > 1e12) {
      quotaFormError.value = t('admin.quotaLimitInvalid')
      return
    }
    form.max_requests = val
  }
  if (maxTokens) {
    const val = Number(maxTokens)
    if (!Number.isInteger(val) || val < 0 || val > 1e12) {
      quotaFormError.value = t('admin.quotaLimitInvalid')
      return
    }
    form.max_tokens = val
  }
  const ok = await run(() => endpoints.upsertChannelQuota(usageChannelId.value, form))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.quotaSaved'))
  quotaDialogOpen.value = false
  await channelQuota.refresh()
}

async function deleteQuota(window: string) {
  if (!confirm(t('admin.quotaConfirmDelete'))) return
  const ok = await run(() => endpoints.deleteChannelQuota(usageChannelId.value, window))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.quotaDeleted'))
  await channelQuota.refresh()
}

function quotaUsageForWindow(window: string) {
  return channelQuota.data.value.usage.find(u => u.window === window)
}
</script>

<template>
  <ConsoleOpsDenied v-if="!allowed" />

  <div v-else class="space-y-4">
    <ConsoleOpsPageHeader :lead="t('admin.channelsLead')">
      <template #actions>
        <div v-if="canManage" class="flex items-center gap-2 py-1 pr-2">
          <ListChecks class="size-4 text-muted" />
          <label for="channel-batch-mode" class="cursor-pointer text-sm text-ink">{{ t('admin.batchOps') }}</label>
          <UiSwitch id="channel-batch-mode" v-model="batchMode" />
        </div>

        <div class="flex items-center gap-2 py-1 pr-2">
          <SortAsc class="size-4 text-muted" />
          <label for="channel-id-sort" class="cursor-pointer text-sm text-ink">{{ t('admin.idSort') }}</label>
          <UiSwitch id="channel-id-sort" v-model="idSort" />
        </div>

        <UiButton variant="secondary" size="sm" :loading="channels.pending.value" @click="channels.refresh()">{{ t('common.refresh') }}</UiButton>
        <UiButton v-if="canManage" size="sm" @click="openCreate">{{ t('admin.createChannel') }}</UiButton>
      </template>
    </ConsoleOpsPageHeader>

    <div class="flex flex-wrap items-end gap-2 rounded-card border border-line bg-surface p-3">
      <ConsoleOpsSearch v-model="search" :placeholder="t('admin.channelsSearchPlaceholder')" />
      <UiInput v-model="modelFilter" type="search" :placeholder="t('admin.channelsModelSearchPlaceholder')" :aria-label="t('admin.channelsModelSearchPlaceholder')" class="w-full sm:w-40" />
      <UiField class="min-w-0 flex-1 basis-28" :label="t('common.status')"><UiSelect v-model="statusFilter" :options="STATUS_OPTIONS" /></UiField>
      <UiField class="min-w-0 flex-1 basis-28" :label="t('admin.provider')"><UiSelect v-model="typeFilter" :options="typeOptions" /></UiField>
      <UiField class="min-w-0 flex-1 basis-32" :label="t('admin.groups')"><UiSelect v-model="groupFilter" :options="groupFilterOptions" /></UiField>
      <UiTooltip :content="sensitiveVisible ? t('admin.hideSensitive') : t('admin.showSensitive')">
        <UiButton
          variant="secondary"
          size="sm"
          :aria-label="sensitiveVisible ? t('admin.hideSensitive') : t('admin.showSensitive')"
          @click="sensitiveVisible = !sensitiveVisible"
        >
          <EyeOff v-if="sensitiveVisible" class="size-4" />
          <Eye v-else class="size-4" />
        </UiButton>
      </UiTooltip>
      <div v-if="filtersActive" class="flex basis-full items-center justify-between gap-2 border-t border-line pt-2">
        <span class="numeric text-xs text-muted" role="status">{{ !channels.pending.value && !channels.error.value ? t('console.matchesOnPage', { count: filtered.length }) : '' }}</span>
        <UiButton variant="ghost" size="sm" @click="resetFilters">{{ t('common.reset') }}</UiButton>
      </div>
    </div>

    <UiAlert v-if="!canManage" tone="info">{{ t('admin.readOnlyNotice') }}</UiAlert>

    <ConsoleOpsListState
      :pending="channels.pending.value"
      :error="channels.error.value"
      :retry="channels.refresh"
      :empty="!channels.data.value.data.length"
      :empty-icon="Server"
      :empty-title="t('admin.channelsEmptyTitle')"
      :empty-description="t('admin.channelsEmptyBody')"
    >
      <div v-if="!filtered.length" class="rounded-card border border-line bg-surface">
        <UiEmptyState :title="t('admin.noResultsTitle')" :description="t('admin.noResultsBody')" />
      </div>

      <template v-else>
        <div v-if="batchMode && selected.size > 0" class="flex flex-wrap items-center gap-2">
          <UiBadge tone="outline" class="text-xs">{{ t('admin.selectedCount', { count: selected.size }) }}</UiBadge>
          <UiButton variant="secondary" size="sm" @click="openBatchToggle(true)">{{ t('admin.batchEnable') }}</UiButton>
          <UiButton variant="secondary" size="sm" @click="openBatchToggle(false)">{{ t('admin.batchDisable') }}</UiButton>
        </div>

        <UiTable dense>
          <thead>
            <tr>
              <th v-if="batchMode" class="w-10">
                <UiCheckbox :model-value="allSelected" @update:model-value="toggleAll" />
              </th>
              <th class="num">{{ t('admin.channelId') }}</th>
              <th>{{ t('admin.channelName') }}</th>
              <th>{{ t('admin.provider') }}</th>
              <th>{{ t('common.status') }}</th>
              <th>{{ t('admin.groups') }}</th>
              <th>{{ t('admin.restrictUser') }}</th>
              <th class="num">{{ t('admin.priority') }}</th>
              <th class="num">{{ t('admin.weight') }}</th>
              <th class="num">{{ t('admin.channelMaxConcurrency') }}</th>
              <th>{{ t('admin.usedTokens') }}</th>
              <th>{{ t('admin.channelBalance') }}</th>
              <th>{{ t('admin.responseTime') }}</th>
               <th class="num">{{ t('admin.firstToken') }}</th>
              <th>{{ t('admin.lastTested') }}</th>
              <th v-if="canManage" class="sticky right-0 bg-surface text-right">{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="channel in filtered" :key="channel.id">
              <td v-if="batchMode">
                <UiCheckbox :model-value="selected.has(channel.id)" @update:model-value="toggleSelected(channel.id)" />
              </td>
              <td class="num font-mono text-[13px] text-faint">{{ sensitiveVisible ? channel.id : '••••' }}</td>
              <td class="font-medium text-ink">
                <div class="flex items-center gap-2">
                  {{ sensitiveVisible ? channel.name : '••••' }}
                  <UiTooltip v-if="channel.auto_disabled" :content="channel.disabled_reason || t('admin.autoDisabled')">
                    <UiBadge tone="warn" dot>{{ t('admin.autoDisabled') }}</UiBadge>
                  </UiTooltip>
                  <UiTooltip v-if="channel.proxy_url" :content="sensitiveVisible ? t('admin.proxyConfigured', { url: channel.proxy_url }) : '••••'">
                    <UiBadge tone="outline">{{ t('admin.proxyBadge') }}</UiBadge>
                  </UiTooltip>
                </div>
              </td>
              <td>
                <span class="inline-flex items-center gap-1.5">
                  <component :is="PROVIDER_ICONS[channel.provider] ?? Plug" class="size-4 text-muted" />
                  <UiBadge tone="outline">{{ t(`admin.provider_${channel.provider}`) }}</UiBadge>
                </span>
              </td>
              <td>
                <UiSwitch
                  :model-value="channel.enabled"
                  :disabled="!canManage || busy"
                  :label="channel.enabled ? t('common.disable') : t('common.enable')"
                  @update:model-value="toggle(channel, $event)"
                />
              </td>
              <td>
                <div v-if="channel.groups.length" class="flex flex-wrap gap-1">
                  <template v-for="entry in channelGroupDisplay(channel)" :key="entry.id">
                    <button
                      v-if="entry.groups.length > 1"
                      type="button"
                      class="inline-flex items-center gap-1 rounded-control border border-line px-2 py-0.5 text-xs text-ink hover:bg-sunken"
                      :aria-expanded="expandedChannelGroups.has(`${channel.id}:${entry.id}`)"
                      :aria-label="t(expandedChannelGroups.has(`${channel.id}:${entry.id}`) ? 'admin.collapseSubscriptionGroups' : 'admin.expandSubscriptionGroups', { name: entry.label })"
                      @click="toggleChannelGroups(`${channel.id}:${entry.id}`)"
                    >
                      <component :is="expandedChannelGroups.has(`${channel.id}:${entry.id}`) ? ChevronDown : ChevronRight" class="size-3.5" />
                      {{ sensitiveVisible ? entry.label : '••••' }}
                      <span class="text-faint">{{ entry.groups.length }}</span>
                    </button>
                    <UiBadge v-else tone="outline">{{ sensitiveVisible ? entry.label : '••••' }}</UiBadge>
                    <div v-if="entry.groups.length > 1 && expandedChannelGroups.has(`${channel.id}:${entry.id}`)" class="basis-full flex flex-wrap gap-1 pl-3">
                      <UiBadge v-for="group in entry.groups" :key="group.id" tone="outline">{{ sensitiveVisible ? group.label : '••••' }}</UiBadge>
                    </div>
                  </template>
                </div>
                <span v-else class="text-faint">{{ t('common.all') }}</span>
              </td>
              <td>
                <UiBadge v-if="channel.user_id" tone="clay">{{ sensitiveVisible ? (channel.user_email || channel.user_name || channel.user_id) : '••••' }}</UiBadge>
                <span v-else class="text-faint">{{ t('common.none') }}</span>
              </td>
              <td class="num">{{ channel.priority }}</td>
              <td class="num">{{ channel.weight }}</td>
              <td class="num">
                <span v-if="channel.max_concurrency">{{ channel.max_concurrency }}</span>
                <span v-else class="text-faint">{{ t('admin.concurrencyPlaceholder') }}</span>
              </td>
              <td class="num">
                <UiTooltip :content="t('admin.usedTokensDetail', { requests: formatNumber(channel.used_requests), tokens: formatCompact(channel.used_tokens) })">
                  <span class="text-sm text-ink">{{ sensitiveVisible ? formatCompact(channel.used_tokens) : '••••' }}</span>
                </UiTooltip>
              </td>
              <td class="num text-sm">
                <div v-if="usageWindows(channel.upstream_usage_windows).length" class="space-y-0.5 text-left">
                  <UiTooltip v-for="window in usageWindows(channel.upstream_usage_windows)" :key="window.window" :content="usageWindowText(window)">
                    <span class="block text-[12px] text-muted">{{ usageWindowText(window) }}</span>
                  </UiTooltip>
                </div>
                <span v-else-if="channel.upstream_balance_supported && channel.upstream_balance !== null">{{ formatUpstreamBalance(channel.upstream_balance, channel.upstream_currency) }}</span>
                <span v-else class="text-faint">-</span>
              </td>
              <td>
                <UiBadge :tone="responseTone(channel.response_time_ms)">
                  {{ formatDuration(channel.response_time_ms) }}
                </UiBadge>
               </td>
               <td class="num text-muted">
                 {{ channel.avg_first_token_ms == null ? t('common.none') : t('admin.firstTokenMs', { value: Math.round(channel.avg_first_token_ms) }) }}
               </td>
              <td class="text-muted">
                <UiTooltip :content="formatDateTime(channel.last_test_time)">
                  <span class="text-[13px]">{{ sensitiveVisible ? formatRelativeTime(channel.last_test_time) : '••••' }}</span>
                </UiTooltip>
              </td>
              <td v-if="canManage" class="sticky right-0 bg-surface text-right">
                <div class="flex items-center justify-end gap-1">
                  <UiButton variant="ghost" size="sm" class="hidden sm:inline-flex" @click="openEdit(channel)">{{ t('common.edit') }}</UiButton>
                  <UiDropdownMenu>
                    <template #trigger>
                      <UiButton variant="ghost" size="icon" :aria-label="sensitiveVisible ? `${t('common.actions')} · ${channel.name}` : t('common.actions')" :loading="testingChannelId === channel.id || balanceChannelId === channel.id"><MoreHorizontal class="size-4" /></UiButton>
                    </template>
                    <UiDropdownItem v-if="sensitiveVisible" as="label" class="max-w-56 truncate">{{ channel.name }}</UiDropdownItem>
                    <UiDropdownItem @select="openEdit(channel)">{{ t('common.edit') }}</UiDropdownItem>
                    <UiDropdownItem :disabled="busy" @select="openCopy(channel)"><Copy class="size-4" />{{ t('admin.copyChannel') }}</UiDropdownItem>
                    <UiDropdownItem :disabled="busy" @select="testChannelRow(channel)"><Play class="size-4" />{{ t('admin.testChannel') }}</UiDropdownItem>
                    <UiDropdownItem as="separator" />
                    <UiDropdownItem @select="openKeys(channel)"><KeyRound class="size-4" />{{ t('admin.channelKey') }}</UiDropdownItem>
                    <UiDropdownItem @select="openRoutes(channel)"><ArrowRightLeft class="size-4" />{{ t('nav.modelRoutes') }}</UiDropdownItem>
                    <UiDropdownItem @select="refreshBalance(channel)"><WalletCards class="size-4" />{{ t('admin.refreshChannelBalance') }}</UiDropdownItem>
                    <UiDropdownItem @select="openUsage(channel)"><BarChart3 class="size-4" />{{ t('admin.channelUsage') }}</UiDropdownItem>
                  </UiDropdownMenu>
                </div>
              </td>
            </tr>
          </tbody>
        </UiTable>

      </template>
      <ConsoleOpsPagination v-model:page="page" v-model:page-size="pageSize" :total="channels.data.value.total" />
    </ConsoleOpsListState>

    <UiSlidePanel
      v-model:open="dialogOpen"
      size="lg"
      :title="editingId ? t('admin.editChannel') : t('admin.createChannel')"
    >
      <div class="space-y-4">
        <UiAlert v-if="formError" tone="danger">{{ formError }}</UiAlert>

        <div class="grid gap-4 sm:grid-cols-2">
          <UiField :label="t('admin.channelName')" required>
            <UiInput v-model="form.name" />
          </UiField>
          <UiField :label="t('admin.provider')" :hint="t('admin.providerHint')" required>
            <UiSelect :model-value="form.provider" :options="providerOptions" :placeholder="t('common.selectPlaceholder')" @update:model-value="updateProvider" />
          </UiField>
        </div>

        <UiAlert v-if="form.provider === 'minimax'">{{ t('admin.minimaxPlanHint') }}</UiAlert>

        <UiField :label="t('admin.baseUrl')" :hint="t('admin.baseUrlHint')" required>
          <UiInput v-model="form.base_url" mono :placeholder="t('admin.baseUrlPlaceholder')" />
        </UiField>

        <div class="grid gap-4 sm:grid-cols-2">
          <UiField :label="t('admin.proxyUrl')" :hint="t('admin.proxyUrlHint')">
            <UiInput v-model="form.proxy_url" mono :placeholder="t('admin.proxyUrlPlaceholder')" />
          </UiField>
          <UiField :label="t('admin.proxyUsername')" :hint="t('admin.proxyUsernameHint')">
            <UiInput v-model="form.proxy_username" mono autocomplete="off" :placeholder="t('admin.proxyUsernamePlaceholder')" />
          </UiField>
        </div>

        <UiField
          :label="t('admin.proxyPassword')"
          :hint="editingId && savedProxyPassword ? t('admin.proxyPasswordKeepHint') : t('admin.proxyPasswordHint')"
        >
          <UiInput v-model="form.proxy_password" type="password" autocomplete="new-password" :placeholder="t('admin.proxyPasswordPlaceholder')" />
        </UiField>

        <div class="grid gap-4 sm:grid-cols-2">
          <UiField :label="t('admin.upstreamFormat')" :hint="t('admin.upstreamFormatHint')">
            <UiSelect v-model="form.upstream_format" :options="formatOptions" />
          </UiField>
          <UiField v-if="form.provider === 'custom'" :label="t('admin.upstreamPath')" :hint="t('admin.upstreamPathHint')">
            <UiInput v-model="form.upstream_path" mono :placeholder="t('admin.upstreamPathPlaceholder')" />
          </UiField>
        </div>

        <div class="grid gap-4 sm:grid-cols-2">
          <UiField :label="t('admin.keyType')" :hint="editingId ? t('admin.keyTypeEditHint') : undefined" required>
            <UiSelect v-model="form.key_type" :options="keyTypeOptions" />
          </UiField>
          <UiField :label="t('admin.priority')">
            <UiInput v-model="form.priority" type="number" mono />
          </UiField>
        </div>

        <template v-if="canManage && form.provider === 'minimax'">
          <ConsoleMiniMaxBalanceCredentials
            v-if="dialogOpen && editingId && channels.data.value.data.some(channel => channel.id === editingId && channel.provider === 'minimax')"
            :key="editingId"
            :channel-id="editingId"
          />
          <p v-else class="text-sm text-muted">{{ t('admin.minimaxBalanceSaveChannelFirst') }}</p>
        </template>

        <UiField
          :label="t('admin.apiKey')"
          :hint="editingId ? t('admin.apiKeyHintChannelEdit') : t('admin.apiKeyHintChannelCreate')"
          :required="!editingId"
        >
          <div class="rounded-control border border-line-strong bg-surface p-2">
            <div v-if="keyChips.length" class="flex flex-wrap gap-1.5">
              <span
                v-for="(key, index) in keyChips" :key="`${key}-${index}`"
                class="inline-flex items-center gap-1 rounded-full border border-line bg-sunken py-0.5 pl-2.5 pr-1 font-mono text-[13px] text-ink"
              >
                <span class="max-w-48 truncate">{{ key }}</span>
                <button
                  type="button"
                  class="flex size-4 items-center justify-center rounded-full text-faint transition-colors hover:bg-danger-soft hover:text-danger"
                  :aria-label="t('admin.removeKey')"
                  @click="removeKey(index)"
                >
                  <X class="size-3" />
                </button>
              </span>
            </div>
            <p v-else-if="editingId && savedKeyCount > 0" class="px-1 pb-1 text-2xs text-success">{{ t('admin.apiKeySavedCount', { count: savedKeyCount }) }}</p>
            <p v-else class="px-1 pb-1 text-2xs text-faint">{{ t('admin.keyListEmpty') }}</p>
            <UiTextarea
              v-model="keyDraft"
              mono
              :rows="3"
              :placeholder="t('admin.apiKeysPlaceholder')"
              @keydown.ctrl.enter.prevent="addKey"
              @keydown.meta.enter.prevent="addKey"
            />
          </div>
          <p v-if="keyInputError" class="mt-1 text-xs text-danger">{{ keyInputError }}</p>
        </UiField>

        <UiField :label="t('admin.models')" :hint="t('admin.modelsHint')" required>
          <div class="space-y-2">
            <UiTextarea v-model="form.models" mono :rows="6" :placeholder="t('admin.modelsPlaceholder')" />
            <UiButton variant="secondary" size="sm" :loading="fetching" @click="fetchModels">
              {{ t('admin.fetchModels') }}
            </UiButton>
          </div>
        </UiField>

        <UiField :label="t('admin.testModel')" :hint="t('admin.testModelHint')">
          <UiInput v-model="form.test_model" mono :placeholder="t('admin.testModelPlaceholder')" />
        </UiField>

        <UiField :label="t('admin.groups')" :hint="t('admin.groupsHint')">
          <ConsoleOpsGroupPicker v-model="form.groups" :options="groupOptions" />
        </UiField>

        <UiField :label="t('admin.restrictUser')" :hint="t('admin.restrictUserHint')">
          <UiInput
            v-model="form.user_email"
            type="email"
            :placeholder="t('admin.restrictUserPlaceholder')"
          />
        </UiField>

        <UiAlert v-if="!form.groups.length && !form.user_email.trim()" tone="warn">{{ t('admin.channelAccessWarning') }}</UiAlert>

        <UiField :label="t('admin.sharedDataOnly')" :hint="t('admin.sharedDataOnlyHint')">
          <UiSwitch v-model="form.shared_data_only" />
        </UiField>

        <UiField :label="t('admin.autoDisable')" :hint="t('admin.autoDisableHint')">
          <UiSwitch v-model="form.auto_disable" />
        </UiField>

        <UiField :label="t('admin.channelMaxConcurrency')" :hint="t('admin.channelMaxConcurrencyHint')">
          <UiInput
            v-model="form.max_concurrency"
            type="number"
            min="0"
            max="10000"
            step="1"
            mono
            :placeholder="t('admin.concurrencyPlaceholder')"
          />
        </UiField>

        <UiField :label="t('admin.upstreamServiceTier')" :hint="t('admin.upstreamServiceTierHint')">
          <UiInput
            v-model="upstreamServiceTier"
            mono
            list="channel-service-tiers"
            :disabled="!parsedOverrides"
            :placeholder="t('admin.upstreamServiceTierPlaceholder')"
          />
          <datalist id="channel-service-tiers">
            <option v-for="tier in ['auto', 'default', 'priority', 'fast', 'flex', 'scale', 'standard_only']" :key="tier" :value="tier" />
          </datalist>
        </UiField>

        <UiField :label="t('admin.requestOverrideDelete')" :hint="t('admin.requestOverrideDeleteHint')">
          <UiTextarea v-model="form.delete_fields" mono :rows="2" :placeholder="t('admin.requestOverrideDeletePlaceholder')" />
        </UiField>

        <UiField :label="t('admin.requestOverrideSet')" :hint="t('admin.requestOverrideSetHint')">
          <UiTextarea v-model="form.set_fields" mono :rows="3" :placeholder="t('admin.requestOverrideSetPlaceholder')" />
        </UiField>

        <UiField :label="t('admin.uaPool')" :hint="t('admin.uaPoolHint')">
          <UiTextarea v-model="form.ua_pool" mono :rows="3" :placeholder="t('admin.uaPoolPlaceholder')" />
        </UiField>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="dialogOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="save">{{ t('common.save') }}</UiButton>
      </template>
    </UiSlidePanel>

    <UiSlidePanel
      v-model:open="keysDialogOpen"
      size="md"
      :title="t('admin.manageKeys')"
    >
      <p class="text-sm text-muted mb-4">{{ keysChannelName }}</p>

      <div v-if="!channelKeys.data.value.data.length" class="py-4 text-center text-muted text-sm">
        <p>{{ t('admin.noKeys') }}</p>
        <p class="mt-1">{{ t('admin.keysEmptyHint') }}</p>
      </div>

      <div v-else class="space-y-2">
        <div
          v-for="key in channelKeys.data.value.data" :key="key.id"
          class="flex flex-col gap-3 rounded-control border border-line px-3 py-2 sm:flex-row sm:items-center sm:justify-between"
        >
          <div class="flex min-w-0 flex-1 flex-wrap items-center gap-2">
            <KeyRound class="h-4 w-4 shrink-0 text-faint" />
            <span class="min-w-0 max-w-full truncate text-sm font-medium text-ink sm:max-w-[12rem]">{{ key.name }}</span>
            <UiBadge tone="outline" class="shrink-0">{{ t('admin.keyPriorityShort', { value: key.priority }) }}</UiBadge>
            <UiBadge v-if="!key.enabled" tone="danger" class="shrink-0">{{ t('common.disabled') }}</UiBadge>
            <UiTooltip v-else-if="key.last_error" :content="key.last_error">
              <UiBadge tone="warn" class="shrink-0">{{ t('admin.lastTestFailed') }}</UiBadge>
            </UiTooltip>
            <span v-if="usageWindows(key.upstream_usage_windows).length" class="flex flex-wrap gap-1 text-[12px] text-muted shrink-0">
              <UiTooltip v-for="window in usageWindows(key.upstream_usage_windows)" :key="window.window" :content="usageWindowText(window)">
                <span>{{ usageWindowText(window) }}</span>
              </UiTooltip>
            </span>
            <span v-else-if="key.upstream_balance_supported && key.upstream_balance !== null" class="numeric text-[13px] text-muted shrink-0">
              {{ formatUpstreamBalance(key.upstream_balance, key.upstream_currency) }}
            </span>
            <UiTooltip v-else-if="key.upstream_balance_error" :content="key.upstream_balance_error">
              <span class="text-[13px] text-warn shrink-0">-</span>
            </UiTooltip>
            <span v-else class="text-[13px] text-faint shrink-0">-</span>
          </div>
          <div class="flex w-full flex-wrap items-center justify-end gap-1 sm:w-auto sm:shrink-0">
            <UiButton variant="ghost" size="sm" :loading="balanceKeyId === key.id" :disabled="busy" :title="t('admin.queryKeyBalance')" @click="queryKeyBalance(key)">
              <WalletCards class="h-4 w-4" />
            </UiButton>
            <UiSwitch
              :model-value="key.enabled"
              size="sm"
              :disabled="busy"
              @update:model-value="toggleKey(key)"
            />
            <UiButton v-if="canManage" variant="ghost" size="sm" :disabled="busy" :title="t('console.revealKey')" @click="openRevealKey(key)">
              <Eye class="h-4 w-4" />
            </UiButton>
            <UiButton variant="ghost" size="sm" :disabled="busy" @click="openEditKey(key)">
              {{ t('common.edit') }}
            </UiButton>
            <UiButton variant="secondary" size="sm" :loading="busy" :disabled="busy" @click="testKey(key)">
              <Play class="h-4 w-4" />
              <span class="ml-1">{{ t('admin.testKey') }}</span>
            </UiButton>
            <UiButton variant="ghost" size="sm" :disabled="busy" @click="deleteKey(key)">
              {{ t('common.delete') }}
            </UiButton>
          </div>
        </div>
      </div>

      <div class="mt-4">
        <UiButton size="sm" @click="openCreateKey">{{ t('admin.addKey') }}</UiButton>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="keysDialogOpen = false">{{ t('common.close') }}</UiButton>
      </template>
    </UiSlidePanel>

    <UiSlidePanel
      v-model:open="keyDialogOpen"
      size="sm"
      :title="editingKeyId ? t('admin.editKey') : t('admin.addKey')"
    >
      <div class="space-y-4">
        <UiAlert v-if="keyFormError" tone="danger">{{ keyFormError }}</UiAlert>

        <UiField :label="t('admin.apiKey')" :required="!editingKeyId" :hint="editingKeyId ? t('admin.apiKeyEditHint') : undefined">
          <UiInput v-model="keyForm.api_key" mono :placeholder="t('admin.apiKeysPlaceholder')" />
        </UiField>

        <UiField :label="t('admin.keyName')" :required="!!editingKeyId">
          <UiInput v-model="keyForm.name" :placeholder="t('admin.keyNamePlaceholder')" />
        </UiField>

        <UiField :label="t('admin.keyPriority')" :hint="t('admin.keyPriorityHint')">
          <UiInput v-model="keyForm.priority" type="number" mono />
        </UiField>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="keyDialogOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="saveKey">{{ t('common.save') }}</UiButton>
      </template>
    </UiSlidePanel>

    <UiDialog v-model:open="keyRevealOpen" size="sm" :title="t('console.revealKeyTitle')">
      <div class="space-y-3">
        <UiAlert tone="warn">{{ t('console.revealKeyWarning') }}</UiAlert>

        <UiField :label="t('console.keySecret')">
          <div class="flex items-center gap-2">
            <code class="min-w-0 flex-1 truncate rounded-control bg-sunken px-3 py-2 font-mono text-[13px] text-ink">
              {{ revealedSecret || '••••••••' }}
            </code>
            <ConsoleUserCopyButton
              v-if="revealedSecret"
              :value="revealedSecret"
              :success-message="t('console.keySecretCopied')"
            />
          </div>
        </UiField>

        <p v-if="revealError" class="text-[13px] text-danger">{{ revealError }}</p>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="keyRevealOpen = false">{{ t('common.close') }}</UiButton>
        <UiButton v-if="revealError" :loading="busy" @click="loadRevealedSecret">
          {{ t('common.retry') }}
        </UiButton>
      </template>
    </UiDialog>

    <UiSlidePanel
      v-model:open="routesDialogOpen"
      size="md"
      :title="t('admin.modelRoutes')"
    >
      <p class="text-sm text-muted mb-4">{{ routesChannelName }}</p>

      <div v-if="!channelRoutes.data.value.data.length" class="py-4 text-center text-muted text-sm">
        <p>{{ t('admin.noRoutes') }}</p>
        <p class="mt-1">{{ t('admin.routesEmptyHint') }}</p>
      </div>

      <div v-else class="space-y-2">
        <div
          v-for="route in channelRoutes.data.value.data" :key="route.id"
          class="flex items-center justify-between rounded-control border border-line px-3 py-2"
        >
          <div class="flex items-center gap-2 min-w-0">
            <ArrowRightLeft class="h-4 w-4 text-faint shrink-0" />
            <div class="flex flex-col min-w-0">
              <span class="text-sm font-medium text-ink truncate">{{ route.public_model }}</span>
              <span class="text-xs text-muted truncate">{{ route.upstream_model }}</span>
            </div>
            <UiBadge v-if="!route.enabled" tone="danger" class="shrink-0">{{ t('common.disabled') }}</UiBadge>
            <UiBadge v-if="route.hidden" tone="outline" class="shrink-0">{{ t('admin.hidden') }}</UiBadge>
          </div>
          <div class="flex items-center gap-1 shrink-0">
            <UiSwitch
              :model-value="route.enabled"
              size="sm"
              :label="route.enabled ? t('common.enabled') : t('common.disabled')"
              :disabled="busy"
              @update:model-value="toggleRouteEnabled(route)"
            />
            <UiSwitch
              :model-value="route.hidden"
              size="sm"
              :label="t('admin.hidden')"
              :disabled="busy"
              @update:model-value="toggleRouteHidden(route)"
            />
            <UiButton variant="ghost" size="sm" :disabled="busy" @click="openEditRoute(route)">
              {{ t('common.edit') }}
            </UiButton>
            <UiButton variant="danger" size="sm" :disabled="busy" @click="deleteRoute(route)">
              {{ t('common.delete') }}
            </UiButton>
          </div>
        </div>
      </div>

      <div class="mt-4">
        <UiButton size="sm" @click="openCreateRoute">{{ t('admin.createModelRoute') }}</UiButton>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="routesDialogOpen = false">{{ t('common.close') }}</UiButton>
      </template>
    </UiSlidePanel>

    <UiSlidePanel
      v-model:open="routeDialogOpen"
      size="sm"
      :title="editingRouteId ? t('admin.editModelRoute') : t('admin.createModelRoute')"
    >
      <div class="space-y-4">
        <UiAlert v-if="routeFormError" tone="danger">{{ routeFormError }}</UiAlert>

        <UiField :label="t('admin.publicModel')" required>
          <UiInput v-model="routeForm.public_model" mono />
        </UiField>

        <UiField :label="t('admin.upstreamModel')" required>
          <UiInput v-model="routeForm.upstream_model" mono />
        </UiField>

        <div class="grid gap-4 sm:grid-cols-2">
          <UiField :label="t('admin.priority')">
            <UiInput v-model="routeForm.priority" type="number" mono />
          </UiField>
          <UiField :label="t('admin.weight')">
            <UiInput v-model="routeForm.weight" type="number" mono />
          </UiField>
        </div>

        <UiField :label="t('admin.hidden')" :hint="t('admin.hiddenHint')">
          <UiSwitch v-model="routeForm.hidden" />
        </UiField>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="routeDialogOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="saveRoute">{{ t('common.save') }}</UiButton>
      </template>
    </UiSlidePanel>

    <UiSlidePanel
      v-model:open="usageDialogOpen"
      size="lg"
      :title="usageChannelName"
    >
      <UiTabs v-model="usageTab" :items="usageTabs" class="mb-4" />

      <div v-if="usageTab === 'stats'">
        <p class="text-sm text-muted mb-4">{{ t('admin.channelUsageLead') }}</p>

        <UiSkeleton v-if="channelUsageStats.pending.value" :rows="4" />
        <div v-else class="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <div v-for="tile in usageStatTiles" :key="tile.key" class="rounded-card border border-line bg-surface px-4 py-3">
            <p class="text-2xs text-muted">{{ t(`admin.${tile.key}`) }}</p>
            <p class="numeric mt-1 text-lg text-ink">{{ tile.value }}</p>
          </div>
        </div>
      </div>

      <div v-else-if="usageTab === 'quota'">
        <p class="text-sm text-muted mb-4">{{ t('admin.channelQuotaLead') }}</p>

        <UiSkeleton v-if="channelQuota.pending.value" :rows="3" />

        <div v-else-if="!channelQuota.data.value.limits.length" class="py-4 text-center text-muted text-sm">
          <p>{{ t('admin.quotaNoLimits') }}</p>
          <p class="mt-1">{{ t('admin.quotaNoLimitsHint') }}</p>
        </div>

        <div v-else class="space-y-2">
          <div
            v-for="limit in channelQuota.data.value.limits" :key="limit.id"
            class="rounded-control border border-line px-3 py-2"
          >
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <UiBadge tone="outline">{{ t(`admin.quotaWindow${limit.window.charAt(0).toUpperCase() + limit.window.slice(1)}`) }}</UiBadge>
              </div>
              <div v-if="canManage" class="flex items-center gap-1">
                <UiButton variant="ghost" size="sm" @click="openEditQuota(limit)">{{ t('common.edit') }}</UiButton>
                <UiButton variant="danger" size="sm" @click="deleteQuota(limit.window)">{{ t('common.delete') }}</UiButton>
              </div>
            </div>
            <div class="mt-2 grid gap-2 sm:grid-cols-2 text-sm">
              <div>
                <span class="text-muted">{{ t('admin.quotaMaxRequests') }}:</span>
                <span class="numeric text-ink ml-1">{{ limit.max_requests != null ? formatNumber(limit.max_requests) : '—' }}</span>
                <template v-if="quotaUsageForWindow(limit.window)">
                  <span class="text-faint ml-1">/ {{ formatNumber(quotaUsageForWindow(limit.window)!.requests) }}</span>
                </template>
              </div>
              <div>
                <span class="text-muted">{{ t('admin.quotaMaxTokens') }}:</span>
                <span class="numeric text-ink ml-1">{{ limit.max_tokens != null ? formatNumber(limit.max_tokens) : '—' }}</span>
                <template v-if="quotaUsageForWindow(limit.window)">
                  <span class="text-faint ml-1">/ {{ formatCompact(quotaUsageForWindow(limit.window)!.tokens) }}</span>
                </template>
              </div>
            </div>
          </div>
        </div>

        <div v-if="canManage" class="mt-4">
          <UiButton size="sm" @click="openCreateQuota">{{ t('admin.quotaAddLimit') }}</UiButton>
        </div>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="usageDialogOpen = false">{{ t('common.close') }}</UiButton>
      </template>
    </UiSlidePanel>

    <UiSlidePanel
      v-model:open="quotaDialogOpen"
      size="sm"
      :title="editingQuotaWindow ? t('admin.quotaEditLimit') : t('admin.quotaAddLimit')"
    >
      <div class="space-y-4">
        <UiAlert v-if="quotaFormError" tone="danger">{{ quotaFormError }}</UiAlert>

        <UiField :label="t('admin.quotaWindow')" required>
          <UiSelect
            v-model="quotaForm.window"
            :options="QUOTA_WINDOWS"
            :disabled="!!editingQuotaWindow"
          />
        </UiField>

        <UiField :label="t('admin.quotaMaxRequests')" :hint="t('admin.quotaMaxRequestsHint')">
          <UiInput v-model="quotaForm.max_requests" type="number" mono />
        </UiField>

        <UiField :label="t('admin.quotaMaxTokens')" :hint="t('admin.quotaMaxTokensHint')">
          <UiInput v-model="quotaForm.max_tokens" type="number" mono />
        </UiField>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="quotaDialogOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="saveQuota">{{ t('common.save') }}</UiButton>
      </template>
    </UiSlidePanel>

    <UiDialog
      v-model:open="batchConfirmOpen"
      size="sm"
      :title="batchEnabled ? t('admin.batchEnable') : t('admin.batchDisable')"
    >
      <p class="text-sm text-muted">
        {{ t('admin.confirmBatchToggle', { toggle: batchEnabled ? t('common.enable') : t('common.disable'), count: selected.size }) }}
      </p>
      <template #footer>
        <UiButton variant="secondary" @click="batchConfirmOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="confirmBatchToggle">{{ t('common.confirm') }}</UiButton>
      </template>
    </UiDialog>

    <UiDialog v-model:open="copyConfirmOpen" size="sm" :title="t('admin.copyChannelTitle')">
      <p class="text-sm text-muted">
        {{ t('admin.copyChannelConfirm', { name: copyTarget?.name ?? '' }) }}
      </p>
      <UiField :label="t('admin.channelName')" :hint="t('admin.copyChannelNameHint')" class="mt-4">
        <UiInput v-model="copyName" />
      </UiField>
      <template #footer>
        <UiButton variant="secondary" @click="copyConfirmOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="confirmCopy">{{ t('common.confirm') }}</UiButton>
      </template>
    </UiDialog>
  </div>
</template>
