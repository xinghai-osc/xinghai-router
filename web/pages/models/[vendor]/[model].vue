<script setup lang="ts">
import { useClipboard } from '@vueuse/core'
import { ArrowDownToLine, ArrowUpFromLine, Check, ChevronRight, CodeXml, Copy, KeyRound, Link2, Scale, ScanText, SearchX, Tags } from 'lucide-vue-next'
import { formatNumber } from '~/src/format'
import { formatContextWindow, formatRatio, formatSquarePrice, groupPrice, modelDetailSlug, squareModelKey, type TokenUnit } from '~/src/marketplace'

const { t } = useI18n()
const { toast } = useToast()
const { settings } = useSiteSettings()
const { authenticated } = useAccount()
const { models, loaded, error, loadCatalog } = useCatalog()
const { copy, copied, text } = useClipboard({ copiedDuring: 1600, legacy: true })
const route = useRoute()
const router = useRouter()
const catalogue = ref('/models')
const model = computed(() => models.value.find(item => item.vendor_slug === route.params.vendor && modelDetailSlug(item) === route.params.model))
const unit = computed<TokenUnit>({
  get: () => route.query.unit === 'K' ? 'K' : 'M',
  set: value => { void router.replace({ query: { ...route.query, unit: value === 'K' ? 'K' : undefined } }) },
})
const priceColumns = { input: 'site.sqColInput', output: 'site.sqColOutput', cache: 'site.sqColCache' }
const rows = computed(() => {
  const item = model.value
  if (!item) return []
  return [...item.groups].sort((a, b) => Number(a.multiplier) - Number(b.multiplier)).map(group => ({
    id: group.id,
    name: group.display_name || group.name,
    ratio: formatRatio(group.multiplier),
    input: formatSquarePrice(groupPrice(item, 'input', group), unit.value, item.currency),
    output: formatSquarePrice(groupPrice(item, 'output', group), unit.value, item.currency),
    cache: formatSquarePrice(groupPrice(item, 'cache', group), unit.value, item.currency),
  }))
})
const supportsChat = computed(() => [model.value?.input_modalities, model.value?.output_modalities].every(modes => !modes?.length || modes.includes('text')))
const hasMedia = computed(() => [model.value?.input_modalities, model.value?.output_modalities].some(modes => modes?.some(mode => mode === 'audio' || mode === 'video')))
const keyTarget = computed(() => authenticated.value ? '/console/keys' : `/auth?mode=register&model=${encodeURIComponent(model.value?.model ?? '')}`)

usePageSeo({
  title: () => `${model.value?.model ?? route.params.model} · ${t('site.sqTitle')} · ${settings.value.name}`,
  description: () => model.value?.description || t('site.sqDetailDescription'),
  noindex: () => loaded.value && !model.value,
})

async function copyValue(value: string) {
  try { await copy(value) } catch { toast.error(t('common.actionFailed')) }
}

function copyLink() {
  void copyValue(window.location.href)
}

onMounted(() => {
  const back = router.options.history.state.back
  if (typeof back === 'string' && back.startsWith('/models?')) catalogue.value = back
  void loadCatalog()
})
</script>

