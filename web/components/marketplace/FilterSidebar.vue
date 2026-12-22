<script setup lang="ts">
import { createReusableTemplate, useMediaQuery } from '@vueuse/core'
import { ChevronDown, RotateCcw, SlidersHorizontal } from 'lucide-vue-next'
import { FILTER_ALL, type ContextBucket, type Modality } from '~/src/marketplace'
import type { CatalogGroup } from '~/src/api'

const props = defineProps<{
  vendors: { name: string; slug: string; count: number }[]
  groups: CatalogGroup[]
  metadataAvailability: { input: boolean; output: boolean; context: boolean }
  resultCount: number
}>()

const vendor = defineModel<string>('vendor', { required: true })
const group = defineModel<string>('group', { required: true })
const inputModalities = defineModel<Modality[]>('inputModalities', { required: true })
const outputModalities = defineModel<Modality[]>('outputModalities', { required: true })
const contextBuckets = defineModel<ContextBucket[]>('contextBuckets', { required: true })
const open = defineModel<boolean>('open', { default: false })
const { t } = useI18n()
const desktop = useMediaQuery('(min-width: 1024px)')
const [DefineFilters, FilterFields] = createReusableTemplate()
const id = useId()
const collapsed = reactive(new Set<string>())
const modeKeys: Record<Modality, string> = {
  text: 'site.sqModeText', image: 'site.sqModeImage', audio: 'site.sqModeAudio', video: 'site.sqModeVideo', file: 'site.sqModeFile',
}
const contextKeys: Record<ContextBucket, string> = {
  '64k': 'site.sqContext64', '128k': 'site.sqContext128', '256k': 'site.sqContext256', '1m': 'site.sqContext1m', '1m-plus': 'site.sqContext1mPlus',
}
const vendorOptions = computed(() => [
  { value: FILTER_ALL, label: t('site.sqAllVendors') },
  ...props.vendors.map(item => ({ value: item.name, label: t('site.sqFilterVendorOption', { name: item.name, count: item.count }) })),
])
const groupOptions = computed(() => [
  { value: FILTER_ALL, label: t('site.sqAllGroups') },
  ...props.groups.map(item => ({ value: item.id, label: item.display_name || item.name })),
])

function options<T extends string>(keys: Record<T, string>, selection: Ref<T[]>) {
  return (Object.keys(keys) as T[]).map(value => ({
    value,
    label: t(keys[value]),
    checked: selection.value.includes(value),
    update: (checked: boolean) => {
      selection.value = checked ? [...selection.value, value] : selection.value.filter(item => item !== value)
    },
  }))
}

const sections = computed(() => [
  { id: 'input', title: t('site.sqFilterInputModes'), available: props.metadataAvailability.input, options: options(modeKeys, inputModalities) },
  { id: 'output', title: t('site.sqFilterOutputModes'), available: props.metadataAvailability.output, options: options(modeKeys, outputModalities) },
  { id: 'context', title: t('site.sqFilterContext'), available: props.metadataAvailability.context, options: options(contextKeys, contextBuckets) },
])
const hasFilters = computed(() => vendor.value !== FILTER_ALL || group.value !== FILTER_ALL || inputModalities.value.length || outputModalities.value.length || contextBuckets.value.length)

function reset() {
  vendor.value = FILTER_ALL
  group.value = FILTER_ALL
  inputModalities.value = []
  outputModalities.value = []
  contextBuckets.value = []
}

watch(desktop, () => { open.value = false })
</script>

<template>
  <DefineFilters>
    <div class="space-y-4 pb-4">
      <UiField :label="t('site.sqVendorLabel')"><UiSelect v-model="vendor" :options="vendorOptions" /></UiField>
      <UiField :label="t('site.sqGroupLabel')"><UiSelect v-model="group" :options="groupOptions" /></UiField>
    </div>
    <section v-for="section in sections" :key="section.id" class="border-t border-line">
      <button
        type="button"
        class="flex min-h-11 w-full items-center justify-between gap-2 text-left text-[13px] font-medium text-ink hover:text-clay"
        :aria-expanded="!collapsed.has(section.id)"
        :aria-controls="`${id}-${section.id}`"
        @click="collapsed.has(section.id) ? collapsed.delete(section.id) : collapsed.add(section.id)"
      >
        {{ section.title }}
        <ChevronDown class="size-4 text-faint transition-transform duration-150 ease-out" :class="!collapsed.has(section.id) && 'rotate-180'" aria-hidden="true" />
      </button>
      <div v-show="!collapsed.has(section.id)" :id="`${id}-${section.id}`" class="pb-3">
        <div v-if="section.available" class="grid grid-cols-2 gap-x-2" :class="section.id === 'context' && 'lg:grid-cols-1'">
          <UiCheckbox
            v-for="option in section.options"
            :key="option.value"
            class="min-h-10 lg:min-h-8"
            :model-value="option.checked"
            :label="option.label"
            @update:model-value="option.update"
          />
        </div>
        <p v-else class="text-xs leading-5 text-faint">{{ t('site.sqFilterUnavailable') }}</p>
      </div>
    </section>
  </DefineFilters>

  <aside v-if="desktop" class="sticky top-24 max-h-[calc(100dvh-7rem)] min-w-0 overflow-y-auto overscroll-contain rounded-card border border-line bg-surface px-4 pt-3 pb-1">
    <header class="mb-4 flex items-center justify-between gap-2 border-b border-line pb-3">
      <h2 class="flex items-center gap-2 text-sm font-semibold text-ink">
        <SlidersHorizontal class="size-4 text-clay" aria-hidden="true" />{{ t('site.sqFilterTitle') }}
      </h2>
      <button type="button" class="inline-flex min-h-8 items-center gap-1 text-xs text-muted hover:text-clay disabled:opacity-50" :disabled="!hasFilters" @click="reset">
        <RotateCcw class="size-3" aria-hidden="true" />{{ t('site.sqFilterClear') }}
      </button>
    </header>
    <FilterFields />
  </aside>
  <UiSlidePanel v-else v-model:open="open" :title="t('site.sqFilterTitle')" :description="t('site.sqLead')" size="sm">
    <FilterFields />
    <template #footer>
      <UiButton variant="secondary" :disabled="!hasFilters" @click="reset">{{ t('site.sqFilterClear') }}</UiButton>
      <UiButton class="grow" @click="open = false">{{ t('site.sqShowResults', { count: resultCount }) }}</UiButton>
    </template>
  </UiSlidePanel>
</template>
