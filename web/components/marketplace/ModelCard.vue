<script setup lang="ts">
import { useClipboard } from '@vueuse/core'
import { ArrowRight, ArrowUpRight, Check, Copy, Plus } from 'lucide-vue-next'
import {
  effectivePrice, formatContextWindow, formatSquarePrice, getDisplayGroup, modelDetailRoute,
  type SquareModel, type TokenUnit,
} from '~/src/marketplace'

const props = defineProps<{
  model: SquareModel
  group: string
  unit: TokenUnit
  compareMode?: boolean
  compared?: boolean
}>()
const emit = defineEmits<{ toggleCompare: [model: SquareModel] }>()
const { t } = useI18n()
const { toast } = useToast()
const { copy, copied } = useClipboard({ copiedDuring: 1400, legacy: true })
const displayGroup = computed(() => getDisplayGroup(props.model, props.group))
const prices = computed(() => [
  { key: 'site.sqColInput', value: effectivePrice(props.model, 'input', props.group) },
  { key: 'site.sqColOutput', value: effectivePrice(props.model, 'output', props.group) },
])

async function copyModel() {
  try { await copy(props.model.model) } catch { toast.error(t('common.actionFailed')) }
}
</script>

<template>
  <article
    class="group relative isolate flex min-w-0 flex-col rounded-card border bg-surface p-card transition-[border-color,translate] duration-150 ease-out focus-within:border-clay hover:border-clay/60 motion-safe:hover:-translate-y-0.5"
    :class="compared ? 'border-clay ring-2 ring-clay/15' : 'border-line'"
  >
    <div class="flex items-start gap-3">
      <MarketplaceModelMark :model="model" />
      <div class="min-w-0 flex-1">
        <div class="flex items-center gap-2">
          <h3 class="min-w-0 text-[17px] leading-[1.35] font-semibold tracking-tight text-ink">
            <NuxtLink
              :to="modelDetailRoute(model, unit, group)"
              class="after:absolute after:inset-0 after:z-1 after:rounded-card focus-visible:outline-none focus-visible:after:outline-2 focus-visible:after:outline-clay"
              :aria-label="t('site.sqOpenDetail', { model: model.model })"
              :title="model.model"
            ><span class="line-clamp-2 wrap-anywhere">{{ model.model }}</span></NuxtLink>
          </h3>
          <button
            type="button"
            class="relative z-10 -my-2 grid size-8 shrink-0 place-items-center rounded-control text-muted transition-colors duration-150 ease-out hover:bg-sunken hover:text-ink"
            :aria-label="copied ? t('common.copied') : t('site.sqCopyModel')"
            :title="copied ? t('common.copied') : t('site.sqCopyModel')"
            @click="copyModel"
          >
            <Check v-if="copied" class="animate-check size-4 text-success" /><Copy v-else class="size-3.5" />
          </button>
        </div>
        <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted">
          <span class="truncate">{{ model.vendor_name }}</span>
          <span v-if="model.input_modalities.length || model.output_modalities.length" class="inline-flex min-w-0 flex-wrap items-center gap-1.5">
            <span class="size-0.5 rounded-full bg-faint" aria-hidden="true" />
            <span class="sr-only">{{ t('site.sqCardInputType') }}</span>
            <MarketplaceModalities :values="model.input_modalities" />
            <ArrowRight class="size-3.5" aria-hidden="true" />
            <span class="sr-only">{{ t('site.sqCardOutputType') }}</span>
            <MarketplaceModalities :values="model.output_modalities" />
          </span>
        </div>
      </div>
      <button
        v-if="compareMode"
        type="button"
        class="relative z-10 grid size-9 shrink-0 place-items-center rounded-control border border-line text-muted hover:border-faint aria-pressed:border-clay aria-pressed:bg-clay-soft aria-pressed:text-clay"
        :aria-label="t('site.sqCompareModel', { model: model.model })"
        :aria-pressed="compared"
        @click="emit('toggleCompare', model)"
      >
          <Check v-if="compared" class="animate-check size-4" /><Plus v-else class="size-4" />
      </button>
      <ArrowUpRight v-else class="mt-0.5 size-[18px] shrink-0 text-faint transition-[color,translate] duration-150 ease-out group-hover:text-clay motion-safe:group-hover:translate-x-0.5 motion-safe:group-hover:-translate-y-0.5" aria-hidden="true" />
    </div>

    <p v-if="model.description" class="mt-4 line-clamp-2 text-[13px] leading-[1.65] text-muted wrap-anywhere">{{ model.description }}</p>
    <div class="mt-auto pt-4">
      <dl class="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,0.78fr)] gap-2 border-t border-line pt-3 text-xs text-muted">
        <div v-for="price in prices" :key="price.key">
          <dt>{{ t(price.key) }}</dt>
          <dd class="numeric mt-1 text-[13px] leading-5 font-medium text-ink wrap-anywhere" :title="displayGroup?.display_name || displayGroup?.name">{{ formatSquarePrice(price.value, unit, model.currency) }}</dd>
        </div>
        <div class="text-right">
          <dt>{{ t(model.context_window ? 'site.sqCardContext' : 'site.sqGroupLabel') }}</dt>
          <dd class="numeric mt-1 text-[13px] leading-5 font-medium text-ink">{{ model.context_window ? formatContextWindow(model.context_window) : t('site.sqGroupCount', { count: model.groups.length }) }}</dd>
        </div>
      </dl>
    </div>
  </article>
</template>
