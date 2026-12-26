<script setup lang="ts">
import { ArrowDownUp, Check, GitCompareArrows, LayoutGrid, Rows3 } from 'lucide-vue-next'
import type { SortOption, TokenUnit, ViewMode } from '~/src/marketplace'

const sortBy = defineModel<SortOption>('sortBy', { required: true })
const view = defineModel<ViewMode>('view', { required: true })
const unit = defineModel<TokenUnit>('unit', { required: true })
const compareMode = defineModel<boolean>('compareMode', { required: true })
const { t } = useI18n()

const sorts: Record<SortOption, string> = {
  'name': 'site.sqSortName', 'price-low': 'site.sqSortPriceLow', 'price-high': 'site.sqSortPriceHigh',
}
const views = [
  { value: 'card', label: 'site.sqViewCard', icon: LayoutGrid },
  { value: 'table', label: 'site.sqViewTable', icon: Rows3 },
] as const
</script>

<template>
  <div class="flex min-w-0 items-center gap-0.5 text-muted sm:gap-2">
    <button
      type="button"
      class="inline-flex min-h-10 min-w-9 items-center justify-center gap-2 rounded-control px-2 text-[13px] hover:bg-sunken hover:text-ink aria-pressed:bg-clay-soft aria-pressed:text-clay"
      :aria-pressed="compareMode"
      :aria-label="t(compareMode ? 'site.sqCompareExit' : 'site.sqCompare')"
      :title="t('site.sqCompareHint')"
      @click="compareMode = !compareMode"
    >
      <GitCompareArrows class="size-4" aria-hidden="true" /><span class="hidden sm:inline">{{ t('site.sqCompare') }}</span>
    </button>
    <UiDropdownMenu>
      <template #trigger>
        <button
          type="button"
          class="inline-flex min-h-10 min-w-9 items-center justify-center gap-2 rounded-control px-2 text-[13px] hover:bg-sunken hover:text-ink"
          :class="sortBy !== 'name' && 'text-clay'"
          :aria-label="t('site.sqSortLabel')"
          :title="t(sorts[sortBy])"
        >
          <ArrowDownUp class="size-4" aria-hidden="true" /><span class="hidden sm:inline">{{ t(sorts[sortBy]) }}</span>
        </button>
      </template>
      <UiDropdownItem v-for="(label, value) in sorts" :key="value" :aria-current="sortBy === value" @select="sortBy = value">
        {{ t(label) }} <Check v-if="sortBy === value" class="ml-auto size-4" aria-hidden="true" />
      </UiDropdownItem>
    </UiDropdownMenu>
    <MarketplaceUnitPicker v-model="unit" />
    <div class="ml-1 flex shrink-0 gap-0.5 rounded-control border border-line bg-sunken/60 p-0.5" role="group" :aria-label="t('site.sqViewLabel')">
      <button
        v-for="item in views"
        :key="item.value"
        type="button"
        class="grid size-8 place-items-center rounded-[7px] border border-transparent transition-colors duration-150 ease-out hover:text-ink aria-pressed:border-line aria-pressed:bg-surface aria-pressed:text-ink sm:w-9"
        :aria-pressed="view === item.value"
        :aria-label="t(item.label)"
        :title="t(item.label)"
        @click="view = item.value"
      >
        <component :is="item.icon" class="size-4" aria-hidden="true" />
      </button>
    </div>
  </div>
</template>
