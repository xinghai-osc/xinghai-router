<script setup lang="ts">
import { Lock, ScrollText } from 'lucide-vue-next'
import { ApiError, endpoints, type PublicActivityItem } from '~/src/api'
import { formatDateTime, formatNumber } from '~/src/format'

const { t } = useI18n()
const { settings } = useSiteSettings()

usePageSeo({
  title: () => `${t('site.activityMetaTitle')} · ${settings.value.name}`,
  description: () => t('site.activityMetaDescription'),
  noindex: true,
})

const data = ref<PublicActivityItem[]>([])
const pending = ref(true)
const failure = ref('')
const { authenticated: signedIn, error: accountError, loadAccount } = useAccount()

async function load() {
  pending.value = true
  failure.value = ''
  try {
    await loadAccount()
    if (accountError.value) {
      failure.value = accountError.value
      return
    }
    if (!signedIn.value) return
    const res = await endpoints.getPublicActivity()
    if (signedIn.value) data.value = res.data
  } catch (cause) {
    if (!(cause instanceof ApiError && cause.status === 401)) {
      failure.value = cause instanceof Error ? cause.message : t('common.loadFailed')
    }
  } finally {
    pending.value = false
  }
}

const statusTone = (code: number): 'danger' | 'warn' | 'success' =>
  code >= 400 ? 'danger' : code >= 300 ? 'warn' : 'success'

onMounted(load)
</script>

<template>
  <div>
    <section class="shell pt-9 pb-6 md:pt-12 md:pb-8">
      <div class="flex flex-wrap items-end justify-between gap-4">
        <div class="max-w-2xl space-y-2">
        <h1 class="display text-3xl text-ink md:text-4xl">{{ t('site.activityTitle') }}</h1>
        <p class="text-sm leading-6 text-muted">{{ t('site.activityLead') }}</p>
        </div>
        <UiButton v-if="signedIn" variant="secondary" :loading="pending" @click="load">{{ t('common.refresh') }}</UiButton>
      </div>
    </section>

    <section class="shell pb-24">
      <UiAlert v-if="failure" tone="danger" :title="t('site.activityErrorTitle')">
        {{ failure }}
        <UiButton variant="link" size="sm" class="ml-1 h-auto p-0" @click="load">{{ t('common.retry') }}</UiButton>
      </UiAlert>

      <div v-else-if="pending && !data.length" class="rounded-card border border-line bg-surface p-5">
        <UiSkeleton :rows="8" />
      </div>

      <UiEmptyState
        v-else-if="!signedIn"
        class="rounded-card border border-line bg-surface"
        :icon="Lock"
        :title="t('site.activitySignInTitle')"
        :description="t('site.activitySignInBody')"
      >
        <UiButton to="/auth" size="sm">{{ t('common.signIn') }}</UiButton>
      </UiEmptyState>

      <UiEmptyState
        v-else-if="!data.length"
        class="rounded-card border border-line bg-surface"
        :icon="ScrollText"
        :title="t('site.activityEmptyTitle')"
        :description="t('site.activityEmptyBody')"
      />

      <div v-else :aria-busy="pending">
        <UiTable dense>
          <thead>
            <tr>
              <th>{{ t('admin.time') }}</th>
              <th>{{ t('admin.model') }}</th>
              <th>{{ t('common.status') }}</th>
              <th class="num">{{ t('admin.statPromptTokens') }}</th>
              <th class="num">{{ t('admin.statCompletionTokens') }}</th>
              <th class="num">{{ t('admin.statTotalTokens') }}</th>
               <th class="num">{{ t('admin.firstToken') }}</th>
               <th class="num">{{ t('admin.duration') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="log in data" :key="`${log.model}-${log.created_at}`">
              <td class="whitespace-nowrap text-muted">{{ formatDateTime(log.created_at) }}</td>
              <td class="font-medium text-ink">{{ log.model }}</td>
              <td><UiBadge :tone="statusTone(log.status_code)">{{ log.status_code }}</UiBadge></td>
              <td class="num">{{ formatNumber(log.prompt_tokens) }}</td>
              <td class="num">{{ formatNumber(log.completion_tokens) }}</td>
              <td class="num">{{ formatNumber(log.total_tokens) }}</td>
              <td class="num">{{ log.first_token_ms == null ? t('common.none') : t('admin.firstTokenMs', { value: log.first_token_ms }) }}</td>
               <td class="num">{{ t('admin.durationMs', { value: log.duration_ms }) }}</td>
            </tr>
          </tbody>
        </UiTable>
      </div>
    </section>
  </div>
</template>
