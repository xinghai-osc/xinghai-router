<script setup lang="ts">
import { KeyRound, MoreHorizontal, Plus } from 'lucide-vue-next'
import { endpoints, type AccountKeyForm, type ApiKey, type CatalogModel, type Group, type KeyQuota, type KeyQuotaForm, type KeyQuotaLimit, type UserSubscription } from '~/src/api'
import { formatCompact, formatDateTime, formatMoney, formatNumber } from '~/src/format'
import { periodLabel } from '~/src/subscriptions'

definePageMeta({ layout: 'console', middleware: 'console-auth' })

const { t } = useI18n()
const { toast } = useToast()
const { settings } = useSiteSettings()
const route = useRoute()

useHead({ title: () => `${t('nav.keys')} · ${settings.value.name}` })

const { data: keys, pending, error, refresh } = useResource(
  () => endpoints.getAccountKeys(),
  { data: [] as ApiKey[] },
)
const { data: groups, pending: groupsPending, error: groupsError, load: loadGroups } = useResource(
  () => endpoints.getAccountGroups(),
  { data: [] as string[], groups: [] as Group[] },
  { immediate: false },
)
const { data: subscriptions, pending: subscriptionsPending, error: subscriptionsError, load: loadSubscriptions } = useResource(
  () => endpoints.getAccountSubscriptions(),
  { data: [] as UserSubscription[] },
  { immediate: false },
)
const { data: catalog, pending: catalogPending, error: catalogError, load: loadCatalog } = useResource(
  () => endpoints.getModelCatalog(),
  { data: [] as CatalogModel[] },
  { immediate: false },
)
const { busy, run } = useAction()

const formOpen = ref(false)
const optionsError = computed(() => groupsError.value || subscriptionsError.value || catalogError.value)
function loadFormOptions() {
  return Promise.all([loadGroups(), loadSubscriptions(), loadCatalog()])
}
watch(formOpen, (open) => { if (open) void loadFormOptions() })

const secretOpen = ref(false)
const revealOpen = ref(false)
const revokeOpen = ref(false)
const opencodeOpen = ref(false)
const editing = ref<ApiKey | null>(null)
const revoking = ref<ApiKey | null>(null)
const revealing = ref<ApiKey | null>(null)
const opencodeKey = ref<ApiKey | null>(null)
const secret = ref('')
const revealedSecret = ref('')
const revealError = ref('')
const opencodeConfig = ref('')
const opencodeError = ref('')
const opencodeFormat = ref<'opencode' | 'codex'>('opencode')
const opencodeThinking = ref<'none' | 'low' | 'medium' | 'high'>('medium')
const formError = ref('')
const form = reactive({ name: '', expiresOn: '', groupId: '', subscriptionId: '', allowedModels: '' })

const parsedAllowedModels = computed(() => form.allowedModels
  .split(/[\n,]/)
  .map(model => model.trim())
  .filter(Boolean))

const catalogModel = ref('')
const catalogModelOptions = computed(() => {
  const chosen = new Set(parsedAllowedModels.value)
  return catalog.value.data
    .map(item => item.model)
    .filter(model => model && !chosen.has(model))
    .sort((a, b) => a.localeCompare(b))
    .map(model => ({ value: model, label: model }))
})

watch(catalogModel, (value) => {
  if (!value) return
  form.allowedModels = [...parsedAllowedModels.value, value].join(', ')
  catalogModel.value = ''
})

const activeSubscriptions = computed(() => subscriptions.value.data.filter(subscription =>
  subscription.status === 'active' && (!subscription.current_period_end || new Date(subscription.current_period_end).getTime() > Date.now()),
))
const subscriptionOptions = computed(() => [
  { value: '', label: t('console.keySubscriptionAuto') },
  ...activeSubscriptions.value.map(subscription => ({
    value: subscription.id,
    label: `${subscription.display_name} · ${periodLabel(t, subscription.billing_period, 'console')} · ${subscription.current_period_end ? formatDateTime(subscription.current_period_end) : t('console.keyNeverExpires')}`,
  })),
])

