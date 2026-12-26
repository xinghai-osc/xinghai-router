<script setup lang="ts">
import { formatCompact, formatNumber } from '~/src/format'
import type { UsageDay } from './-usage'

const props = defineProps<{ points: UsageDay[] }>()
const { t, locale } = useI18n()
const peak = computed(() => Math.max(1, ...props.points.map(point => point.total)))
const dateFormat = computed(() => new Intl.DateTimeFormat(locale.value, { month: 'numeric', day: 'numeric' }))
const axis = computed(() => [0, Math.floor((props.points.length - 1) / 2), props.points.length - 1])
const dayLabel = (point: UsageDay) => t('console.overviewChartDay', {
  date: point.day, input: formatNumber(point.input), output: formatNumber(point.output), total: formatNumber(point.total),
})
</script>

<template>
  <figure class="min-w-0">
    <figcaption class="mb-4 flex flex-wrap gap-4 text-xs text-muted">
      <span class="flex items-center gap-1.5"><i aria-hidden="true" class="size-2.5 rounded-sm bg-clay" />{{ t('console.overviewChartInput') }}</span>
      <span class="flex items-center gap-1.5"><i aria-hidden="true" class="size-2.5 rounded-sm bg-warn" />{{ t('console.overviewChartOutput') }}</span>
    </figcaption>
    <div class="flex gap-2 sm:gap-4">
      <div class="numeric flex shrink-0 flex-col justify-between text-right text-2xs leading-none text-muted" aria-hidden="true">
        <span>{{ formatCompact(peak) }}</span><span>{{ formatCompact(0) }}</span>
      </div>
      <div class="min-w-0 flex-1">
        <ol :key="points.length" class="plot flex h-32 items-end gap-1 border-y border-line sm:h-36 sm:gap-2" :aria-label="t('console.dailyTokens')">
          <li v-for="(point, index) in points" :key="point.day" class="flex h-full min-w-0 flex-1 items-end justify-center" :title="dayLabel(point)">
            <span class="sr-only">{{ dayLabel(point) }}</span>
            <div class="bar flex w-full max-w-10 flex-col justify-end overflow-hidden rounded-t-sm" :style="{ height: `${point.total / peak * 100}%`, animationDelay: `${index * 12}ms` }" aria-hidden="true">
              <span class="bg-warn" :style="{ flexGrow: point.output }" />
              <span class="bg-clay" :style="{ flexGrow: point.input }" />
            </div>
          </li>
        </ol>
      </div>
    </div>
    <div class="numeric mt-2 flex justify-between gap-1 text-2xs text-muted" aria-hidden="true">
      <span v-for="index in axis" :key="index">{{ dateFormat.format(points[index]!.date) }}</span>
    </div>
  </figure>
</template>

<style scoped>
.plot {
  background: linear-gradient(to bottom, transparent calc(50% - 0.5px), var(--line) 50%, transparent calc(50% + 0.5px));
}

@media (prefers-reduced-motion: no-preference) {
  .bar {
    transform-origin: bottom;
    animation: grow var(--motion-enter-duration) ease-out backwards;
  }
}

@keyframes grow {
  from { transform: scaleY(0); }
}
</style>
