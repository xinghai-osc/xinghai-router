<script setup lang="ts">
import { ArrowUp, ArrowUpRight } from 'lucide-vue-next'
import { publicLinks } from '~/src/public-nav'
import { FRONTEND_VERSION } from '~/src/frontend-version'

const { settings } = useSiteSettings()
const { t } = useI18n()
const year = new Date().getFullYear()

const groups = [
  {
    titleKey: 'nav.product',
    links: publicLinks,
  },
  {
    titleKey: 'nav.developers',
    links: [
      { to: '/console/keys', key: 'nav.keys' },
      { to: '/console/usage', key: 'nav.usage' },
    ],
  },
  {
    titleKey: 'nav.legal',
    links: [
      { to: '/terms', key: 'nav.terms' },
      { to: '/privacy', key: 'nav.privacy' },
    ],
  },
]
</script>

<template>
  <footer class="border-t border-line bg-surface">
    <div class="shell grid grid-cols-2 gap-x-5 gap-y-6 py-9 sm:grid-cols-3 lg:grid-cols-[1.5fr_repeat(3,1fr)] lg:gap-10 lg:py-12">
      <div class="col-span-2 min-w-0 space-y-3 sm:col-span-3 lg:col-span-1">
        <SiteLogo :name="settings.name" :icon-url="settings.icon_url" class="max-w-full rounded-control" />
        <p class="max-w-xs text-pretty text-sm leading-7 text-muted">{{ t('site.footerBlurb') }}</p>
      </div>

      <nav v-for="group in groups" :key="group.titleKey" class="min-w-0 space-y-2 first-of-type:row-span-2 sm:first-of-type:row-span-1" :aria-label="t(group.titleKey)">
        <h2 class="text-xs font-semibold tracking-wide text-ink">{{ t(group.titleKey) }}</h2>
        <ul>
          <li v-for="link in group.links" :key="link.to">
            <NuxtLink :to="link.to" class="inline-flex min-h-10 items-center rounded-control py-1.5 text-sm text-muted transition-colors duration-150 ease-out hover:text-clay">
              {{ t(link.key) }}
            </NuxtLink>
          </li>
        </ul>
      </nav>
    </div>

    <div class="shell">
      <div class="flex flex-col gap-3 border-t border-line py-4 text-xs text-muted sm:flex-row sm:items-center sm:justify-between">
        <p class="wrap-anywhere">© {{ year }} {{ settings.name }} <span class="ml-2 rounded-control border border-line px-1.5 py-0.5 font-mono text-2xs" :title="t('system.frontendVersion')">{{ FRONTEND_VERSION.toUpperCase() }}</span></p>
        <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
          <a href="https://github.com/xinghai-osc/xinghai-router" target="_blank" rel="noopener noreferrer" class="inline-flex min-h-11 items-center rounded-control transition-colors duration-150 ease-out hover:text-clay">
            {{ t('site.footerOpenSource') }}<ArrowUpRight class="ml-1 size-3.5" aria-hidden="true" />
          </a>
          <p class="text-2xs">{{ t('site.footerCompat') }}</p>
          <a href="#site-top" class="toolbar-trigger ml-auto" :aria-label="t('common.backToTop')" :title="t('common.backToTop')"><ArrowUp class="size-4" aria-hidden="true" /></a>
        </div>
      </div>
    </div>
  </footer>
</template>
