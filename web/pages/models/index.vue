<script setup lang="ts">
import { useEventListener } from '@vueuse/core'
import { GitCompareArrows, Search, SearchX, SlidersHorizontal, X } from 'lucide-vue-next'
import {
  extractVendors, filterAndSort, FILTER_ALL, modelDetailRoute, PAGE_SIZE, squareModelKey,
  type ContextBucket, type Modality, type SortOption, type SquareModel, type TokenUnit, type ViewMode,
} from '~/src/marketplace'

const { t, locale } = useI18n()
const { settings } = useSiteSettings()
const { models, groups, loaded, error, loadCatalog } = useCatalog()
const route = useRoute()
const router = useRouter()

usePageSeo({
  title: () => `${t('site.sqMetaTitle')} · ${settings.value.name}`,
  description: () => t('site.sqMetaDescription'),
})

const search = ref('')
const vendor = ref(FILTER_ALL)
const group = ref(FILTER_ALL)
const inputModalities = ref<Modality[]>([])
const outputModalities = ref<Modality[]>([])
const contextBuckets = ref<ContextBucket[]>([])
const sortBy = ref<SortOption>('name')
const view = ref<ViewMode>('card')
const unit = ref<TokenUnit>('M')
const compareMode = ref(false)
const comparedKeys = ref<string[]>([])
const compareOpen = ref(false)
const filtersOpen = ref(false)
const { toast } = useToast()
const page = ref(1)

const searchShell = ref<HTMLElement | null>(null)
const resultsAnchor = ref<HTMLElement | null>(null)
const hydrated = ref(false)
const applyingQuery = ref(false)
const pageReady = ref(false)

const VIEW_PREF_KEY = 'xinghai.marketplace.view'
const UNIT_PREF_KEY = 'xinghai.marketplace.unit'

const vendors = computed(() => extractVendors(models.value))
const comparedModels = computed(() => comparedKeys.value.flatMap(key => models.value.filter(model => squareModelKey(model) === key)))
const filterCount = computed(() => Number(vendor.value !== FILTER_ALL) + Number(group.value !== FILTER_ALL)
  + inputModalities.value.length + outputModalities.value.length + contextBuckets.value.length)

const filtered = computed(() => filterAndSort(models.value, {
  search: search.value,
  vendor: vendor.value,
  group: group.value,
  sortBy: sortBy.value,
  inputModalities: inputModalities.value,
  outputModalities: outputModalities.value,
  contextBuckets: contextBuckets.value,
}))

const filtersActive = computed(() => Boolean(search.value.trim()) || filterCount.value > 0)
const metadataAvailability = computed(() => ({
  input: models.value.some(model => model.input_modalities?.length),
  output: models.value.some(model => model.output_modalities?.length),
  context: models.value.some(model => model.context_window != null),
}))
const featuredModel = computed(() => {
  if (filtersActive.value || !settings.value.featured_enabled || page.value !== 1 || compareMode.value || view.value !== 'card') return
  const configured = settings.value.featured_model.trim()
  return models.value.find(model => model.model === configured) ?? models.value[0]
})
const totalPages = computed(() => Math.max(1, Math.ceil(filtered.value.length / PAGE_SIZE)))
const paged = computed(() => filtered.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE))

const featuredCopy = computed(() => {
  const fallback = {
    badge: t('site.sqPromoBadge'),
    title: t('site.sqPromoTitle'),
    body: t('site.sqPromoBody', { model: featuredModel.value?.model ?? '' }),
    cta: t('site.sqPromoCta'),
  }
  const configured = settings.value.featured_copy?.[locale.value]
  const simplified = settings.value.featured_copy?.zh
  return {
    badge: configured?.badge || simplified?.badge || fallback.badge,
    title: configured?.title || simplified?.title || fallback.title,
    body: configured?.body || simplified?.body || fallback.body,
    cta: configured?.cta || simplified?.cta || fallback.cta,
  }
})
const unitHint = computed(() => unit.value === 'K' ? t('site.sqUnitHintThousand') : t('site.sqUnitHintMillion'))

function queryValue(key: string) {
  const value = route.query[key]
  return Array.isArray(value) ? value[0] ?? '' : value ?? ''
}

function validEnum<T extends string>(value: string, values: readonly T[], fallback: T): T {
  return (values as readonly string[]).includes(value) ? value as T : fallback
}

function readPage(value: string) {
  const parsed = Number.parseInt(value, 10)
  return Number.isFinite(parsed) && parsed > 0 ? parsed : 1
}

