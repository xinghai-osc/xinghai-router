<script setup lang="ts">
import { Check, Copy, Gauge, Plus } from 'lucide-vue-next'
import { useClipboard } from '@vueuse/core'
import { formatNumber } from '~/src/format'
import {
  effectivePrice, formatContextWindow, formatLatency, formatRatio, formatSquarePrice, formatSuccessRate, getDisplayGroup, modelPerformance,
  type SquareModel, type TokenUnit,
} from '~/src/marketplace'

const props = defineProps<{
  model: SquareModel
  group: string
  unit: TokenUnit
  compareMode?: boolean
  compared?: boolean
}>()

const emit = defineEmits<{
  select: [model: SquareModel]
  toggleCompare: [model: SquareModel]
}>()

const { t } = useI18n()
const { toast } = useToast()
const { copy, copied } = useClipboard({ copiedDuring: 1400, legacy: true })
const performance = computed(() => modelPerformance(props.model))
const displayGroup = computed(() => getDisplayGroup(props.model, props.group))
const prices = computed(() => [
  { key: 'site.sqColInput', value: formatSquarePrice(effectivePrice(props.model, 'input', props.group), props.unit, props.model.currency) },
  { key: 'site.sqColOutput', value: formatSquarePrice(effectivePrice(props.model, 'output', props.group), props.unit, props.model.currency) },
  { key: 'site.sqColCache', value: formatSquarePrice(effectivePrice(props.model, 'cache', props.group), props.unit, props.model.currency) },
])

function selectModel() {
  emit('select', props.model)
}

async function copyModel() {
  try { await copy(props.model.model) } catch { toast.error(t('common.actionFailed')) }
}
</script>

