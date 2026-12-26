<script setup lang="ts">
import { DEFAULT_THEME_MODE, DEFAULT_THEME_PRESET, NO_FLASH_THEME } from '~/composables/useTheme'
import { clearLegacySession, setReauthenticationHandler } from '~/src/api'
import { BRAND_ICON_URL } from '~/src/frontend-version'

const { settings, loadSiteSettings } = useSiteSettings()
const { locale, t } = useI18n()
const { loadAccount, loaded: accountLoaded, sessionScope, error: accountError } = useAccount()
const { accepted: legalAccepted, ready: legalReady, failed: legalCheckFailed, check: checkLegalConsent } = useLegalConsent()
const router = useRouter()
const mounted = ref(false)
const legalPage = computed(() => /^\/(terms|privacy)\/?$/.test(router.currentRoute.value.path))
const maintenanceMode = computed(() => settings.value.maintenance_mode && !router.currentRoute.value.path.startsWith('/console'))
const canUseSite = computed(() => !mounted.value || legalPage.value || legalAccepted.value || maintenanceMode.value)

watch([accountLoaded, sessionScope], () => {
  if (import.meta.client) void checkLegalConsent()
})
const { pageKey: workspacePageKey } = useWorkspace()
const { request: requestReauthentication, cancel: cancelReauthentication } = useReauthentication()

if (import.meta.client) {
  clearLegacySession()
  setReauthenticationHandler(requestReauthentication)
}

onBeforeUnmount(() => {
  setReauthenticationHandler(null)
  cancelReauthentication()
})

useServerHead({
  htmlAttrs: { 'data-theme': DEFAULT_THEME_MODE, 'data-preset': DEFAULT_THEME_PRESET },
  script: [{ innerHTML: NO_FLASH_THEME, tagPosition: 'head', tagPriority: 'critical' }],
})

useHead({
  htmlAttrs: { lang: computed(() => locale.value === 'en' ? 'en' : locale.value === 'zh-Hant' ? 'zh-TW' : 'zh-CN') },
  link: [{ rel: 'icon', type: 'image/svg+xml', href: computed(() => settings.value.icon_url || BRAND_ICON_URL) }],
  meta: [{ name: 'color-scheme', content: 'light dark' }],
})

const { initializeTheme } = useTheme()
const { initializeLocale } = useI18n()

onMounted(() => {
  mounted.value = true
  void checkLegalConsent()
  initializeTheme()
  initializeLocale()
  loadSiteSettings()
  loadAccount()
})
</script>

<template>
  <NuxtLoadingIndicator color="var(--clay)" error-color="var(--danger)" :height="3" :throttle="120" />
  <NuxtLayout v-if="canUseSite">
    <div v-if="maintenanceMode" class="shell flex min-h-[65dvh] items-center justify-center py-16">
      <div class="w-full max-w-xl rounded-card border border-line bg-surface p-6 text-center sm:p-8">
        <h1 class="display text-3xl text-ink">{{ t('system.maintenanceTitle') }}</h1>
        <p class="mt-3 text-muted">{{ t('system.maintenanceBody') }}</p>
      </div>
    </div>
    <NuxtPage v-else :page-key="route => route.path.startsWith('/console') ? `${route.path}:${workspacePageKey}` : route.path" />
  </NuxtLayout>
  <div v-else-if="!legalReady && !legalCheckFailed && !accountError" role="status" class="flex min-h-dvh flex-col items-center justify-center gap-4 px-6 text-center text-sm text-muted">
    <span class="size-8 animate-spin rounded-full border-2 border-line border-t-clay" aria-hidden="true" />
    {{ t('site.consentLoading') }}
  </div>
  <ClientOnly>
    <SiteLegalConsentDialog v-if="!maintenanceMode && !legalPage && ((legalReady && !legalAccepted) || legalCheckFailed || accountError)" />
    <SessionReauthenticationDialog />
  </ClientOnly>
</template>