const quotaPanelOpen = ref(false)
const editingQuotaWindow = ref('')
const quotaFormError = ref('')
const quotaForm = reactive({ window: 'day' as 'day' | 'month' | 'total', maxRequests: '', maxTokens: '', maxCost: '' })
const keyQuota = useResource(
  () => editing.value && formOpen.value ? endpoints.getKeyQuota(editing.value.id) : Promise.resolve({ limits: [], usage: [] } as KeyQuota),
  { limits: [], usage: [] } as KeyQuota,
  { immediate: false },
)

const QUOTA_WINDOWS = computed(() => [
  { value: 'day', label: t('console.quotaWindowDay') },
  { value: 'month', label: t('console.quotaWindowMonth') },
  { value: 'total', label: t('console.quotaWindowTotal') },
])

const groupOptions = computed(() => [
  { value: '', label: t('console.keyGroupDefault') },
  ...groups.value.groups.map(group => ({
    value: group.id,
    label: group.public ? `${group.display_name || group.name} (${t('admin.groupPublic')})` : (group.display_name || group.name),
  })),
])

const selectedGroup = computed(() => groups.value.groups.find(group => group.id === form.groupId))

const STATES = {
  active: { tone: 'success', labelKey: 'console.keyStatusActive' },
  revoked: { tone: 'danger', labelKey: 'console.keyStatusRevoked' },
  expired: { tone: 'warn', labelKey: 'console.keyStatusExpired' },
} as const

function keyState(key: ApiKey): keyof typeof STATES {
  if (key.revoked_at) return 'revoked'
  if (key.expires_at && new Date(key.expires_at).getTime() < Date.now()) return 'expired'
  return 'active'
}

const search = ref('')
const status = ref('')
const statusOptions = computed(() => [
  { value: '', label: t('console.statusAll') },
  ...Object.entries(STATES).map(([value, state]) => ({ value, label: t(state.labelKey) })),
])
const rows = computed(() => {
  const term = search.value.trim().toLowerCase()
  return keys.value.data.filter(key => {
    if (status.value && keyState(key) !== status.value) return false
    return !term || [key.name, key.key_prefix, key.group_name, ...(key.allowed_models || [])].some(value => value?.toLowerCase().includes(term))
  }).map(key => ({ key, state: STATES[keyState(key)] }))
})

function resetFilters() {
  search.value = ''
  status.value = ''
}

/** `<input type="date">` speaks local `YYYY-MM-DD`; the API speaks RFC3339. */
function toDateInput(value: string | null): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const month = `${date.getMonth() + 1}`.padStart(2, '0')
  const day = `${date.getDate()}`.padStart(2, '0')
  return `${date.getFullYear()}-${month}-${day}`
}

function toRfc3339(value: string): string {
  if (!value) return ''
  const date = new Date(`${value}T23:59:59`)
  return Number.isNaN(date.getTime()) ? '' : date.toISOString()
}

function openCreate() {
  editing.value = null
  formError.value = ''
  form.name = ''
  form.expiresOn = ''
  form.groupId = ''
  form.subscriptionId = ''
  form.allowedModels = ''
  formOpen.value = true
}

function openEdit(key: ApiKey) {
  editing.value = key
  formError.value = ''
  form.name = key.name
  form.expiresOn = toDateInput(key.expires_at)
  form.groupId = key.group_id
  form.subscriptionId = key.subscription_id
  form.allowedModels = (key.allowed_models ?? []).join(', ')
  formOpen.value = true
  keyQuota.refresh()
}

function openRevoke(key: ApiKey) {
  revoking.value = key
  revokeOpen.value = true
}

function openReveal(key: ApiKey) {
  revealing.value = key
  revealedSecret.value = ''
  revealError.value = ''
  revealOpen.value = true
}

function openOpenCode(key: ApiKey) {
  opencodeKey.value = key
  opencodeConfig.value = ''
  opencodeError.value = ''
  opencodeFormat.value = 'opencode'
  opencodeThinking.value = 'medium'
  opencodeOpen.value = true
}

const opencodeSecret = ref('')
const opencodeCatalog = ref<CatalogModel[]>([])

async function loadOpenCodeConfig() {
  const target = opencodeKey.value
  if (!target) return
  opencodeConfig.value = ''
  opencodeError.value = ''
  const ok = await run(async () => {
    const [revealed, catalog] = await Promise.all([
      endpoints.revealAccountKey(target.id),
      endpoints.getModelCatalog(),
    ])
    opencodeSecret.value = revealed.key
    opencodeCatalog.value = catalog.data
    opencodeConfig.value = opencodeFormat.value === 'codex' ? buildCodeXConfig() : buildOpenCodeConfig()
  })
  if (!ok) opencodeError.value = t('console.opencodeConfigFailed')
}