function readList<T extends string>(value: string, allowed: readonly T[]): T[] {
  return [...new Set(value.split(',').map(item => item.trim()).filter(item => allowed.includes(item as T)))] as T[]
}

function applyQuery() {
  applyingQuery.value = true
  search.value = queryValue('q')
  vendor.value = queryValue('vendor') || FILTER_ALL
  group.value = queryValue('group') || FILTER_ALL
  inputModalities.value = readList(queryValue('input'), ['text', 'image', 'audio', 'video', 'file'] as const)
  outputModalities.value = readList(queryValue('output'), ['text', 'image', 'audio', 'video', 'file'] as const)
  contextBuckets.value = readList(queryValue('context'), ['64k', '128k', '256k', '1m', '1m-plus'] as const)
  sortBy.value = validEnum(queryValue('sort'), ['name', 'price-low', 'price-high'] as const, 'name')
  view.value = validEnum(queryValue('view'), ['card', 'table'] as const, view.value)
  unit.value = validEnum(queryValue('unit'), ['M', 'K'] as const, unit.value)
  page.value = readPage(queryValue('page'))
  nextTick(() => { applyingQuery.value = false })
}

function syncQuery() {
  if (!hydrated.value || applyingQuery.value) return
  const query: Record<string, string> = {}
  if (search.value.trim()) query.q = search.value.trim()
  if (vendor.value !== FILTER_ALL) query.vendor = vendor.value
  if (group.value !== FILTER_ALL) query.group = group.value
  if (inputModalities.value.length) query.input = inputModalities.value.join(',')
  if (outputModalities.value.length) query.output = outputModalities.value.join(',')
  if (contextBuckets.value.length) query.context = contextBuckets.value.join(',')
  if (sortBy.value !== 'name') query.sort = sortBy.value
  if (view.value !== 'card') query.view = view.value
  if (unit.value !== 'M') query.unit = unit.value
  if (page.value > 1) query.page = String(page.value)
  void router.replace({ query })
}

watch([search, vendor, group, inputModalities, outputModalities, contextBuckets, sortBy], () => {
  if (!applyingQuery.value) page.value = 1
})
watch(totalPages, (next) => { if (page.value > next) page.value = next })
watch([search, vendor, group, inputModalities, outputModalities, contextBuckets, sortBy, view, unit, page], syncQuery)
watch(() => route.query, () => {
  if (hydrated.value && !applyingQuery.value) applyQuery()
}, { deep: true })
watch(page, (next, previous) => {
  if (!pageReady.value || next === previous || !import.meta.client) return
  resultsAnchor.value?.scrollIntoView({ block: 'start' })
})
watch(models, () => {
  const visible = new Set(models.value.map(model => squareModelKey(model)))
  comparedKeys.value = comparedKeys.value.filter(key => visible.has(key))
})

watch(comparedModels, (next) => { if (next.length < 2) compareOpen.value = false })
watch(compareMode, (enabled) => {
  if (!enabled) comparedKeys.value = []
})

function resetFilters() {
  search.value = ''
  vendor.value = FILTER_ALL
  group.value = FILTER_ALL
  inputModalities.value = []
  outputModalities.value = []
  contextBuckets.value = []
}

function toggleCompare(model: SquareModel) {
  const key = squareModelKey(model)
  if (comparedKeys.value.includes(key)) {
    comparedKeys.value = comparedKeys.value.filter(item => item !== key)
    return
  }
  if (comparedKeys.value.length >= 3) {
    toast.error(t('site.sqCompareLimit'))
    return
  }
  comparedKeys.value = [...comparedKeys.value, key]
}

watch([loaded, hydrated, () => queryValue('model')], ([ready, mounted, modelName]) => {
  if (!ready || !mounted || !modelName) return
  const match = models.value.find(item => item.model === modelName && item.vendor_name === vendor.value)
    ?? models.value.find(item => item.model === modelName)
  if (match) void router.replace(modelDetailRoute(match, unit.value, group.value))
})

function readPreference(key: string) {
  try { return localStorage.getItem(key) } catch { return null }
}

onMounted(async () => {
  const storedView = readPreference(VIEW_PREF_KEY)
  const storedUnit = readPreference(UNIT_PREF_KEY)
  if (!queryValue('view') && (storedView === 'card' || storedView === 'table')) view.value = storedView
  if (!queryValue('unit') && (storedUnit === 'M' || storedUnit === 'K')) unit.value = storedUnit
  applyQuery()
  hydrated.value = true
  await loadCatalog()
  if (loaded.value) page.value = Math.min(page.value, totalPages.value)
  pageReady.value = true
})

