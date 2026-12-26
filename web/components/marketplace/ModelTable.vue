<script setup lang="ts">
import { effectivePrice, formatContextWindow, formatRatio, formatSquarePrice, getDisplayGroup, modelDetailRoute, squareModelKey, type SquareModel, type TokenUnit } from '~/src/marketplace'

const props = defineProps<{ models: SquareModel[]; group: string; unit: TokenUnit; compareMode?: boolean; comparedKeys?: string[] }>()

const emit = defineEmits<{ toggleCompare: [model: SquareModel] }>()

const { t } = useI18n()

const rows = computed(() => props.models.map((model) => {
  const display = getDisplayGroup(model, props.group)
  return {
    model,
    groupName: display?.display_name || display?.name || t('common.none'),
    ratio: display ? formatRatio(display.multiplier) : '',
    input: formatSquarePrice(effectivePrice(model, 'input', props.group), props.unit, model.currency),
    output: formatSquarePrice(effectivePrice(model, 'output', props.group), props.unit, model.currency),
    cache: formatSquarePrice(effectivePrice(model, 'cache', props.group), props.unit, model.currency),
  }
}))
</script>

<template>
  <UiTable dense>
    <thead>
      <tr>
        <th v-if="compareMode" class="w-12">{{ t('site.sqCompare') }}</th>
        <th>{{ t('site.sqColModel') }}</th>
        <th class="num">{{ t('site.sqCardContext') }}</th>
        <th>{{ t('site.sqColGroup') }}</th>
        <th class="num">{{ t('site.sqColInput') }}</th>
        <th class="num">{{ t('site.sqColOutput') }}</th>
        <th class="num">{{ t('site.sqColCache') }}</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="row in rows" :key="squareModelKey(row.model)" class="relative isolate">
        <td v-if="compareMode" class="relative z-10">
          <UiCheckbox
            class="min-h-9 [&>span]:sr-only"
            :label="t('site.sqCompareModel', { model: row.model.model })"
            :model-value="comparedKeys?.includes(squareModelKey(row.model)) ?? false"
            @update:model-value="emit('toggleCompare', row.model)"
          />
        </td>
        <td>
          <NuxtLink
            :to="modelDetailRoute(row.model, unit, group)"
            class="inline-flex min-h-11 min-w-44 max-w-80 items-center gap-3 rounded text-sm font-medium text-ink wrap-anywhere transition-colors duration-150 ease-out after:absolute after:inset-0 after:z-1 hover:text-clay"
            :aria-label="t('site.sqOpenDetail', { model: row.model.model })"
          >
            <MarketplaceModelMark :model="row.model" size="sm" />
            <span class="min-w-0 leading-5">
              {{ row.model.model }}
              <span class="mt-0.5 block truncate text-xs font-normal text-muted">{{ row.model.vendor_name }}</span>
            </span>
          </NuxtLink>
        </td>
        <td class="num numeric text-[13px] text-muted">{{ formatContextWindow(row.model.context_window) }}</td>
        <td>
          <span class="flex items-center gap-2">
            <span class="truncate text-[13px] text-muted">{{ row.groupName }}</span>
            <UiBadge v-if="row.ratio" tone="outline" class="numeric">{{ row.ratio }}</UiBadge>
          </span>
        </td>
        <td class="num numeric text-[13px]">{{ row.input }}</td>
        <td class="num numeric text-[13px]">{{ row.output }}</td>
        <td class="num numeric text-[13px] text-muted">{{ row.cache }}</td>
      </tr>
    </tbody>
  </UiTable>
</template>