function buildOpenCodeConfig(): string {
  const baseURL = `${(useSiteSettings().settings.value.api_base_urls?.[0] || useRequestURL().origin).replace(/\/+$/, '')}/api/v1`
  const providerId = 'xinghai'
  const models: Record<string, { name: string; options?: { reasoningEffort: string } }> = {}
  for (const model of opencodeCatalog.value) {
    const entry: { name: string; options?: { reasoningEffort: string } } = { name: model.model }
    if (opencodeThinking.value !== 'none') entry.options = { reasoningEffort: opencodeThinking.value }
    models[model.model] = entry
  }
  const config: Record<string, unknown> = {
    $schema: 'https://opencode.ai/config.json',
    provider: {
      [providerId]: {
        npm: '@ai-sdk/openai-compatible',
        name: providerId,
        options: { baseURL, apiKey: opencodeSecret.value },
        models,
      },
    },
  }
  if (opencodeCatalog.value.length) config.model = `${providerId}/${opencodeCatalog.value[0].model}`
  return JSON.stringify(config, null, 2)
}

function buildCodeXConfig(): string {
  const baseURL = `${(useSiteSettings().settings.value.api_base_urls?.[0] || useRequestURL().origin).replace(/\/+$/, '')}/api/v1`
  const providerId = 'xinghai'
  const model = opencodeCatalog.value[0]?.model ?? ''
  const effort = opencodeThinking.value
  const lines = [
    `model = "${model}"`,
    `model_provider = "${providerId}"`,
    `model_reasoning_effort = "${effort}"`,
    '',
    `[model_providers.${providerId}]`,
    `name = "Xinghai"`,
    `base_url = "${baseURL}"`,
    `env_key = "XINGHAI_API_KEY"`,
    `wire_api = "responses"`,
  ]
  return lines.join('\n')
}

function rebuildOpenCodeConfig() {
  if (!opencodeSecret.value) return
  opencodeConfig.value = opencodeFormat.value === 'codex' ? buildCodeXConfig() : buildOpenCodeConfig()
}

async function loadRevealedSecret() {
  const target = revealing.value
  if (!target) return
  revealedSecret.value = ''
  revealError.value = ''
  const ok = await run(async () => { revealedSecret.value = (await endpoints.revealAccountKey(target.id)).key })
  if (!ok) revealError.value = t('console.keyRevealFailed')
}

async function submitForm() {
  const name = form.name.trim()
  if (!name) {
    formError.value = t('console.keyNameRequired')
    return
  }
  const payload: AccountKeyForm = { name, expires_at: toRfc3339(form.expiresOn), group_id: form.groupId, subscription_id: form.subscriptionId, allowed_models: parsedAllowedModels.value }
  const target = editing.value

  if (target) {
    const ok = await run(() => endpoints.updateAccountKey(target.id, payload))
    if (!ok) { toast.error(t('common.actionFailed')); return }
    formOpen.value = false
    toast.success(t('console.keyUpdated'))
    await refresh()
    return
  }

  let created = ''
  const ok = await run(async () => { created = (await endpoints.createAccountKey(payload)).key })
  if (!ok) { toast.error(t('common.actionFailed')); return }
  formOpen.value = false
  secret.value = created
  secretOpen.value = true
  toast.success(t('console.keyCreated'))
  await refresh()
}

async function confirmRevoke() {
  const target = revoking.value
  if (!target) return
  const ok = await run(() => endpoints.revokeAccountKey(target.id))
  revokeOpen.value = false
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('console.keyRevoked'))
  await refresh()
}

function openCreateQuota() {
  editingQuotaWindow.value = ''
  quotaFormError.value = ''
  quotaForm.window = 'day'
  quotaForm.maxRequests = ''
  quotaForm.maxTokens = ''
  quotaForm.maxCost = ''
  quotaPanelOpen.value = true
}

