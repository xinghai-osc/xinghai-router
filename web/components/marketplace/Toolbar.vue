<script setup lang="ts">
import { GitCompareArrows, LayoutGrid, Rows3, Search, SlidersHorizontal, X } from 'lucide-vue-next'
import type { SortOption, TokenUnit, ViewMode } from '~/src/marketplace'

const search = defineModel<string>('search', { required: true })
const sortBy = defineModel<SortOption>('sortBy', { required: true })
const view = defineModel<ViewMode>('view', { required: true })
const unit = defineModel<TokenUnit>('unit', { required: true })
const compareMode = defineModel<boolean>('compareMode', { default: false })

defineProps<{ compareCount?: number; filterCount: number }>()
defineEmits<{ filters: [] }>()

const { t } = useI18n()
const searchShell = ref<HTMLElement | null>(null)

function focusSearch() {
  searchShell.value?.querySelector<HTMLInputElement>('input')?.focus()
}

defineExpose({ focusSearch })

const sortOptions = computed(() => [
  { value: 'name', label: t('site.sqSortName') },
  { value: 'price-low', label: t('site.sqSortPriceLow') },
  { value: 'price-high', label: t('site.sqSortPriceHigh') },
])

const sortProxy = computed({
  get: () => sortBy.value as string,
  set: (value: string) => { sortBy.value = value as SortOption },
})

const views: { value: ViewMode; labelKey: string; icon: typeof LayoutGrid }[] = [
  { value: 'card', labelKey: 'site.sqViewCard', icon: LayoutGrid },
  { value: 'table', labelKey: 'site.sqViewTable', icon: Rows3 },
]

const units: { value: TokenUnit; labelKey: string }[] = [
  { value: 'M', labelKey: 'site.sqUnitMillion' },
  { value: 'K', labelKey: 'site.sqUnitThousand' },
]

const SEGMENT = 'inline-flex items-center gap-0.5 rounded-control border border-line-strong bg-surface p-0.5'
const SEGMENT_ITEM = 'flex min-h-[34px] items-center justify-center rounded-control transition-colors duration-150 ease-out'
</script>

<template>
  <div class="flex min-w-0 flex-wrap items-center gap-2 sm:gap-3">
    <div ref="searchShell" class="min-w-0 flex-1 md:min-w-52">
      <label for="sq-search" class="sr-only">{{ t('site.sqSearchPlaceholder') }}</label>
      <UiInput id="sq-search" v-model="search" :placeholder="t('site.sqSearchPlaceholder')">
        <template #leading>
          <Search class="size-4" />
        </template>
        <template #trailing>
          <button v-if="search" type="button" class="-mr-2 grid size-8 place-items-center rounded-control hover:bg-sunken hover:text-ink" :aria-label="t('site.sqClearSearch')" @click="search = ''; focusSearch()">
            <X class="size-4" aria-hidden="true" />
          </button>
          <kbd v-else class="hidden rounded border border-line px-1.5 py-0.5 font-mono text-xs text-faint md:block" :title="t('site.sqSearchShortcutHint')">/</kbd>
        </template>
      </UiInput>
    </div>

    <UiButton variant="secondary" class="lg:hidden" :aria-label="t('site.sqFilterTitle')" aria-haspopup="dialog" @click="$emit('filters')">
      <SlidersHorizontal class="size-4" aria-hidden="true" />
      <span class="max-[360px]:sr-only">{{ t('common.filter') }}</span>
      <span v-if="filterCount" class="numeric text-clay">{{ filterCount }}</span>
    </UiButton>
    <div class="flex min-w-0 basis-full items-center gap-1.5 sm:gap-2 lg:basis-auto">
      <button
        type="button"
        class="inline-flex size-10 shrink-0 items-center justify-center gap-1.5 rounded-control border sm:w-auto sm:px-3 text-[13px] transition-colors duration-150"
        :class="compareMode ? 'border-clay bg-clay-soft text-clay' : 'border-line-strong bg-surface text-muted hover:border-faint hover:text-ink'"
        :aria-pressed="compareMode"
        :aria-label="t(compareMode ? 'site.sqCompareExit' : 'site.sqCompare')"
        :title="t('site.sqCompareHint')"
        @click="compareMode = !compareMode"
      >
        <GitCompareArrows class="size-3.5" />
        <span class="hidden sm:inline">{{ t('site.sqCompare') }}</span>
        <span v-if="compareCount" class="numeric hidden text-xs sm:block">{{ compareCount }}</span>
      </button>

      <div class="min-w-0 flex-1 sm:w-44 lg:flex-none">
        <label for="sq-sort" class="sr-only">{{ t('site.sqSortLabel') }}</label>
        <UiSelect id="sq-sort" v-model="sortProxy" :options="sortOptions" />
      </div>

      <div :class="[SEGMENT, 'shrink-0']" role="group" :aria-label="t('site.sqUnitLabel')">
        <button
          v-for="item in units"
          :key="item.value"
          type="button"
          :class="[SEGMENT_ITEM, 'numeric px-1 text-xs sm:px-3', unit === item.value ? 'bg-clay-soft text-clay' : 'text-muted hover:text-ink']"
          :aria-pressed="unit === item.value"
          @click="unit = item.value"
        >{{ t(item.labelKey) }}</button>
      </div>

      <div :class="[SEGMENT, 'shrink-0']" role="group" :aria-label="t('site.sqViewLabel')">
        <button
          v-for="item in views"
          :key="item.value"
          type="button"
          :class="[SEGMENT_ITEM, 'w-8 sm:w-9', view === item.value ? 'bg-clay-soft text-clay' : 'text-muted hover:text-ink']"
          :aria-pressed="view === item.value"
          :aria-label="t(item.labelKey)"
          :title="t(item.labelKey)"
          @click="view = item.value"
        >
          <component :is="item.icon" class="size-4" />
        </button>
      </div>
    </div>
  </div>
</template>
