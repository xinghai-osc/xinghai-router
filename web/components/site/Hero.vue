<script setup lang="ts">
import { ArrowRight, BookOpen } from 'lucide-vue-next'

const { t } = useI18n()
const { settings } = useSiteSettings()
const { authenticated } = useAccount()
const { mode } = useTheme()
</script>

<template>
  <section class="relative isolate overflow-hidden" aria-labelledby="hero-title">
    <div class="shell hero-layout">
      <div class="hero-copy stagger-in mx-auto flex w-full min-w-0 flex-col items-center pt-12 text-center md:mx-0 md:items-start md:py-20 md:text-left">
        <p class="flex items-center gap-3 text-2xs font-semibold tracking-[0.22em] text-clay sm:text-xs">
          <span class="h-px w-9 bg-current" aria-hidden="true" />
          {{ t('site.heroBadge') }}
        </p>
        <h1 id="hero-title" class="hero-heading mt-5 max-w-full text-ink">{{ settings.name }}</h1>
        <p class="hero-lead mt-4 text-balance text-ink md:mt-6">{{ t('site.heroLead') }}</p>
        <p class="mt-3 max-w-full text-pretty text-[15px] leading-7 text-muted lg:text-base">{{ t('site.heroBody') }}</p>
        <div class="mt-7 flex w-full flex-wrap justify-center gap-3 md:mt-9 md:justify-start lg:gap-4">
          <UiButton :to="authenticated ? '/console' : '/auth?mode=register'" size="lg" class="group min-w-32 px-4 sm:min-w-36">
            {{ authenticated ? t('common.openConsole') : t('site.heroPrimary') }}
            <ArrowRight class="size-4 transition-transform duration-150 ease-out motion-safe:group-hover:translate-x-1" aria-hidden="true" />
          </UiButton>
          <UiButton href="#quickstart" variant="secondary" size="lg" class="min-w-32 px-4 sm:min-w-36">
            <BookOpen class="size-4" aria-hidden="true" />
            {{ t('site.heroGuide') }}
          </UiButton>
        </div>
      </div>
      <div class="seascape pointer-events-none -z-10 overflow-hidden" aria-hidden="true">
        <div :key="mode" class="seascape-art" />
      </div>
    </div>
  </section>
</template>

<style scoped>
.hero-heading,
.hero-lead {
  font-family: Georgia, 'Songti SC', 'Songti TC', 'Noto Serif CJK SC', 'Noto Serif SC', serif;
  font-weight: 700;
}

.hero-heading {
  font-size: clamp(2.5rem, 11.5vw, 4rem);
  letter-spacing: -0.04em;
  line-height: 1.15;
}

.hero-lead {
  font-size: clamp(1.25rem, 6vw, 1.75rem);
  line-height: 1.45;
}

.seascape {
  position: relative;
  container-type: size;
  width: 135vw;
  aspect-ratio: 9 / 5;
  margin: -0.5rem calc(50% - 85vw) 0;
  mask-image: linear-gradient(transparent, currentColor 22%, currentColor 82%, transparent);
}

.seascape-art {
  position: absolute;
  top: 50%;
  left: 64%;
  translate: -64% -50%;
  width: 100%;
  min-width: 180cqh;
  min-height: 100%;
  aspect-ratio: 9 / 5;
  background: url('~/assets/images/sea-dawn.webp') center / cover no-repeat;
  color: var(--paper);
}

html[data-theme='dark'] .seascape-art {
  background-image: url('~/assets/images/sea-dusk.webp');
  color: var(--ink);
}

@media (prefers-reduced-motion: no-preference) {
  .seascape-art {
    animation: arrive 4s ease-out;
  }

  .seascape-art::before {
    content: '';
    position: absolute;
    right: 17%;
    top: 26.3%;
    width: 32%;
    height: 15%;
    background: linear-gradient(to left, currentColor, transparent);
    mask-image: conic-gradient(at right center, transparent 262deg, currentColor 269deg 271deg, transparent 278deg);
    transform-origin: right center;
    opacity: 0;
    animation: beacon 3.5s ease-in-out 350ms;
  }

  .seascape-art::after {
    content: '';
    position: absolute;
    inset: 0;
    background: inherit;
    mask-image: radial-gradient(ellipse 7% 21% at 59% 77%, currentColor 30%, transparent);
    transform-origin: 59% 57%;
    opacity: 0;
    animation: swell 2.2s ease-in-out 2;
  }
}

@keyframes arrive {
  from { transform: scale(1.045); }
}

@keyframes beacon {
  from { transform: rotate(14deg) scaleX(0.6); }
  45% { opacity: 0.65; transform: rotate(0) scaleX(1); }
  to { transform: rotate(-18deg) scaleX(0.7); }
}

@keyframes swell {
  50% { opacity: 1; transform: translateX(0.4%) scaleY(1.04); }
}

@media (min-width: 48rem) {
  .hero-layout {
    display: flex;
    align-items: center;
    min-height: clamp(30rem, 42vw, 37rem);
  }

  .hero-copy {
    width: 48%;
  }

  .hero-heading {
    font-size: clamp(3rem, 5.6vw, 5rem);
  }

  .hero-lead {
    font-size: clamp(1.45rem, 2.4vw, 2.125rem);
  }

  .seascape {
    position: absolute;
    inset: 0 0 0 auto;
    margin: 0;
    width: min(76vw, 80rem);
    height: 100%;
    mask-image: linear-gradient(to right, transparent 2%, currentColor 47%), linear-gradient(transparent, currentColor 14%, currentColor 87%, transparent);
    mask-composite: intersect;
  }
}

@media (min-width: 105rem) {
  .seascape {
    right: calc(50% - 52.5rem);
    mask-image: linear-gradient(to right, transparent 2%, currentColor 47%, currentColor 86%, transparent), linear-gradient(transparent, currentColor 14%, currentColor 87%, transparent);
  }
}
</style>