function openEditQuota(limit: KeyQuotaLimit) {
  if (limit.source !== 'self_service' || limit.window === 'minute') return
  editingQuotaWindow.value = limit.window
  quotaFormError.value = ''
  quotaForm.window = limit.window
  quotaForm.maxRequests = limit.max_requests != null ? String(limit.max_requests) : ''
  quotaForm.maxTokens = limit.max_tokens != null ? String(limit.max_tokens) : ''
  quotaForm.maxCost = limit.max_cost != null ? String(limit.max_cost) : ''
  quotaPanelOpen.value = true
}

async function saveQuota() {
  const target = editing.value
  if (!target) return
  quotaFormError.value = ''
  const maxRequests = String(quotaForm.maxRequests ?? '').trim()
  const maxTokens = String(quotaForm.maxTokens ?? '').trim()
  const maxCost = String(quotaForm.maxCost ?? '').trim()
  if (!maxRequests && !maxTokens && !maxCost) {
    quotaFormError.value = t('console.quotaLimitInvalid')
    return
  }
  const form: KeyQuotaForm = { window: quotaForm.window }
  if (maxRequests) {
    const val = Number(maxRequests)
    if (!Number.isInteger(val) || val < 0 || val > 1e12) { quotaFormError.value = t('console.quotaLimitInvalid'); return }
    form.max_requests = val
  }
  if (maxTokens) {
    const val = Number(maxTokens)
    if (!Number.isInteger(val) || val < 0 || val > 1e12) { quotaFormError.value = t('console.quotaLimitInvalid'); return }
    form.max_tokens = val
  }
  if (maxCost) {
    const val = Number(maxCost)
    if (!Number.isFinite(val) || val < 0 || val > 1e9) { quotaFormError.value = t('console.quotaLimitInvalid'); return }
    form.max_cost = val
  }
  const ok = await run(() => endpoints.upsertKeyQuota(target.id, form))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('console.quotaSaved'))
  quotaPanelOpen.value = false
  await keyQuota.refresh()
}

async function deleteQuota(window: string) {
  const target = editing.value
  if (!target) return
  const ok = await run(() => endpoints.deleteKeyQuota(target.id, window))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('console.quotaDeleted'))
  await keyQuota.refresh()
}

function quotaUsageForWindow(window: string) {
  return keyQuota.data.value.usage.find(u => u.window === window)
}

function quotaProgress(used: number, max: number | null): number {
  if (max == null || max === 0) return 0
  return Math.min(100, Math.round((used / max) * 100))
}

watch(secretOpen, (open) => { if (!open) secret.value = '' })
watch(revealOpen, (open) => { if (open && revealing.value) loadRevealedSecret() })
watch(revealOpen, (open) => { if (!open) { revealedSecret.value = ''; revealing.value = null } })
watch(opencodeOpen, (open) => { if (open && opencodeKey.value) loadOpenCodeConfig() })
watch(opencodeOpen, (open) => { if (!open) { opencodeConfig.value = ''; opencodeKey.value = null; opencodeSecret.value = ''; opencodeCatalog.value = [] } })
watch(opencodeFormat, () => rebuildOpenCodeConfig())
watch(opencodeThinking, () => rebuildOpenCodeConfig())

onMounted(() => { if (route.query.create) openCreate() })
</script>