watch([view, unit], () => {
  if (!import.meta.client) return
  try {
    localStorage.setItem(VIEW_PREF_KEY, view.value)
    localStorage.setItem(UNIT_PREF_KEY, unit.value)
  } catch { return }
})

function focusSearch() {
  searchShell.value?.querySelector('input')?.focus()
}

useEventListener('keydown', (event) => {
  const target = event.target as HTMLElement | null
  if (filtersOpen.value || compareOpen.value || event.defaultPrevented) return
  if (event.key !== '/' || event.metaKey || event.ctrlKey || event.altKey || event.shiftKey) return
  if (target?.matches('input, textarea, select, [contenteditable="true"]')) return
  event.preventDefault()
  focusSearch()
})
</script>

<template>
  <div class="shell pt-6 pb-20 md:pt-10 md:pb-24">
    <header class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between md:gap-8">
      <div>
        <h1 class="display text-3xl text-ink md:text-4xl">{{ t('site.sqTitle') }}</h1>
        <p class="mt-2 text-sm leading-6 text-muted max-sm:sr-only">{{ t('site.sqLead') }}</p>
      </div>
      <div class="flex min-w-0 items-center rounded-xl border border-line-strong bg-surface pr-1 transition-colors duration-150 ease-out focus-within:border-clay focus-within:ring-2 focus-within:ring-clay/15 md:w-2/5 md:min-w-80 md:max-w-lg">
        <div ref="searchShell" class="min-w-0 flex-1">
          <label for="sq-search" class="sr-only">{{ t('site.sqSearchPlaceholder') }}</label>
          <UiInput id="sq-search" v-model="search" class="[&>input]:h-11 [&>input]:border-0 [&>input]:bg-transparent [&>input]:pl-10 [&>input:focus]:outline-none" :placeholder="t('site.sqSearchPlaceholder')" autocomplete="off">
            <template #leading><Search class="size-4" aria-hidden="true" /></template>
            <template #trailing>
              <button v-if="search" type="button" class="-mr-2 grid size-8 place-items-center rounded-control hover:bg-sunken hover:text-ink" :aria-label="t('site.sqClearSearch')" @click="search = ''; focusSearch()">
                <X class="size-4" aria-hidden="true" />
              </button>
              <kbd v-else class="hidden rounded border border-line px-1.5 font-mono text-xs leading-5 text-muted md:block" :title="t('site.sqSearchShortcutHint')">/</kbd>
            </template>
          </UiInput>
        </div>
        <span class="mr-1 h-5 w-px bg-line-strong" aria-hidden="true" />
        <UiButton variant="ghost" size="sm" class="min-h-9 px-2.5" :class="filterCount && 'bg-clay-soft text-clay'" :aria-label="t('site.sqFilterTitle')" aria-haspopup="dialog" @click="filtersOpen = true">
          <SlidersHorizontal class="size-4" aria-hidden="true" />
          <span class="max-[360px]:sr-only">{{ t('common.filter') }}</span>
          <span v-if="filterCount" class="numeric text-clay">{{ filterCount }}</span>
        </UiButton>
      </div>
    </header>

    <MarketplaceVendorChips v-if="vendors.length" v-model="vendor" :vendors="vendors" class="mt-3 md:mt-5" />
    <MarketplaceFilterSidebar
      v-model:open="filtersOpen"
      v-model:vendor="vendor"
      v-model:group="group"
      v-model:input-modalities="inputModalities"
      v-model:output-modalities="outputModalities"
      v-model:context-buckets="contextBuckets"
      :vendors="vendors"
      :groups="groups"
      :metadata-availability="metadataAvailability"
      :result-count="filtered.length"
    />

    <MarketplacePromoBanner v-if="featuredModel" class="mt-4 sm:mt-5" :model="featuredModel" :copy="featuredCopy" :unit="unit" />

    <div ref="resultsAnchor" class="mt-4 flex scroll-mt-4 flex-wrap items-center justify-between gap-x-3 gap-y-1 md:mt-6">
      <div class="flex items-center gap-2.5">
        <h2 aria-live="polite" class="flex items-center gap-2 text-base font-semibold tracking-tight text-ink md:text-lg">
          <span class="hidden sm:inline">{{ t('site.sqResultsTitle') }}</span>
          <span v-if="loaded && !error" class="numeric hidden rounded-md bg-sunken px-2 py-0.5 text-xs font-medium text-muted sm:inline">{{ filtered.length }}</span>
          <span class="sm:hidden">{{ loaded && !error ? t('site.sqResultCount', { count: filtered.length }) : t('site.sqResultsTitle') }}</span>
        </h2>
        <UiButton v-if="filtersActive" variant="link" size="sm" class="px-0" @click="resetFilters">{{ t('site.sqReset') }}</UiButton>
      </div>
      <MarketplaceToolbar
        v-model:sort-by="sortBy"
        v-model:view="view"
        v-model:unit="unit"
        v-model:compare-mode="compareMode"
      />
    </div>

    <div v-if="compareMode" class="sticky top-20 z-10 mt-3 flex flex-wrap items-center gap-2 rounded-card border border-clay/40 bg-surface p-3 motion-safe:animate-pop" role="region" :aria-label="t('site.sqCompareTitle')">
      <span aria-live="polite" class="text-xs font-medium text-muted">{{ comparedModels.length ? t('site.sqCompareSelected', { count: comparedModels.length }) : t('site.sqCompareHint') }}</span>
      <button
        v-for="model in comparedModels"
        :key="squareModelKey(model)"
        type="button"
        class="inline-flex min-h-8 max-w-40 items-center gap-1 rounded-control bg-clay-soft px-2 text-xs text-clay hover:text-ink motion-safe:animate-pop"
        :aria-label="t('site.sqCompareRemove', { model: model.model })"
        @click="toggleCompare(model)"
      >
        <span class="truncate">{{ model.model }}</span><X class="size-3 shrink-0" aria-hidden="true" />
      </button>
      <UiButton class="ml-auto" size="sm" :disabled="comparedModels.length < 2" @click="compareOpen = true">
        <GitCompareArrows class="size-4" aria-hidden="true" />{{ t('site.sqCompareNow') }}
      </UiButton>
      <UiButton variant="ghost" size="icon" :aria-label="t('site.sqCompareExit')" @click="compareMode = false"><X class="size-4" aria-hidden="true" /></UiButton>
    </div>

    <UiAlert v-if="error" tone="danger" :title="t('site.sqErrorTitle')" class="mt-5">
      {{ error }}
      <UiButton variant="link" size="sm" class="ml-1 h-auto p-0" @click="loadCatalog(true)">{{ t('common.retry') }}</UiButton>
    </UiAlert>
    <div v-else-if="!loaded" class="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3" role="status" :aria-label="t('site.dataLoading')">
      <div v-for="index in 6" :key="index" class="min-h-48 rounded-card border border-line bg-surface p-card">
        <UiSkeleton :rows="5" />
      </div>
    </div>
    <UiEmptyState
      v-else-if="!models.length"
      class="mt-5 rounded-card border border-line bg-surface"
      :title="t('site.sqCatalogEmptyTitle')"
      :description="t('site.sqCatalogEmptyBody')"
    />
    <UiEmptyState
      v-else-if="!filtered.length"
      class="mt-5 rounded-card border border-line bg-surface"
      :icon="SearchX"
      :title="t('site.sqEmptyTitle')"
      :description="t('site.sqEmptyBody')"
    >
      <UiButton variant="secondary" size="sm" @click="resetFilters">{{ t('site.sqReset') }}</UiButton>
    </UiEmptyState>
    <template v-else>
      <div v-if="view === 'card'" class="stagger-in mt-3 grid gap-3 sm:grid-cols-2 sm:gap-4 lg:grid-cols-3 lg:gap-5">
        <MarketplaceModelCard
          v-for="model in paged"
          :key="squareModelKey(model)"
          :model="model"
          :group="group"
          :unit="unit"
          :compare-mode="compareMode"
          :compared="comparedKeys.includes(squareModelKey(model))"
          @toggle-compare="toggleCompare"
        />
      </div>
      <MarketplaceModelTable
        v-else
        class="mt-4 motion-safe:animate-fade"
        :models="paged"
        :group="group"
        :unit="unit"
        :compare-mode="compareMode"
        :compared-keys="comparedKeys"
        @toggle-compare="toggleCompare"
      />
      <MarketplacePagination v-model="page" class="mt-8" :total-pages="totalPages" :total="filtered.length" />
    </template>

    <UiDialog v-model:open="compareOpen" :title="t('site.sqCompareTitle')" :description="unitHint" size="lg">
      <MarketplaceComparison :models="comparedModels" :group="group" :unit="unit" />
    </UiDialog>
  </div>
</template>
