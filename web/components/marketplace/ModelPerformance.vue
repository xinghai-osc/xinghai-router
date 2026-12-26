<script setup lang="ts">
import { ArrowUpRight, ChartSpline } from 'lucide-vue-next'
import { ApiError, endpoints, type ModelPerformance } from '~/src/api'
import { formatNumber } from '~/src/format'
import { formatLatency, formatRequestRate, formatSuccessRate, type SquareModel } from '~/src/marketplace'

const props = defineProps<{ model: SquareModel }>()
const { t } = useI18n()
const { data, pending, error, refresh } = useResource<ModelPerformance | null>(async () => {
  try {
    return await endpoints.getModelPerformance(props.model.model)
  } catch (cause) {
    if (cause instanceof ApiError && cause.status === 404) return null
    throw cause
  }
}, null)

const metrics = computed(() => {
  const perf = props.model.performance
  if (!perf) return []
  return [
    { label: 'site.sqCardRequests', value: perf.requests == null ? null : formatNumber(perf.requests) },
    { label: 'site.sqCardAvailability', value: perf.success_rate == null ? null : formatSuccessRate(perf.success_rate) },
    { label: 'site.sqCardLatency', value: perf.avg_latency_ms == null ? null : formatLatency(perf.avg_latency_ms) },
    { label: 'site.sqCardFirstToken', value: perf.avg_first_token_ms == null ? null : formatLatency(perf.avg_first_token_ms) },
  ]
})
</script>

<template>
  <section class="min-w-0 space-y-4">
    <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
      <h2 class="flex items-center gap-2 text-lg font-semibold tracking-tight text-ink"><ChartSpline class="size-[18px] text-clay" aria-hidden="true" />{{ t('site.sqDetailPerfTitle') }}</h2>
      <span class="text-xs text-muted">{{ t('site.sqDetailPerfWindow', { hours: data?.window_hours ?? 24 }) }}</span>
      <NuxtLink :to="{ path: '/performance', query: { model: model.model } }" class="ml-auto inline-flex min-h-9 items-center gap-1 text-[13px] text-clay hover:underline">
        {{ t('site.sqAllPerformance') }}<ArrowUpRight class="size-3.5" aria-hidden="true" />
      </NuxtLink>
    </div>
    <dl v-if="metrics.length" class="grid grid-cols-2 gap-4 sm:grid-cols-4">
      <div v-for="metric in metrics" :key="metric.label">
        <dt class="text-xs text-muted">{{ t(metric.label) }}</dt>
        <dd class="numeric mt-1 text-xl font-medium tracking-tight text-ink wrap-anywhere">{{ metric.value ?? t('site.sqUnavailable') }}</dd>
      </div>
    </dl>
    <UiAlert v-if="error" tone="danger" :title="t('site.sqDetailPerfErrorTitle')">
      {{ error }} <UiButton variant="link" size="sm" @click="refresh">{{ t('common.retry') }}</UiButton>
    </UiAlert>
    <UiSkeleton v-else-if="pending" :rows="6" />
    <UiEmptyState
      v-else-if="!data?.groups?.length"
      class="rounded-card border border-line bg-surface"
      :title="t('site.sqDetailPerfEmptyTitle')"
      :description="t('site.sqDetailPerfEmptyBody')"
    />
    <template v-else>
      <MarketplacePerformanceChart :performance="data" />
      <UiTable dense>
        <thead>
          <tr>
            <th>{{ t('site.sqColGroup') }}</th>
            <th class="num">{{ t('site.sqDetailPerfRequests') }}</th>
            <th class="num">{{ t('site.sqDetailPerfRate') }}</th>
            <th class="num">{{ t('site.sqDetailPerfLatency') }}</th>
            <th class="num">{{ t('site.sqDetailPerfFirstToken') }}</th>
            <th class="num">{{ t('site.sqDetailPerfSuccess') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in data.groups" :key="row.group_id">
            <td class="whitespace-nowrap text-[13px]">{{ row.group_name }}</td>
            <td class="num">{{ formatNumber(row.requests) }}</td>
            <td class="num">{{ formatRequestRate(row.tps) }}</td>
            <td class="num">{{ formatLatency(row.avg_latency_ms) }}</td>
            <td class="num">{{ row.avg_first_token_ms == null ? t('site.sqUnavailable') : formatLatency(row.avg_first_token_ms) }}</td>
            <td class="num">{{ formatSuccessRate(row.success_rate) }}</td>
          </tr>
        </tbody>
      </UiTable>
    </template>
  </section>
</template>
