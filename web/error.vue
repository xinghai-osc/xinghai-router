<script setup lang="ts">
import type { NuxtError } from '#app'
import { ArrowLeft, RefreshCw } from 'lucide-vue-next'
import { DEFAULT_THEME_MODE, DEFAULT_THEME_PRESET, NO_FLASH_THEME } from '~/composables/useTheme'

const props = defineProps<{ error: NuxtError }>()
const { t, initializeLocale } = useI18n()
const { initializeTheme } = useTheme()
const missing = computed(() => props.error.statusCode === 404)
const title = computed(() => t(missing.value ? 'common.pageNotFound' : 'common.error'))

useServerHead({
  htmlAttrs: { 'data-theme': DEFAULT_THEME_MODE, 'data-preset': DEFAULT_THEME_PRESET },
  script: [{ innerHTML: NO_FLASH_THEME, tagPosition: 'head', tagPriority: 'critical' }],
})
useHead({ title, meta: [{ name: 'robots', content: 'noindex' }] })
onMounted(() => {
  initializeTheme()
  initializeLocale()
})
</script>

<template>
  <main class="shell flex min-h-dvh flex-col items-center justify-center gap-4 py-12 text-center">
    <p class="numeric text-sm text-clay">{{ error.statusCode }}</p>
    <h1 class="display text-3xl sm:text-4xl">{{ title }}</h1>
    <p class="max-w-md text-muted">{{ t(missing ? 'common.pageNotFoundHint' : 'common.pageFailedHint') }}</p>
    <div class="mt-2 flex flex-wrap justify-center gap-3">
      <UiButton :variant="missing ? 'primary' : 'secondary'" @click="clearError({ redirect: '/' })">
        <ArrowLeft class="size-4" aria-hidden="true" />{{ t('common.home') }}
      </UiButton>
      <UiButton v-if="!missing" @click="reloadNuxtApp({ force: true })">
        <RefreshCw class="size-4" aria-hidden="true" />{{ t('common.retry') }}
      </UiButton>
    </div>
  </main>
</template>