<template>
  <div class="space-y-4">
    <UiCard :title="t('nav.keys')" :description="t('console.keysDescription')" flush>
      <template #actions>
        <UiButton size="sm" @click="openCreate">
          <Plus class="size-4" />
          {{ t('console.createKey') }}
        </UiButton>
      </template>

      <div class="space-y-3 p-3 sm:p-4">
        <div v-if="keys.data.length" class="flex flex-wrap items-center gap-2">
          <ConsoleOpsSearch v-model="search" :placeholder="t('console.keySearch')" />
          <div class="w-36"><UiSelect v-model="status" :options="statusOptions" /></div>
          <UiButton v-if="status || search" variant="ghost" size="sm" @click="resetFilters">{{ t('common.reset') }}</UiButton>
          <span v-if="!pending && !error" class="numeric ml-auto text-xs text-muted" role="status">{{ t('common.totalItems', { total: rows.length }) }}</span>
        </div>
        <ConsoleUserDataState
          :pending="pending"
          :error="error"
          :retry="refresh"
          :empty="!rows.length"
          :rows="5"
          :empty-icon="KeyRound"
          :empty-title="t(keys.data.length ? 'console.noMatchTitle' : 'console.keysEmptyTitle')"
          :empty-description="t(keys.data.length ? 'console.noMatchBody' : 'console.keysEmptyBody')"
        >
          <template #empty-action>
            <UiButton v-if="keys.data.length" variant="secondary" size="sm" @click="resetFilters">{{ t('common.reset') }}</UiButton>
            <UiButton v-else size="sm" @click="openCreate">{{ t('console.createKey') }}</UiButton>
          </template>

          <UiTable dense>
            <thead>
              <tr>
                <th>{{ t('common.name') }}</th>
                <th>{{ t('common.status') }}</th>
                <th>{{ t('console.group') }}</th>
                <th>{{ t('console.keyAllowedModels') }}</th>
                <th>{{ t('console.keySubscription') }}</th>
                <th>{{ t('console.keyExpiry') }}</th>
                <th>{{ t('console.keyLastUsed') }}</th>
                <th>{{ t('common.createdAt') }}</th>
                <th class="sticky right-0 bg-surface text-right">{{ t('common.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="{ key, state } in rows" :key="key.id">
                <td>
                  <div class="w-36 [overflow-wrap:anywhere] sm:w-44">
                    <p class="font-medium">{{ key.name }}</p>
                    <code class="font-mono text-xs text-muted" :title="t('console.keyPrefix')">{{ key.key_prefix }}</code>
                  </div>
                </td>
                <td><UiBadge :tone="state.tone" dot>{{ t(state.labelKey) }}</UiBadge></td>
                <td class="text-muted">{{ key.group_name || t('console.keyGroupDefault') }}</td>
                <td>
                  <span v-if="!key.allowed_models?.length" class="text-faint">{{ t('console.keyAllModels') }}</span>
                  <span v-else class="flex flex-wrap gap-1">
                    <UiBadge v-for="model in key.allowed_models.slice(0, 3)" :key="model" tone="outline">{{ model }}</UiBadge>
                    <span v-if="key.allowed_models.length > 3" class="text-2xs text-faint">+{{ key.allowed_models.length - 3 }}</span>
                  </span>
                </td>
                <td class="text-muted">{{ key.subscription_name || t('console.keySubscriptionAuto') }}</td>
                <td class="text-muted">{{ key.expires_at ? formatDateTime(key.expires_at) : t('console.keyNeverExpires') }}</td>
                <td class="text-muted">{{ key.last_used_at ? formatDateTime(key.last_used_at) : t('console.keyNeverUsed') }}</td>
                <td class="text-muted">{{ formatDateTime(key.created_at) }}</td>
                <td class="sticky right-0 bg-surface text-right">
                  <UiDropdownMenu>
                    <template #trigger>
                      <UiButton variant="ghost" size="icon" :aria-label="`${t('common.actions')} · ${key.name}`">
                        <MoreHorizontal class="size-4" />
                      </UiButton>
                    </template>
                    <UiDropdownItem :disabled="Boolean(key.revoked_at)" @select="openEdit(key)">
                      {{ t('common.edit') }}
                    </UiDropdownItem>
                    <UiDropdownItem :disabled="Boolean(key.revoked_at) || !key.revealable" @select="openReveal(key)">
                      {{ t('console.revealKey') }}
                    </UiDropdownItem>
                    <UiDropdownItem :disabled="Boolean(key.revoked_at) || !key.revealable" @select="openOpenCode(key)">
                      {{ t('console.opencodeConfig') }}
                    </UiDropdownItem>
                    <UiDropdownItem as="separator" />
                    <UiDropdownItem danger :disabled="Boolean(key.revoked_at)" @select="openRevoke(key)">
                      {{ t('console.revokeKey') }}
                    </UiDropdownItem>
                  </UiDropdownMenu>
                </td>
              </tr>
            </tbody>
          </UiTable>
        </ConsoleUserDataState>
      </div>
    </UiCard>

    <UiSlidePanel
      v-model:open="formOpen"
      size="sm"
      :title="editing ? t('console.editKey') : t('console.createKey')"
    >
      <form class="space-y-4" @submit.prevent="submitForm">
        <UiField :label="t('console.keyName')" required :error="formError">
          <UiInput v-model="form.name" :placeholder="t('console.keyNamePlaceholder')" />
        </UiField>

        <UiField :label="t('console.keyExpiry')" :hint="t('console.keyExpiryHint')">
          <UiInput v-model="form.expiresOn" type="date" />
        </UiField>

        <UiAlert v-if="optionsError" tone="danger" :title="t('common.loadFailed')">
          {{ optionsError }}
          <UiButton type="button" variant="link" size="sm" @click="loadFormOptions()">{{ t('common.retry') }}</UiButton>
        </UiAlert>
        <UiField :label="t('console.group')">
          <UiSelect
            v-model="form.groupId"
            :disabled="groupsPending"
            :options="groupOptions"
            :placeholder="t('common.selectPlaceholder')"
          />
          <p v-if="selectedGroup?.description" class="mt-1.5 text-xs leading-relaxed text-muted">
            {{ selectedGroup.description }}
          </p>
        </UiField>

        <UiField :label="t('console.keySubscription')" :hint="t('console.keySubscriptionHint')">
          <UiSelect
            v-model="form.subscriptionId"
            :disabled="subscriptionsPending"
            :options="subscriptionOptions"
            :placeholder="t('common.selectPlaceholder')"
          />
        </UiField>

        <UiField :label="t('console.keyAllowedModels')" :hint="t('console.keyAllowedModelsHint')">
          <UiTextarea
            v-model="form.allowedModels"
            :rows="3"
            mono
            :placeholder="t('console.keyAllowedModelsPlaceholder')"
          />
          <div v-if="parsedAllowedModels.length" class="mt-2 flex flex-wrap gap-1.5">
            <UiBadge v-for="model in parsedAllowedModels" :key="model" tone="outline">{{ model }}</UiBadge>
          </div>
        </UiField>

        <UiField :label="t('console.keyAllowedModelsPick')">
          <UiSelect
            v-model="catalogModel"
            :disabled="catalogPending"
            :options="catalogModelOptions"
            :placeholder="t('console.keyAllowedModelsPick')"
          />
        </UiField>
      </form>

      <div v-if="editing" class="mt-6 border-t border-line pt-4">
        <div class="mb-3 flex items-center justify-between">
          <div>
            <h3 class="text-sm font-medium text-ink">{{ t('console.usageLimits') }}</h3>
            <p class="text-[13px] text-muted">{{ t('console.usageLimitsHint') }}</p>
          </div>
          <UiButton size="sm" variant="secondary" :disabled="Boolean(editing.revoked_at)" @click="openCreateQuota">
            <Plus class="size-4" />
            {{ t('console.quotaAddLimit') }}
          </UiButton>
        </div>

        <UiSkeleton v-if="keyQuota.pending.value" :rows="3" />

        <UiAlert v-else-if="keyQuota.error.value" tone="danger" :title="t('common.loadFailed')">
          {{ keyQuota.error.value }}
          <UiButton variant="link" size="sm" @click="keyQuota.refresh()">{{ t('common.retry') }}</UiButton>
        </UiAlert>
        <div v-else-if="!keyQuota.data.value.limits.length" class="rounded-control border border-dashed border-line px-4 py-6 text-center">
          <p class="text-[13px] text-muted">{{ t('console.quotaNoLimits') }}</p>
          <p class="mt-1 text-[13px] text-faint">{{ t('console.quotaNoLimitsHint') }}</p>
        </div>

        <div v-else class="space-y-3">
          <div
            v-for="limit in keyQuota.data.value.limits" :key="limit.id"
            class="rounded-control border border-line px-4 py-3"
          >
            <div class="flex items-center justify-between">
              <UiBadge tone="outline">{{ t(`console.quotaWindow${limit.window.charAt(0).toUpperCase() + limit.window.slice(1)}`) }}</UiBadge>
              <UiBadge v-if="limit.source === 'admin'" tone="outline">{{ t('console.quotaAdminManaged') }}</UiBadge>
              <div v-else-if="limit.source === 'self_service'" class="flex items-center gap-1">
                <UiButton variant="ghost" size="sm" :disabled="Boolean(editing.revoked_at)" @click="openEditQuota(limit)">{{ t('common.edit') }}</UiButton>
                <UiButton variant="danger" size="sm" :disabled="Boolean(editing.revoked_at)" @click="deleteQuota(limit.window)">{{ t('common.delete') }}</UiButton>
              </div>
            </div>
            <div class="mt-3 space-y-2 text-[13px]">
              <div v-if="limit.max_requests != null" class="flex items-center justify-between gap-3">
                <span class="text-muted">{{ t('console.quotaMaxRequests') }}</span>
                <div class="flex items-center gap-2">
                  <div class="h-1.5 w-24 rounded-full bg-sunken">
                    <div
                      class="h-full rounded-full"
                      :class="quotaProgress(quotaUsageForWindow(limit.window)?.requests ?? 0, limit.max_requests) >= 100 ? 'bg-danger' : 'bg-clay'"
                      :style="{ width: `${quotaProgress(quotaUsageForWindow(limit.window)?.requests ?? 0, limit.max_requests)}%` }"
                    />
                  </div>
                  <span class="numeric text-ink">{{ formatNumber(quotaUsageForWindow(limit.window)?.requests ?? 0) }} / {{ formatNumber(limit.max_requests) }}</span>
                </div>
              </div>
              <div v-if="limit.max_tokens != null" class="flex items-center justify-between gap-3">
                <span class="text-muted">{{ t('console.quotaMaxTokens') }}</span>
                <div class="flex items-center gap-2">
                  <div class="h-1.5 w-24 rounded-full bg-sunken">
                    <div
                      class="h-full rounded-full"
                      :class="quotaProgress(quotaUsageForWindow(limit.window)?.tokens ?? 0, limit.max_tokens) >= 100 ? 'bg-danger' : 'bg-clay'"
                      :style="{ width: `${quotaProgress(quotaUsageForWindow(limit.window)?.tokens ?? 0, limit.max_tokens)}%` }"
                    />
                  </div>
                  <span class="numeric text-ink">{{ formatCompact(quotaUsageForWindow(limit.window)?.tokens ?? 0) }} / {{ formatCompact(limit.max_tokens) }}</span>
                </div>
              </div>
              <div v-if="limit.max_cost != null" class="flex items-center justify-between gap-3">
                <span class="text-muted">{{ t('console.quotaMaxCost') }}</span>
                <div class="flex items-center gap-2">
                  <div class="h-1.5 w-24 rounded-full bg-sunken">
                    <div
                      class="h-full rounded-full"
                      :class="quotaProgress(quotaUsageForWindow(limit.window)?.cost ?? 0, limit.max_cost) >= 100 ? 'bg-danger' : 'bg-clay'"
                      :style="{ width: `${quotaProgress(quotaUsageForWindow(limit.window)?.cost ?? 0, limit.max_cost)}%` }"
                    />
                  </div>
                  <span class="numeric text-ink">{{ formatMoney(quotaUsageForWindow(limit.window)?.cost ?? 0, 4) }} / {{ formatMoney(limit.max_cost, 2) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="formOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="submitForm">
          {{ editing ? t('common.save') : t('common.create') }}
        </UiButton>
      </template>
    </UiSlidePanel>

    <UiDialog v-model:open="secretOpen" size="sm" :title="t('console.keyCreatedTitle')">
      <div class="space-y-3">
        <UiAlert tone="warn">{{ t('console.keyCreatedWarning') }}</UiAlert>

        <UiField :label="t('console.keySecret')">
          <div class="flex items-center gap-2">
            <code class="min-w-0 flex-1 truncate rounded-control bg-sunken px-3 py-2 font-mono text-[13px] text-ink">
              {{ secret }}
            </code>
            <ConsoleUserCopyButton :value="secret" :success-message="t('console.keySecretCopied')" />
          </div>
        </UiField>
      </div>

      <template #footer>
        <UiButton @click="secretOpen = false">{{ t('console.keyCreatedDone') }}</UiButton>
      </template>
    </UiDialog>

    <UiDialog v-model:open="revealOpen" size="sm" :title="t('console.revealKeyTitle')">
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
        <UiButton variant="secondary" @click="revealOpen = false">{{ t('common.close') }}</UiButton>
        <UiButton v-if="revealError" :loading="busy" @click="loadRevealedSecret">
          {{ t('common.retry') }}
        </UiButton>
      </template>
    </UiDialog>

    <UiDialog
      v-model:open="revokeOpen"
      size="sm"
      :title="t('console.revokeKeyTitle')"
      :description="revoking?.name"
    >
      <p class="text-[13px] text-muted">{{ t('console.revokeKeyBody') }}</p>

      <template #footer>
        <UiButton variant="secondary" @click="revokeOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton variant="danger" :loading="busy" @click="confirmRevoke">{{ t('console.revokeKey') }}</UiButton>
      </template>
    </UiDialog>

    <UiDialog
      v-model:open="opencodeOpen"
      size="lg"
      :title="t('console.opencodeConfigTitle')"
      :description="opencodeKey?.name"
    >
      <div class="space-y-4">
        <UiAlert tone="warn">{{ t('console.opencodeConfigWarning') }}</UiAlert>

        <div class="grid gap-4 sm:grid-cols-2">
          <UiField :label="t('console.opencodeConfigFormat')">
            <UiSelect
              v-model="opencodeFormat"
              :options="[
                { value: 'opencode', label: 'OpenCode' },
                { value: 'codex', label: 'CodeX' },
              ]"
            />
          </UiField>

          <UiField :label="t('console.opencodeThinking')" :hint="t('console.opencodeThinkingHint')">
            <UiSelect
              v-model="opencodeThinking"
              :options="[
                { value: 'none', label: t('console.opencodeThinkingNone') },
                { value: 'low', label: t('console.opencodeThinkingLow') },
                { value: 'medium', label: t('console.opencodeThinkingMedium') },
                { value: 'high', label: t('console.opencodeThinkingHigh') },
              ]"
            />
          </UiField>
        </div>

        <div v-if="opencodeError" class="rounded-control border border-line px-4 py-3">
          <p class="text-[13px] text-danger">{{ opencodeError }}</p>
        </div>

        <div v-if="opencodeConfig" class="rounded-control border border-line">
          <div class="flex items-center justify-between gap-2 border-b border-line bg-sunken px-3 py-2">
            <code class="text-2xs text-muted">{{ opencodeFormat === 'codex' ? 'config.toml' : 'opencode.json' }}</code>
            <ConsoleUserCopyButton
              :value="opencodeConfig"
              :success-message="t('console.opencodeConfigCopied')"
              size="icon"
            />
          </div>
          <pre class="max-h-[55vh] overflow-auto px-4 py-3 font-mono text-[12.5px] leading-relaxed text-ink"><code>{{ opencodeConfig }}</code></pre>
        </div>

        <p class="text-[13px] text-muted">{{ opencodeFormat === 'codex' ? t('console.codexConfigHint') : t('console.opencodeConfigHint') }}</p>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="opencodeOpen = false">{{ t('common.close') }}</UiButton>
        <UiButton v-if="opencodeError" :loading="busy" @click="loadOpenCodeConfig">
          {{ t('common.retry') }}
        </UiButton>
      </template>
    </UiDialog>

    <UiSlidePanel
      v-model:open="quotaPanelOpen"
      size="sm"
      :title="editingQuotaWindow ? t('console.quotaEditLimit') : t('console.quotaAddLimit')"
    >
      <div class="space-y-4">
        <UiAlert v-if="quotaFormError" tone="danger">{{ quotaFormError }}</UiAlert>

        <UiField :label="t('console.quotaWindow')" required>
          <UiSelect
            v-model="quotaForm.window"
            :options="QUOTA_WINDOWS"
            :disabled="!!editingQuotaWindow"
          />
        </UiField>

        <UiField :label="t('console.quotaMaxRequests')" :hint="t('console.quotaMaxRequestsHint')">
          <UiInput v-model="quotaForm.maxRequests" type="number" mono :placeholder="t('console.quotaUnlimited')" />
        </UiField>

        <UiField :label="t('console.quotaMaxTokens')" :hint="t('console.quotaMaxTokensHint')">
          <UiInput v-model="quotaForm.maxTokens" type="number" mono :placeholder="t('console.quotaUnlimited')" />
        </UiField>

        <UiField :label="t('console.quotaMaxCost')" :hint="t('console.quotaMaxCostHint')">
          <UiInput v-model="quotaForm.maxCost" type="number" mono :placeholder="t('console.quotaUnlimited')" />
        </UiField>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="quotaPanelOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="saveQuota">{{ t('common.save') }}</UiButton>
      </template>
    </UiSlidePanel>
  </div>
</template>
