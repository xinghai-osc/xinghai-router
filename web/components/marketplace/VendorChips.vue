<script setup lang="ts">
import { useResizeObserver, useScroll } from '@vueuse/core'
import { ChevronLeft, ChevronRight, Grid2X2 } from 'lucide-vue-next'
import { FILTER_ALL } from '~/src/marketplace'

defineProps<{ vendors: { name: string; slug: string; count: number }[] }>()
const vendor = defineModel<string>({ required: true })
const { t } = useI18n()
const viewport = ref<HTMLElement>()
const items = ref<HTMLElement>()
const { arrivedState, measure } = useScroll(viewport)
useResizeObserver([items, viewport], measure)

function scroll(direction: number) {
  const el = viewport.value
  if (el) el.scrollBy({ left: direction * el.clientWidth * 0.75 })
}

function revealSelected() {
  const el = viewport.value
  const active = items.value?.querySelector<HTMLElement>('[aria-pressed="true"]')
  if (!el || !active) return
  const start = active.offsetLeft
  const end = start + active.offsetWidth
  if (start < el.scrollLeft || end > el.scrollLeft + el.clientWidth) el.scrollLeft = start - 16
}

onMounted(revealSelected)
watch(vendor, revealSelected, { flush: 'post' })
</script>

<template>
  <div class="flex items-center gap-2 border-b border-line" role="group" :aria-label="t('site.sqFilterbarLabel')">
    <div ref="viewport" class="relative min-w-0 flex-1 overflow-x-auto overscroll-x-contain [scrollbar-width:none] motion-safe:scroll-smooth">
      <div ref="items" class="flex w-max items-stretch gap-5 sm:gap-7">
        <button type="button" class="vendor" :aria-pressed="vendor === FILTER_ALL" @click="vendor = FILTER_ALL">
          <Grid2X2 class="size-4" aria-hidden="true" />{{ t('site.sqVendorChipsAll') }}
        </button>
        <button
          v-for="item in vendors"
          :key="item.name"
          type="button"
          class="vendor"
          :aria-label="t('site.sqVendorChipLabel', { name: item.name, count: item.count })"
          :aria-pressed="vendor === item.name"
          @click="vendor = item.name"
        >
          <SiteVendorMark :name="item.name" :slug="item.slug" size="sm" class="size-5! bg-transparent! text-current!" />
          {{ item.name }}
          <span class="numeric hidden text-2xs opacity-80 lg:inline">{{ item.count }}</span>
        </button>
      </div>
    </div>
    <div v-if="!arrivedState.left || !arrivedState.right" class="flex border-l border-line pl-1">
      <UiButton variant="ghost" size="icon" class="size-8" :disabled="arrivedState.left" :aria-label="t('common.scrollLeft')" @click="scroll(-1)"><ChevronLeft class="size-4" /></UiButton>
      <UiButton variant="ghost" size="icon" class="size-8" :disabled="arrivedState.right" :aria-label="t('common.scrollRight')" @click="scroll(1)"><ChevronRight class="size-4" /></UiButton>
    </div>
  </div>
</template>

<style scoped>
.vendor {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  min-height: 2.875rem;
  border-bottom: 2px solid transparent;
  color: var(--muted);
  font-size: 0.875rem;
  font-weight: 500;
  outline-offset: -2px;
  transition: color 150ms ease-out, border-color 150ms ease-out;
}
.vendor:hover { color: var(--ink); }
.vendor[aria-pressed='true'] {
  border-color: var(--clay);
  color: var(--clay);
}
</style>