<template>
  <div class="shell pt-4 pb-20 md:pt-7 md:pb-24">
    <nav class="mb-4 flex min-h-8 items-center gap-2 text-[13px] text-muted sm:mb-5" :aria-label="t('site.sqBreadcrumb')">
      <NuxtLink :to="catalogue" class="shrink-0 hover:text-clay">{{ t('site.sqTitle') }}</NuxtLink>
      <template v-if="model">
        <ChevronRight class="size-3.5 shrink-0 text-faint" aria-hidden="true" />
        <NuxtLink :to="{ path: '/models', query: { vendor: model.vendor_name } }" class="max-w-[35%] shrink-0 truncate hover:text-clay">{{ model.vendor_name }}</NuxtLink>
        <ChevronRight class="size-3.5 shrink-0 text-faint" aria-hidden="true" />
        <span aria-current="page" class="truncate text-ink">{{ model.model }}</span>
      </template>
    </nav>
    <UiAlert v-if="error" tone="danger" :title="t('site.sqErrorTitle')">
      {{ error }} <UiButton variant="link" size="sm" @click="loadCatalog(true)">{{ t('common.retry') }}</UiButton>
    </UiAlert>
    <div v-else-if="!loaded" role="status" :aria-label="t('site.dataLoading')" class="space-y-8">
      <UiSkeleton class="h-10 w-72" />
      <UiSkeleton :rows="4" />
      <div class="grid gap-8 lg:grid-cols-2"><UiSkeleton v-for="i in 2" :key="i" :rows="9" /></div>
    </div>
    <UiEmptyState v-else-if="!model" :icon="SearchX" :title="t('site.sqNotFound')" :description="t('site.sqNotFoundBody')">
      <UiButton :to="catalogue" variant="secondary">{{ t('site.sqBack') }}</UiButton>
    </UiEmptyState>

    <template v-else>
      <header class="flex flex-col items-start justify-between gap-4 md:flex-row md:gap-8">
        <div class="min-w-0 max-w-full">
          <div class="flex items-center gap-3 sm:gap-4">
            <MarketplaceModelMark :model="model" size="lg" class="bg-surface!" />
            <h1 class="display min-w-0 text-2xl text-ink sm:text-4xl">{{ model.model }}</h1>
            <UiButton size="icon" variant="ghost" class="-ml-2" :title="t('site.sqCopyModel')" :aria-label="t('site.sqCopyModel')" @click="copyValue(model.model)">
              <Check v-if="copied && text === model.model" class="size-4 text-success" /><Copy v-else class="size-4" />
            </UiButton>
          </div>
          <p v-if="model.description" class="mt-3 max-w-3xl text-sm leading-6 text-pretty text-muted wrap-anywhere sm:text-[15px] sm:leading-7">{{ model.description }}</p>
        </div>
        <div class="flex shrink-0 items-center gap-2 max-md:w-full max-md:flex-row-reverse md:pt-3">
          <UiButton variant="secondary" :title="t('site.sqCopyLink')" :aria-label="t('site.sqCopyLink')" class="px-3" @click="copyLink">
            <Check v-if="copied && text !== model.model" class="size-4 text-success" /><Link2 v-else class="size-4" />
            <span class="hidden lg:inline" aria-live="polite">{{ copied && text !== model.model ? t('common.copied') : t('site.sqCopyLink') }}</span>
          </UiButton>
          <UiButton :to="keyTarget" class="max-sm:grow"><KeyRound class="size-4" aria-hidden="true" />{{ t('site.quickstartCreateKey') }}</UiButton>
        </div>
      </header>

      <dl class="specs my-5 grid grid-cols-2 gap-px overflow-hidden rounded-card border border-line bg-line sm:my-7 md:grid-cols-4">
        <div>
          <dt><ScanText aria-hidden="true" />{{ t('site.sqCardContext') }}</dt>
          <dd class="numeric" :title="model.context_window ? formatNumber(model.context_window) : undefined">{{ formatContextWindow(model.context_window) }} <span v-if="model.context_window" class="font-sans text-xs font-normal text-muted">{{ t('site.sqTokens') }}</span></dd>
        </div>
        <div>
          <dt><ArrowDownToLine aria-hidden="true" />{{ t('site.sqCardInputType') }}</dt>
          <dd><MarketplaceModalities :values="model.input_modalities" /></dd>
        </div>
        <div>
          <dt><ArrowUpFromLine aria-hidden="true" />{{ t('site.sqCardOutputType') }}</dt>
          <dd><MarketplaceModalities :values="model.output_modalities" /></dd>
        </div>
        <div>
          <dt><Scale aria-hidden="true" />{{ t('site.sqDetailMultiplier') }}</dt>
          <dd class="numeric">{{ formatRatio(model.multiplier ?? 1) }}</dd>
        </div>
      </dl>

      <div class="grid min-w-0 items-start gap-6 sm:gap-y-8 lg:grid-cols-[minmax(0,1.25fr)_minmax(0,1fr)] lg:gap-x-8 xl:gap-x-10">
        <section class="min-w-0">
          <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
            <h2 class="flex items-center gap-2 text-lg font-semibold tracking-tight text-ink"><Tags class="size-[18px] text-clay" aria-hidden="true" />{{ t('site.sqDetailGroupsTitle') }}</h2>
            <MarketplaceUnitPicker v-model="unit" />
          </div>
          <UiEmptyState v-if="!rows.length" :title="t('site.sqDetailNoGroups')" />
          <template v-else>
            <div class="divide-y divide-line overflow-hidden rounded-card border border-line bg-surface sm:hidden">
              <div v-for="row in rows" :key="row.id" class="p-card" :class="row.id === route.query.group && 'bg-clay-soft'">
                <h3 class="flex items-center justify-between gap-3 text-sm font-medium">
                  {{ row.name }} <UiBadge tone="outline" class="numeric"><span class="sr-only">{{ t('site.sqGroupMultiplier') }}</span>{{ row.ratio }}</UiBadge>
                </h3>
                <dl class="mt-3 grid grid-cols-3 gap-2 text-xs">
                  <div v-for="(label, key) in priceColumns" :key="key">
                    <dt class="text-muted">{{ t(label) }}</dt>
                    <dd class="numeric mt-1 text-[13px] font-medium wrap-anywhere">{{ row[key] }}</dd>
                  </div>
                </dl>
              </div>
            </div>
            <UiTable class="hidden sm:block">
              <thead>
                <tr>
                  <th>{{ t('site.sqColGroup') }}</th>
                  <th class="num">{{ t('site.sqGroupMultiplier') }}</th>
                  <th v-for="(label, key) in priceColumns" :key="key" class="num">{{ t(label) }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in rows" :key="row.id" :class="row.id === route.query.group && 'bg-clay-soft'">
                  <td class="whitespace-nowrap text-[13px] font-medium">{{ row.name }}</td>
                  <td class="num"><UiBadge tone="outline" class="numeric">{{ row.ratio }}</UiBadge></td>
                  <td v-for="(_, key) in priceColumns" :key="key" class="num numeric text-[13px]" :class="key === 'cache' && 'text-muted'">{{ row[key] }}</td>
                </tr>
              </tbody>
            </UiTable>
          </template>
          <p class="mt-3 text-xs leading-5 text-muted">{{ t('site.sqDetailNote') }}</p>
          <p v-if="hasMedia" class="mt-2 text-xs leading-5 text-muted">{{ t('site.sqMediaApiHint') }}</p>
        </section>
        <aside class="min-w-0 lg:sticky lg:top-24 lg:col-start-2 lg:row-span-2 lg:row-start-1">
          <h2 class="mb-3 flex min-h-10 items-center gap-2 text-lg font-semibold tracking-tight text-ink"><CodeXml class="size-[18px] text-clay" aria-hidden="true" />{{ t('site.heroExample') }}</h2>
          <SiteCodeSample v-if="supportsChat" :model="model.model" class="[&_pre]:bg-sunken/40 [&_pre]:whitespace-pre-wrap [&_pre]:wrap-anywhere">
            <template #code="{ code }"><MarketplaceRequestCode :code="code" /></template>
          </SiteCodeSample>
          <p class="mt-3 text-[13px] leading-6 text-muted">{{ t(supportsChat ? 'site.quickstartHint' : 'site.sqNonChatHint') }}</p>
          <NuxtLink v-if="hasMedia" to="/console#media-api-help" class="mt-2 block text-[13px] text-clay hover:underline">{{ t('site.sqMediaApiHelp') }}</NuxtLink>
          <NuxtLink v-if="model.requires_data_transfer_consent" to="/console/account" class="mt-2 block text-[13px] text-clay hover:underline">{{ t('site.sqTransferConsent') }}</NuxtLink>
        </aside>
        <MarketplaceModelPerformance :key="squareModelKey(model)" :model="model" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.specs > div {
  padding: var(--space-card);
  background: var(--surface);
}
.specs dt {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: var(--muted);
  font-size: 0.8125rem;
}
.specs svg {
  width: 1rem;
  height: 1rem;
  color: var(--clay);
}
.specs dd {
  margin-top: 0.375rem;
  font-size: 1rem;
  font-weight: 550;
  line-height: 1.5;
}
</style>
