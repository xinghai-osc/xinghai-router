<script setup lang="ts">
import { formatNumber } from '~/src/format'
import {
  effectivePrice, formatContextWindow, formatLatency, formatSquarePrice, formatSuccessRate,
  getDisplayGroup, modelDetailRoute, modelPerformance, squareModelKey, type PriceKind, type SquareModel, type TokenUnit,
} from '~/src/marketplace'

const props = defineProps<{ models: SquareModel[]; group: string; unit: TokenUnit }>()
const { t } = useI18n()
const rows = [
  'sqColVendor', 'sqColGroup', 'sqColInput', 'sqColOutput', 'sqColCache', 'sqCardContext', 'sqCardInputType',
  'sqCardOutputType', 'sqCardAvailability', 'sqCardRequests', 'sqCardLatency', 'sqCardFirstToken',
]
const columns = computed(() => props.models.map((model) => {
  const group = getDisplayGroup(model, props.group)
  const perf = modelPerformance(model)
  const price = (kind: PriceKind) => formatSquarePrice(effectivePrice(model, kind, props.group), props.unit, model.currency)
  const missing = t('site.sqUnavailable')
  return {
    model,
    values: [
      model.vendor_name, group?.display_name || group?.name || missing,
      price('input'), price('output'), price('cache'), formatContextWindow(model.context_window),
      model.input_modalities?.join(', ') || missing, model.output_modalities?.join(', ') || missing,
      perf.success_rate == null ? missing : formatSuccessRate(perf.success_rate),
      perf.requests == null ? missing : formatNumber(perf.requests),
      perf.avg_latency_ms == null ? missing : formatLatency(perf.avg_latency_ms),
      perf.avg_first_token_ms == null ? missing : formatLatency(perf.avg_first_token_ms),
    ],
  }
}))
</script>

<template>
  <UiTable dense>
    <thead>
      <tr>
        <th scope="col">{{ t('site.sqColModel') }}</th>
        <th v-for="column in columns" :key="squareModelKey(column.model)" scope="col">
          <NuxtLink :to="modelDetailRoute(column.model, unit, group)" class="block min-w-28 max-w-48 font-mono whitespace-normal text-ink wrap-anywhere hover:text-clay">{{ column.model.model }}</NuxtLink>
        </th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="(row, index) in rows" :key="row">
        <th scope="row" class="sticky left-0 bg-surface text-left">{{ t(`site.${row}`) }}</th>
        <td v-for="column in columns" :key="squareModelKey(column.model)" class="text-[13px] tabular-nums">{{ column.values[index] }}</td>
      </tr>
    </tbody>
  </UiTable>
</template>