<template>
  <article
    class="relative flex min-w-0 flex-col rounded-card border bg-surface text-left transition-colors duration-150 ease-out hover:border-clay/60 focus-within:border-clay"
    :class="compared ? 'border-clay ring-2 ring-clay/15' : 'border-line'"
  >
    <div class="p-4 pb-3">
      <div class="flex items-start gap-3">
        <div class="flex min-w-0 flex-1 items-start gap-3">
          <span class="shrink-0">
            <SiteVendorMark :name="model.vendor_name" :slug="model.vendor_slug" size="md" />
          </span>
          <span class="min-w-0">
            <button
              type="button"
              class="block max-w-full cursor-pointer text-left text-[15px] font-semibold text-ink after:absolute after:inset-0 after:rounded-card hover:text-clay"
              :aria-label="t('site.sqOpenDetail', { model: model.model })"
              :title="model.model"
              @click="selectModel"
            ><span class="line-clamp-2 [overflow-wrap:anywhere]">{{ model.model }}</span></button>
            <span class="mt-0.5 block truncate text-2xs text-faint">{{ model.vendor_name }}</span>
          </span>
        </div>

        <div class="relative flex shrink-0 items-center gap-1.5">
          <button
            type="button"
            class="inline-flex size-9 items-center justify-center rounded-control text-faint transition-colors hover:bg-sunken hover:text-ink"
            :aria-label="copied ? t('common.copied') : t('site.sqCopyModel')"
            :title="copied ? t('common.copied') : t('site.sqCopyModel')"
            @click.stop="copyModel"
          >
            <Check v-if="copied" class="size-3.5 text-success" />
            <Copy v-else class="size-3.5" />
          </button>
          <button
            v-if="compareMode"
            type="button"
            class="inline-flex size-9 items-center justify-center rounded-control border transition-colors"
            :class="compared ? 'border-clay bg-clay-soft text-clay' : 'border-line text-faint hover:border-faint hover:text-ink'"
            :aria-label="t('site.sqCompareModel', { model: model.model })"
            :aria-pressed="compared"
            @click.stop="emit('toggleCompare', model)"
          >
            <Check v-if="compared" class="size-3.5" />
            <Plus v-else class="size-3.5" />
          </button>
        </div>
      </div>

      <p v-if="model.description" class="mt-3 line-clamp-2 text-[13px] leading-5 text-muted [overflow-wrap:anywhere]">{{ model.description }}</p>
      <div class="mt-3 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted">
        <span v-if="model.context_window">{{ t('site.sqCardContext') }} <span class="numeric text-ink">{{ formatContextWindow(model.context_window) }}</span></span>
        <span>{{ t('site.sqCardAvailability') }} <span class="numeric text-ink">{{ performance.success_rate == null ? t('site.sqUnavailable') : formatSuccessRate(performance.success_rate) }}</span></span>
      </div>
      <div v-if="model.input_modalities?.length || model.output_modalities?.length" class="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted">
        <span>{{ t('site.sqCardInputType') }} {{ model.input_modalities?.join(', ') || t('site.sqUnavailable') }}</span>
        <span>{{ t('site.sqCardOutputType') }} {{ model.output_modalities?.join(', ') || t('site.sqUnavailable') }}</span>
      </div>
    </div>
    <div class="mx-4 mt-auto rounded-control bg-sunken/65 px-3 py-2.5">
      <div class="mb-2 flex items-center gap-2 border-b border-line pb-2 text-xs text-muted">
        <span class="truncate">{{ displayGroup?.display_name || displayGroup?.name || t('common.none') }}</span>
        <span v-if="displayGroup" class="numeric text-clay">{{ formatRatio(displayGroup.multiplier) }}</span>
        <span class="ml-auto shrink-0">{{ t('site.sqGroupCount', { count: model.groups.length }) }}</span>
      </div>
      <dl class="grid grid-cols-3 gap-2">
        <div v-for="price in prices" :key="price.key" class="min-w-0">
          <dt class="text-xs text-muted">{{ t(price.key) }}</dt>
          <dd class="numeric mt-1 text-xs font-medium text-ink [overflow-wrap:anywhere]">{{ price.value }}</dd>
        </div>
      </dl>
    </div>

    <div class="mt-3 grid grid-cols-3 gap-2 px-4 text-xs text-faint" :aria-label="t('site.sqDetailPerfTitle')">
      <div class="min-w-0">
        <p class="truncate">{{ t('site.sqCardRequests') }}</p>
        <p class="numeric mt-1 truncate text-muted"><Gauge class="mr-0.5 inline size-3" />{{ performance.requests == null ? t('site.sqUnavailable') : formatNumber(performance.requests) }}</p>
      </div>
      <div class="min-w-0">
        <p class="truncate">{{ t('site.sqCardLatency') }}</p>
        <p class="numeric mt-1 truncate text-muted">{{ performance.avg_latency_ms == null ? t('site.sqUnavailable') : formatLatency(performance.avg_latency_ms) }}</p>
      </div>
      <div class="min-w-0">
        <p class="truncate">{{ t('site.sqCardFirstToken') }}</p>
        <p class="numeric mt-1 truncate text-muted">{{ performance.avg_first_token_ms == null ? t('site.sqUnavailable') : formatLatency(performance.avg_first_token_ms) }}</p>
      </div>
    </div>

    <button
      type="button"
      class="relative mx-4 my-1.5 min-h-9 w-fit rounded-control text-xs font-medium text-clay transition-opacity duration-150 hover:opacity-70 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-clay"
      @click.stop="selectModel"
      @keydown.stop
    >{{ t('site.sqViewPerformance') }}</button>

    <footer class="relative grid grid-cols-2 gap-2 border-t border-line px-4 py-3 text-center">
        <NuxtLink
          :to="{ path: '/auth', query: { mode: 'register', model: model.model } }"
          class="rounded-control border border-line-strong px-2.5 py-2 text-[13px] text-muted transition-colors hover:bg-sunken hover:text-ink"
          :aria-label="t('site.sqApiCallModel', { model: model.model })"
          @click.stop
          @keydown.stop
        >{{ t('site.sqApiCall') }}</NuxtLink>
        <NuxtLink
          :to="{ path: '/auth', query: { mode: 'register', model: model.model } }"
          class="rounded-control bg-clay-soft px-2.5 py-2 text-[13px] text-clay transition-colors hover:opacity-80"
          :aria-label="t('site.sqChatModel', { model: model.model })"
          @click.stop
          @keydown.stop
        >{{ t('site.sqChat') }}</NuxtLink>
    </footer>
  </article>
</template>
