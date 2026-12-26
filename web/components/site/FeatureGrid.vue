<script setup lang="ts">
import { ChartNoAxesCombined, Layers, Waypoints } from 'lucide-vue-next'

const { t } = useI18n()
const features = [
  { icon: Layers, title: 'site.featureMultiTitle', body: 'site.featureMultiBody' },
  { icon: Waypoints, title: 'site.featureFailoverTitle', body: 'site.featureFailoverBody' },
  { icon: ChartNoAxesCombined, title: 'site.featureUsageTitle', body: 'site.featureUsageBody' },
]
</script>

<template>
  <section id="features" class="shell grid gap-8 py-12 md:grid-cols-3 md:gap-0 md:divide-x md:divide-line md:py-16" :aria-label="t('site.featuresTitle')">
    <article
      v-for="feature in features"
      :key="feature.title"
      class="scroll-reveal group flex gap-4 md:flex-col md:gap-5 md:px-7 md:first:pl-0 md:last:pr-0 xl:px-14"
    >
      <span class="flex size-11 shrink-0 items-center justify-center rounded-full bg-clay-soft text-clay transition-transform duration-150 ease-out motion-safe:group-hover:-rotate-6 motion-safe:group-hover:scale-105">
        <component :is="feature.icon" class="size-[22px]" :stroke-width="1.7" aria-hidden="true" />
      </span>
      <div>
        <h2 class="text-xl font-semibold tracking-tight text-ink">{{ t(feature.title) }}</h2>
        <p class="mt-2 text-pretty text-[15px] leading-7 text-muted">{{ t(feature.body) }}</p>
      </div>
    </article>
  </section>
</template>
