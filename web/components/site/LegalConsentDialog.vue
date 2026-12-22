<script setup lang="ts">
import { ArrowUpRight, FileText, ShieldCheck } from 'lucide-vue-next'
import { DialogContent, DialogDescription, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from 'reka-ui'

const { t } = useI18n()
const { ready, busy, failed, accept, retry } = useLegalConsent()
const { error: accountError } = useAccount()
const { settings } = useSiteSettings()
const agreed = ref(false)
const declined = ref(false)
</script>

<template>
  <DialogRoot :open="true">
    <DialogPortal>
      <DialogOverlay class="fixed inset-0 z-[100] bg-paper" />
      <DialogContent
        class="fixed top-1/2 left-1/2 z-[100] max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 space-y-4 overflow-y-auto overscroll-contain rounded-card border border-line bg-surface p-5 shadow-pop focus:outline-none sm:p-7"
        @escape-key-down.prevent
        @pointer-down-outside.prevent
        @interact-outside.prevent
      >
        <div class="flex min-w-0 items-center gap-2 border-b border-line pb-4 text-base font-semibold">
          <img v-if="settings.icon_url" :src="settings.icon_url" alt="" class="size-7 rounded-control object-cover">
          <ShieldCheck v-else class="size-6 shrink-0 text-clay" aria-hidden="true" />
          <span class="truncate">{{ settings.name }}</span>
          <SiteLocaleToggle class="ml-auto" />
        </div>
        <div class="space-y-2">
          <DialogTitle class="text-xl font-semibold tracking-tight text-ink">{{ t('site.consentTitle') }}</DialogTitle>
          <DialogDescription class="text-sm leading-6 text-muted">{{ t('site.consentDescription') }}</DialogDescription>
        </div>
        <div class="grid gap-2 sm:grid-cols-2">
          <NuxtLink v-for="item in ['terms', 'privacy']" :key="item" :to="`/${item}`" class="flex min-h-11 items-center gap-2 rounded-control border border-line px-3 text-sm font-medium text-clay transition-colors duration-150 ease-out hover:bg-clay-soft">
            <FileText class="size-4 shrink-0" aria-hidden="true" />{{ t(`nav.${item}`) }}<ArrowUpRight class="ml-auto size-4 shrink-0" aria-hidden="true" />
          </NuxtLink>
        </div>
        <UiAlert v-if="failed || accountError" tone="danger">{{ t('site.consentError') }}</UiAlert>
        <template v-if="declined">
          <p class="text-sm text-muted">{{ t('site.consentDeclined') }}</p>
          <UiButton @click="declined = false">{{ t('site.consentReview') }}</UiButton>
        </template>
        <template v-else-if="ready">
          <UiCheckbox v-model="agreed" :disabled="busy" :label="t('site.consentCheckbox')" />
          <div class="flex flex-wrap justify-end gap-2 border-t border-line pt-4">
            <UiButton variant="secondary" :disabled="busy" @click="declined = true; agreed = false">{{ t('site.consentDecline') }}</UiButton>
            <UiButton :disabled="!agreed || busy" :loading="busy" @click="accept">{{ t('site.consentAccept') }}</UiButton>
          </div>
        </template>
        <UiButton v-else-if="failed || accountError" :loading="busy" @click="retry">{{ t('site.consentRetry') }}</UiButton>
        <p v-else role="status" class="text-sm text-muted">{{ t('site.consentLoading') }}</p>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
