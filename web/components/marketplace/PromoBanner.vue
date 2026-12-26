<script setup lang="ts">
import { ArrowRight, Sparkles } from 'lucide-vue-next'
import { modelDetailRoute, type SquareModel, type TokenUnit } from '~/src/marketplace'

const props = defineProps<{
  model: SquareModel
  unit: TokenUnit
  copy: { badge: string; title: string; body: string; cta: string }
}>()
const { t } = useI18n()
const customTitle = computed(() => props.copy.title !== t('site.sqPromoTitle'))
const body = computed(() => props.copy.body === t('site.sqPromoFallbackBody') && props.model.description
  ? props.model.description : interpolate(props.copy.body))

function interpolate(value: string) {
  return value.replaceAll('{model}', () => props.model.model)
}
</script>

<template>
  <NuxtLink
    :to="modelDetailRoute(model, unit)"
    class="group relative isolate block overflow-hidden rounded-card border border-line bg-surface p-card transition-colors duration-150 ease-out hover:border-clay/60 md:px-8 md:py-6"
  >
    <div class="landscape pointer-events-none absolute inset-y-0 right-0 -z-10 w-[72%] origin-right transition-transform duration-150 ease-out motion-safe:group-hover:scale-[1.015]" aria-hidden="true" />
    <div class="max-w-[72%] sm:max-w-[55%] lg:max-w-[50%]">
      <div class="flex items-center gap-2.5 text-xs font-medium">
        <span class="inline-flex max-w-[65%] shrink-0 items-center gap-1.5 text-clay">
          <Sparkles class="size-3.5 shrink-0" aria-hidden="true" />
          <span class="truncate">{{ interpolate(copy.badge) }}</span>
        </span>
        <span class="truncate border-l border-line-strong pl-2.5 text-muted">{{ customTitle && !copy.title.includes('{model}') ? model.model : model.vendor_name }}</span>
      </div>
      <h2 class="mt-2 line-clamp-2 text-[22px] leading-tight font-semibold tracking-tight text-ink sm:text-3xl">{{ customTitle ? interpolate(copy.title) : model.model }}</h2>
      <p class="mt-1 line-clamp-2 text-[13px] leading-5 text-muted wrap-anywhere sm:text-sm">{{ body }}</p>
      <span class="mt-3 inline-flex items-center gap-2 text-[13px] font-semibold text-ink wrap-anywhere sm:mt-4 sm:rounded-control sm:bg-ink sm:px-3.5 sm:py-1.5 sm:text-paper">
        {{ interpolate(copy.cta) }}<ArrowRight class="size-4 transition-transform duration-150 ease-out group-hover:translate-x-1 motion-reduce:transform-none" aria-hidden="true" />
      </span>
    </div>
  </NuxtLink>
</template>

<style scoped>
.landscape {
  background: url('~/assets/images/sea-dawn.webp') 66% 54% / cover no-repeat;
  mask-image: linear-gradient(to right, transparent, currentColor 55%);
}
html[data-theme='dark'] .landscape {
  background-image: url('~/assets/images/sea-dusk.webp');
}
@media (max-width: 40rem) {
  .landscape {
    background-position: 42% center;
    mask-image: linear-gradient(to right, transparent 30%, currentColor 92%);
  }
}
</style>
