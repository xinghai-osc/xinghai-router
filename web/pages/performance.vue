<script setup lang="ts">
import { ApiError, endpoints, type ModelPerformance, type ModelPerformanceGroup } from '~/src/api'
import { formatDateTime } from '~/src/format'
import { formatLatency, formatRequestRate, formatSuccessRate } from '~/src/marketplace'

definePageMeta({ layout: 'default' })

const { t } = useI18n()
const { settings } = useSiteSettings()
const { models, loaded, loading: catalogLoading, error: catalogError, loadCatalog } = useCatalog()
const { sessionScope } = useAccount()
const route = useRoute()
const router = useRouter()

usePageSeo({
  title: () => `${t('site.sqDetailPerfTitle')} · ${settings.value.name}`,
  description: () => t('site.sqPerformancePageDescription'),
})

const selectedModel = ref('')
const performance = ref<ModelPerformance | null>(null)
const performancePending = ref(false)
const performanceError = ref('')
let performanceRequest = 0

const modelOptions = computed(() => models.value.map(model => ({
  value: model.model,
  label: model.model,
})))
const performanceRows = computed<ModelPerformanceGroup[]>(() => performance.value?.groups ?? [])
const selectedModelData = computed(() => models.value.find(model => model.model === selectedModel.value) ?? null)

function queryModel() {
  const value = route.query.model
  return (Array.isArray(value) ? value[0] : value) ?? ''
}

function syncSelectedModel() {
  if (!loaded.value) return
  const requested = queryModel()
  const available = models.value.some(model => model.model === requested)
  const next = available ? requested : models.value[0]?.model ?? ''
  if (selectedModel.value !== next) selectedModel.value = next
}

watch([loaded, models, sessionScope], () => {
  syncSelectedModel()
}, { immediate: true })

watch(selectedModel, (model) => {
  if (!import.meta.client || !model || queryModel() === model) return
  void router.replace({ query: { ...route.query, model } })
})

watch(() => route.query.model, syncSelectedModel)

async function loadPerformance() {
  const model = selectedModel.value
  const scope = sessionScope.value
  const request = ++performanceRequest
  performance.value = null
  performanceError.value = ''
  if (!model) {
    performancePending.value = false
    return
  }
  performancePending.value = true
  try {
    const result = await endpoints.getModelPerformance(model)
    if (request === performanceRequest && scope === sessionScope.value && selectedModel.value === model) {
      performance.value = result
    }
  } catch (cause) {
    if (request !== performanceRequest || scope !== sessionScope.value || selectedModel.value !== model) return
    if (!(cause instanceof ApiError && cause.status === 404)) {
      performanceError.value = cause instanceof Error ? cause.message : t('common.loadFailed')
    }
  } finally {
    if (request === performanceRequest && scope === sessionScope.value && selectedModel.value === model) {
      performancePending.value = false
    }
  }
}

watch([selectedModel, sessionScope], () => { void loadPerformance() }, { immediate: true })

onMounted(() => { void loadCatalog() })
</script>

<template>
  <div class="shell pt-9 pb-20 md:pt-12 md:pb-24">
    <header class="max-w-3xl">
      <h1 class="display text-3xl text-ink md:text-4xl">{{ t('site.sqPerformancePageTitle') }}</h1>
      <p class="mt-2 max-w-2xl text-sm leading-6 text-muted">{{ t('site.sqPerformancePageDescription') }}</p>
    </header>

    <section class="mt-8 rounded-card border border-line bg-surface p-card">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div class="min-w-0 flex-1 sm:max-w-md">
          <label for="performance-model" class="mb-1.5 block text-2xs font-medium text-muted">{{ t('site.sqPerformanceModelLabel') }}</label>
          <UiSelect id="performance-model" v-model="selectedModel" :options="modelOptions" :disabled="catalogLoading || !modelOptions.length" />
        </div>
        <p v-if="performance" class="text-2xs text-faint">{{ t('site.sqDetailPerfWindow', { hours: performance.window_hours }) }} · {{ t('site.sqPerformanceUpdatedAt', { time: formatDateTime(performance.updated_at) }) }}</p>
      </div>
    </section>

    <UiAlert v-if="catalogError" class="mt-5" tone="danger" :title="t('site.sqPerformanceLoadError')">
      {{ catalogError }} <UiButton variant="link" size="sm" @click="loadCatalog(true)">{{ t('common.retry') }}</UiButton>
    </UiAlert>
    <UiAlert v-else-if="performanceError" class="mt-5" tone="danger" :title="t('site.sqPerformanceLoadError')">
      {{ performanceError }} <UiButton variant="link" size="sm" @click="loadPerformance">{{ t('common.retry') }}</UiButton>
    </UiAlert>

    <div v-else-if="catalogLoading || !loaded || performancePending" class="mt-5 rounded-card border border-line bg-surface p-5">
      <UiSkeleton :rows="5" />
    </div>

    <UiEmptyState
      v-else-if="!models.length"
      class="mt-5 rounded-card border border-line bg-surface"
      :title="t('site.sqPerformanceEmptyTitle')"
      :description="t('site.sqPerformanceEmptyBody')"
    />

    <UiEmptyState
      v-else-if="!performanceRows.length"
      class="mt-5 rounded-card border border-line bg-surface"
      :title="t('site.sqDetailPerfEmptyTitle')"
      :description="t('site.sqDetailPerfEmptyBody')"
    />

    <template v-else-if="performance && selectedModelData">
      <div class="mt-5 grid gap-5 lg:grid-cols-2">
        <MarketplacePerformanceChart :performance="performance" />
        <UiCard :title="t('site.sqPerformanceSummaryTitle')" :description="selectedModelData.model">
          <UiTable dense>
            <thead>
              <tr>
                <th>{{ t('site.sqColGroup') }}</th>
                <th class="num">{{ t('site.sqDetailPerfRequests') }}</th>
                <th class="num">{{ t('site.sqDetailPerfRate') }}</th>
                <th class="num">{{ t('site.sqDetailPerfLatency') }}</th>
                <th class="num">{{ t('site.sqDetailPerfSuccess') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in performanceRows" :key="row.group_id">
                <td class="whitespace-nowrap text-[13px]">{{ row.group_name }}</td>
                <td class="num text-muted">{{ row.requests }}</td>
                <td class="num">{{ formatRequestRate(row.tps) }}</td>
                <td class="num">{{ formatLatency(row.avg_latency_ms) }}</td>
                <td class="num text-muted">{{ formatSuccessRate(row.success_rate) }}</td>
              </tr>
            </tbody>
          </UiTable>
        </UiCard>
      </div>
    </template>
  </div>
</template>
