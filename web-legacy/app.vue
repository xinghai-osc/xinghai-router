<script setup lang="ts">
import { DEFAULT_THEME_MODE, DEFAULT_THEME_PRESET, MODE_STORAGE_KEY, PRESET_STORAGE_KEY, THEME_PRESETS } from '~/composables/useTheme'
import { clearLegacySession, setReauthenticationHandler } from '~/src/api'
import { BRAND_ICON_URL } from '~/src/frontend-version'

const noFlashTheme = `(()=>{const d=document.documentElement;try{const m=localStorage.getItem('${MODE_STORAGE_KEY}'),p=localStorage.getItem('${PRESET_STORAGE_KEY}');d.dataset.theme=m==='dark'||m==='light'?m:'${DEFAULT_THEME_MODE}';d.dataset.preset=${JSON.stringify(THEME_PRESETS.map(preset => preset.value))}.includes(p)?p:'${DEFAULT_THEME_PRESET}'}catch(e){d.dataset.theme='${DEFAULT_THEME_MODE}';d.dataset.preset='${DEFAULT_THEME_PRESET}'}})()`
const { settings, loadSiteSettings } = useSiteSettings()
const { locale, t } = useI18n()
const { loadAccount, loaded: accountLoaded, sessionScope, error: accountError } = useAccount()
const { accepted: legalAccepted, ready: legalReady, failed: legalCheckFailed, check: checkLegalConsent } = useLegalConsent()
const router = useRouter()
const mounted = ref(false)
const legalPage = computed(() => /^\/(terms|privacy)\/?$/.test(router.currentRoute.value.path))
const canUseSite = computed(() => !mounted.value || legalPage.value || legalAccepted.value)
const maintenanceMode = computed(() => settings.value.maintenance_mode && !router.currentRoute.value.path.startsWith('/console'))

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

useHead({
  htmlAttrs: { lang: computed(() => locale.value === 'en' ? 'en' : locale.value === 'zh-Hant' ? 'zh-TW' : 'zh-CN') },
  link: [{ rel: 'icon', type: 'image/svg+xml', href: computed(() => settings.value.icon_url || BRAND_ICON_URL) }],
  script: [{ innerHTML: noFlashTheme, tagPosition: 'head' }],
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
    <div v-if="maintenanceMode" class="flex min-h-dvh items-center justify-center bg-paper px-6 py-16"><div class="w-full max-w-xl rounded-card border border-line bg-surface p-8 text-center"><h1 class="display text-3xl text-ink">{{ t('system.maintenanceTitle') }}</h1><p class="mt-3 text-muted">{{ t('system.maintenanceBody') }}</p></div></div>
    <NuxtPage v-else :page-key="route => route.path.startsWith('/console') ? `${route.path}:${workspacePageKey}` : route.path" />
  </NuxtLayout>
  <ClientOnly>
    <SiteLegalConsentDialog v-if="!maintenanceMode && !legalPage && ((legalReady && !legalAccepted) || legalCheckFailed || accountError)" />
    <SessionReauthenticationDialog />
  </ClientOnly>
</template>
