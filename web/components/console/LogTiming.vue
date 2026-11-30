<script setup lang="ts">
import type { RequestLog } from '~/src/api'

const props = defineProps<{ log: Pick<RequestLog, 'first_token_ms' | 'duration_ms' | 'completion_tokens'> }>()
const { t } = useI18n()

function validMeasurement(value: number | null): value is number {
  return value != null && Number.isFinite(value) && value >= 0
}

function formatDuration(ms: number | null): string {
  if (!validMeasurement(ms)) return t('admin.logTimingUnavailable')
  if (ms < 1000) return t('admin.logTimingMs', { value: Math.round(ms) })
  if (ms < 60_000) return t('admin.logTimingSeconds', { value: (ms / 1000).toFixed(2) })
  const seconds = Math.floor(ms / 1000)
  return t('admin.logTimingMinutes', { minutes: Math.floor(seconds / 60), seconds: seconds % 60 })
}

function timingColor(ms: number | null) {
  if (!validMeasurement(ms)) return 'text-faint'
  return ms >= 60_000 ? 'text-warn' : 'text-success'
}

const outputRate = computed(() => {
  const { first_token_ms: first, duration_ms: total, completion_tokens: tokens } = props.log
  if (!validMeasurement(first) || !validMeasurement(total) || !validMeasurement(tokens) || total <= first) {
    return t('admin.logTimingUnavailable')
  }
  return t('admin.logTimingRate', { value: (tokens * 1000 / (total - first)).toFixed(1) })
})
</script>

<template>
  <div class="flex items-stretch gap-2 whitespace-nowrap text-xs leading-4">
    <span aria-hidden="true" class="flex w-1 shrink-0 flex-col overflow-hidden rounded-full">
      <span class="flex-1 bg-current" :class="timingColor(log.first_token_ms)" />
      <span class="flex-1 bg-current" :class="timingColor(log.duration_ms)" />
    </span>
    <dl class="grid grid-cols-[auto_auto] gap-x-2 gap-y-0.5">
      <dt class="text-muted">{{ t('admin.logFirstToken') }}</dt>
      <dd class="numeric" :class="timingColor(log.first_token_ms)">{{ formatDuration(log.first_token_ms) }}</dd>
      <dt class="text-muted">{{ t('admin.duration') }}</dt>
      <dd class="numeric" :class="timingColor(log.duration_ms)">{{ formatDuration(log.duration_ms) }}</dd>
      <dt class="text-muted">{{ t('admin.logOutputTps') }}</dt>
      <dd class="numeric">{{ outputRate }}</dd>
    </dl>
  </div>
</template>
