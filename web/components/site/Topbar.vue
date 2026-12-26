<script setup lang="ts">
import { useMediaQuery } from '@vueuse/core'
import { ArrowUpRight, ChevronRight, Menu, Megaphone } from 'lucide-vue-next'
import { publicLinks } from '~/src/public-nav'

const { settings } = useSiteSettings()
const { account } = useAccount()
const { t } = useI18n()
const route = useRoute()
const open = ref(false)
const desktop = useMediaQuery('(min-width: 1024px)')
const accountName = computed(() => account.value?.name?.trim() || account.value?.email?.trim() || '')
const accountInitial = computed(() => accountName.value.slice(0, 1).toUpperCase() || '?')
const authPage = computed(() => route.path.startsWith('/auth'))

watch(() => route.fullPath, () => { open.value = false })
watch(desktop, (value) => { if (value) open.value = false })
</script>

<template>
  <div v-if="settings.announcement" class="border-b border-line bg-clay-soft text-clay">
    <div class="shell flex items-start justify-center gap-2 py-2 text-[13px] leading-5 wrap-anywhere">
      <Megaphone class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
      {{ settings.announcement }}
    </div>
  </div>
  <header class="site-topbar sticky top-0 z-40 shrink-0 border-b border-line bg-paper">
    <div class="shell flex min-h-16 items-center justify-between gap-3 py-2 xl:gap-8">
      <SiteLogo :name="settings.name" :icon-url="settings.icon_url" class="min-h-11" />
      <nav class="mr-auto hidden shrink-0 items-center gap-0.5 lg:flex xl:gap-1" :aria-label="t('common.menu')">
        <NuxtLink
          v-for="link in publicLinks"
          :key="link.to"
          :to="link.to"
          :class="link.to === '/models' && route.path.startsWith('/models/') && 'bg-clay-soft text-clay!'"
          class="inline-flex min-h-10 items-center rounded-control px-2.5 text-sm font-medium whitespace-nowrap text-muted transition-colors duration-150 ease-out hover:bg-sunken hover:text-ink aria-[current=page]:bg-clay-soft aria-[current=page]:text-clay xl:px-3"
        >{{ t(link.key) }}</NuxtLink>
      </nav>
      <div class="flex shrink-0 items-center gap-1 sm:gap-2">
        <div class="hidden items-center sm:flex" :class="!authPage && 'mr-1 border-r border-line pr-3'">
          <SiteLocaleToggle />
          <SiteThemeToggle />
        </div>
        <NuxtLink
          v-if="account"
          to="/console"
          class="inline-flex min-h-10 max-w-40 items-center gap-2 rounded-control px-2 text-sm font-medium text-ink transition-colors duration-150 ease-out hover:bg-sunken"
          :aria-label="t('common.openConsole')"
          :title="accountName"
        >
          <img v-if="account.avatar_url" :src="account.avatar_url" alt="" class="size-7 shrink-0 rounded-full object-cover">
          <span v-else class="flex size-7 shrink-0 items-center justify-center rounded-full bg-clay-soft text-xs font-semibold text-clay">{{ accountInitial }}</span>
          <span class="hidden truncate sm:block">{{ t('common.console') }}</span>
          <ArrowUpRight class="hidden size-4 shrink-0 text-muted sm:block" aria-hidden="true" />
        </NuxtLink>
        <template v-else-if="!authPage">
          <UiButton to="/auth" variant="ghost" size="sm" class="hidden min-h-10 sm:inline-flex">{{ t('common.signIn') }}</UiButton>
          <UiButton to="/auth?mode=register" size="sm" class="min-h-10 px-3.5">{{ t('common.getStarted') }}</UiButton>
        </template>
        <button type="button" class="toolbar-trigger lg:hidden" :aria-expanded="open" aria-haspopup="dialog" :aria-label="t('common.openNav')" @click="open = true">
          <Menu class="size-5" aria-hidden="true" />
        </button>
      </div>
    </div>
    <UiSlidePanel v-model:open="open" size="sm" :title="t('common.menu')">
      <nav class="grid gap-1" :aria-label="t('common.menu')">
        <NuxtLink
          v-for="link in publicLinks"
          :key="link.to"
          :to="link.to"
          :class="link.to === '/models' && route.path.startsWith('/models/') && 'bg-clay-soft text-clay!'"
          class="flex min-h-12 items-center gap-3 rounded-control px-3 text-sm font-medium text-ink transition-colors duration-150 ease-out hover:bg-sunken aria-[current=page]:bg-clay-soft aria-[current=page]:text-clay"
          @click="open = false"
        >
          <component :is="link.icon" class="size-[18px]" aria-hidden="true" />
          {{ t(link.key) }}
          <ChevronRight class="ml-auto size-4 text-faint" aria-hidden="true" />
        </NuxtLink>
      </nav>
      <div class="mt-4 flex items-center justify-between border-t border-line py-3">
        <SiteLocaleToggle />
        <SiteThemeToggle />
      </div>
      <template #footer>
        <UiButton v-if="account" to="/console" block>{{ t('common.openConsole') }}</UiButton>
        <template v-else>
          <UiButton to="/auth" variant="secondary" class="flex-1" @click="open = false">{{ t('common.signIn') }}</UiButton>
          <UiButton to="/auth?mode=register" class="flex-1" @click="open = false">{{ t('common.signUp') }}</UiButton>
        </template>
      </template>
    </UiSlidePanel>
  </header>
</template>
