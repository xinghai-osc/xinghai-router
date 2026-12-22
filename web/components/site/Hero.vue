<script setup lang="ts">
import { ArrowRight, Braces, Layers } from 'lucide-vue-next'
import type { SquareModel } from '~/src/marketplace'

defineProps<{
  models?: SquareModel[]
}>()

const { t } = useI18n()
const { settings } = useSiteSettings()
const { authenticated } = useAccount()
const heroBody = computed(() => t('site.heroBodyLead', { name: settings.value.name }))
</script>

<template>
  <section class="hero-surface relative isolate overflow-hidden border-b border-line" aria-labelledby="hero-title">
    <div class="hero-glow pointer-events-none absolute inset-x-0 top-0 -z-10 mx-auto h-[38rem] max-w-6xl" aria-hidden="true" />

    <div class="shell pb-6 sm:pb-8 lg:pb-10">
      <div class="mx-auto flex max-w-5xl flex-col items-center pt-14 text-center sm:pt-20 lg:pt-24">
        <p class="inline-flex items-center gap-2 text-[11px] font-semibold tracking-[0.2em] text-clay uppercase sm:text-xs">
          <Braces class="size-4 shrink-0" aria-hidden="true" />
          {{ t('site.heroBadge') }}
        </p>
        <h1 id="hero-title" class="display mt-5 text-[clamp(3.4rem,9.5vw,7.5rem)] text-ink sm:mt-6">
          <span class="block">{{ t('site.heroTitleLine1') }}</span>
          <span class="mt-1 block text-clay">{{ t('site.heroTitleLine2') }}</span>
        </h1>
        <p class="mt-5 max-w-2xl text-pretty text-[15px] leading-7 text-muted [overflow-wrap:anywhere] sm:mt-6 sm:text-base sm:leading-8">
          {{ heroBody }}
        </p>
        <div class="mt-7 flex w-full max-w-md flex-wrap justify-center gap-3 sm:mt-8">
          <UiButton :to="authenticated ? '/console' : '/auth?mode=register'" size="lg" class="group grow sm:grow-0 sm:px-7">
            {{ authenticated ? t('common.openConsole') : t('site.heroPrimary') }}
            <ArrowRight class="size-4 transition-transform duration-150 ease-out group-hover:translate-x-0.5 motion-reduce:transform-none" aria-hidden="true" />
          </UiButton>
          <UiButton to="/models" variant="secondary" size="lg" class="grow sm:grow-0 sm:px-7">
            <Layers class="hidden size-4 text-clay sm:block" aria-hidden="true" />
            {{ t('site.heroSecondary') }}
          </UiButton>
        </div>
      </div>

      <div class="mx-auto mt-8 max-w-6xl sm:mt-11 lg:mt-12">
        <SiteFlowIllustration :models="models" />
      </div>
    </div>
  </section>
</template>

<style scoped>
.hero-surface {
  background: var(--paper);
}

.hero-glow {
  background: radial-gradient(ellipse at 50% 0%, color-mix(in srgb, var(--clay-soft) 46%, transparent), transparent 72%);
}

</style>
