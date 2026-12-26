<script setup lang="ts">
import { ChevronDown, X } from 'lucide-vue-next'
import { FILTER_ALL, modalityKeys, type ContextBucket, type Modality } from '~/src/marketplace'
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
const id = useId()
const collapsed = reactive(new Set<string>())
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
  { id: 'input', title: t('site.sqFilterInputModes'), available: props.metadataAvailability.input, options: options(modalityKeys, inputModalities) },
  { id: 'output', title: t('site.sqFilterOutputModes'), available: props.metadataAvailability.output, options: options(modalityKeys, outputModalities) },
  { id: 'context', title: t('site.sqFilterContext'), available: props.metadataAvailability.context, options: options(contextKeys, contextBuckets) },
])
const activeFilters = computed(() => {
  const active = sections.value.flatMap(section => section.options.filter(option => option.checked).map(option => ({
    label: `${section.title} · ${option.label}`,
    clear: () => option.update(false),
  })))
  if (group.value !== FILTER_ALL) {
    const name = groupOptions.value.find(option => option.value === group.value)?.label ?? group.value
    active.unshift({ label: `${t('site.sqGroupLabel')} · ${name}`, clear: () => { group.value = FILTER_ALL } })
  }
  return active
})

function reset() {
  vendor.value = FILTER_ALL
  group.value = FILTER_ALL
  inputModalities.value = []
  outputModalities.value = []
  contextBuckets.value = []
}
</script>

<template>
  <div v-if="activeFilters.length" class="mt-4 flex flex-wrap gap-2">
    <button
      v-for="filter in activeFilters"
      :key="filter.label"
      type="button"
      class="inline-flex min-h-8 max-w-full items-center gap-2 rounded-control bg-clay-soft px-3 text-xs text-clay hover:text-ink"
      :aria-label="t('site.sqRemoveFilter', { filter: filter.label })"
      @click="filter.clear"
    >
      <span class="truncate">{{ filter.label }}</span><X class="size-3.5 shrink-0" aria-hidden="true" />
    </button>
  </div>
  <UiSlidePanel v-model:open="open" :title="t('site.sqFilterTitle')" size="sm">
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
        <div v-if="section.available" class="grid grid-cols-2 gap-x-2">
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
    <template #footer>
      <UiButton variant="secondary" :disabled="!activeFilters.length && vendor === FILTER_ALL" @click="reset">{{ t('site.sqFilterClear') }}</UiButton>
      <UiButton class="grow" @click="open = false">{{ t('site.sqShowResults', { count: resultCount }) }}</UiButton>
    </template>
  </UiSlidePanel>
</template>
