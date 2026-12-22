<script setup lang="ts">
import { useResizeObserver, useScroll } from '@vueuse/core'
import { ChevronLeft, ChevronRight, MoveHorizontal } from 'lucide-vue-next'

defineProps<{ dense?: boolean }>()

const { t } = useI18n()
const viewport = ref<HTMLDivElement>()
const table = ref<HTMLTableElement>()
const hintId = useId()
const { arrivedState, measure } = useScroll(viewport)
const overflow = ref(false)

useResizeObserver([viewport, table], () => {
  const el = viewport.value
  overflow.value = Boolean(el && el.scrollWidth > el.clientWidth + 1)
  measure()
})

function scrollColumns(direction: number) {
  const el = viewport.value
  if (el) el.scrollBy({ left: direction * el.clientWidth * 0.8 })
}
</script>

<template>
  <div class="ui-table ui-shadcn-table min-w-0 overflow-hidden rounded-card border border-line bg-surface" :class="dense && 'is-dense'">
    <div v-if="overflow" class="flex items-center gap-1 border-b border-line px-2 py-1 text-xs text-muted">
      <MoveHorizontal class="mx-1 size-4 shrink-0" aria-hidden="true" />
      <span :id="hintId" class="mr-auto">{{ t('common.scrollTable') }}</span>
      <UiButton variant="ghost" size="icon" class="size-8" :aria-label="t('common.scrollLeft')" :disabled="arrivedState.left" @click="scrollColumns(-1)">
        <ChevronLeft class="size-4" aria-hidden="true" />
      </UiButton>
      <UiButton variant="ghost" size="icon" class="size-8" :aria-label="t('common.scrollRight')" :disabled="arrivedState.right" @click="scrollColumns(1)">
        <ChevronRight class="size-4" aria-hidden="true" />
      </UiButton>
    </div>
    <div
      ref="viewport"
      class="overflow-x-auto overscroll-x-contain focus-visible:-outline-offset-2 motion-safe:scroll-smooth"
      :tabindex="overflow ? 0 : undefined"
      :role="overflow ? 'region' : undefined"
      :aria-labelledby="overflow ? hintId : undefined"
    >
      <table ref="table" class="w-full border-collapse text-left text-sm leading-6">
        <slot />
      </table>
    </div>
  </div>
</template>

<style scoped>
.ui-table {
  --cell-x: clamp(0.75rem, 1.25vw, 1.25rem);
  --cell-y: 0.8125rem;
}

.ui-table.is-dense {
  --cell-x: 0.75rem;
  --cell-y: 0.5rem;
}

.ui-table :deep(thead) {
  background-color: color-mix(in srgb, var(--sunken) 65%, var(--surface));
}

.ui-table :deep(th) {
  padding: min(var(--cell-y), 0.6875rem) var(--cell-x);
  font-size: 0.75rem;
  font-weight: 600;
  line-height: 1.5;
  color: var(--muted);
  white-space: nowrap;
}

.ui-table :deep(td) {
  padding: var(--cell-y) var(--cell-x);
  vertical-align: middle;
}

.ui-table :deep(tbody tr) {
  border-top: 1px solid var(--line);
  transition: background-color var(--motion-duration) ease-out;
}

.ui-table :deep(tbody tr:hover),
.ui-table :deep(tbody tr:focus-within) {
  background-color: color-mix(in srgb, var(--sunken) 55%, transparent);
}

.ui-table :deep(.num) {
  font-variant-numeric: tabular-nums;
  text-align: right;
  white-space: nowrap;
}

.ui-table :deep(tfoot) {
  border-top: 1px solid var(--line);
  background-color: var(--sunken);
  font-weight: 500;
}
</style>
