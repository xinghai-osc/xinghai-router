<script setup lang="ts">
import { endpoints, type Rankings, type RankingPeriod } from '~/src/api'
import { formatCompact, formatDateTime, formatNumber } from '~/src/format'

const { t } = useI18n()
const { settings } = useSiteSettings()

usePageSeo({
  title: () => `${t('site.rkMetaTitle')} · ${settings.value.name}`,
  description: () => t('site.rkMetaDescription'),
})

const PERIODS: { value: RankingPeriod; labelKey: string }[] = [
  { value: 'today', labelKey: 'site.rkPeriodToday' },
  { value: 'week', labelKey: 'site.rkPeriodWeek' },
  { value: 'month', labelKey: 'site.rkPeriodMonth' },
  { value: 'year', labelKey: 'site.rkPeriodYear' },
]

const period = ref<RankingPeriod>('week')
const tab = ref('models')
const rankings = ref<Rankings | null>(null)
const pending = ref(false)
const failure = ref('')
const loaded = ref(false)
let requestId = 0

async function load() {
  const currentRequestId = ++requestId
  const requestedPeriod = period.value
  pending.value = true
  failure.value = ''
  try {
    const next = await endpoints.getPublicRankings(requestedPeriod)
    if (currentRequestId !== requestId) return
    rankings.value = next
    loaded.value = true
  } catch (cause) {
    if (currentRequestId !== requestId) return
    failure.value = cause instanceof Error ? cause.message : t('common.loadFailed')
  } finally {
    if (currentRequestId === requestId) pending.value = false
  }
}

const tabs = computed(() => [
  { value: 'models', label: t('site.rkTabModels'), count: rankings.value?.models.length ?? 0 },
  { value: 'vendors', label: t('site.rkTabVendors'), count: rankings.value?.vendors.length ?? 0 },
  { value: 'users', label: t('site.rkTabUsers'), count: rankings.value?.users.length ?? 0 },
])

const stats = computed(() => [
  { key: 'site.rkTotalTokens', value: formatCompact(rankings.value?.total_tokens ?? 0) },
  { key: 'site.rkRankedModels', value: formatNumber(rankings.value?.models.length ?? 0) },
])

const hasTraffic = computed(() => Boolean(rankings.value && rankings.value.models.length > 0))

watch(period, load)
onMounted(load)
</script>

<template>
  <div>
    <section class="shell pt-9 pb-6 md:pt-12 md:pb-8">
      <div class="flex flex-wrap items-end justify-between gap-6">
        <div class="max-w-2xl space-y-2">
          <h1 class="display text-3xl text-ink md:text-4xl">{{ t('site.rkTitle') }}</h1>
          <p class="text-sm leading-6 text-muted">{{ t('site.rkLead') }}</p>
        </div>

        <div
          class="grid w-full grid-cols-4 items-stretch gap-1 rounded-control border border-line bg-surface p-1 sm:w-auto"
          role="group"
          :aria-label="t('site.rkPeriodLabel')"
        >
          <button
            v-for="item in PERIODS"
            :key="item.value"
            type="button"
            :class="[
              'min-h-9 rounded-control px-1 text-xs font-medium transition-colors duration-150 ease-out sm:px-3 sm:text-[13px]',
              period === item.value ? 'bg-clay-soft text-clay' : 'text-muted hover:text-ink',
            ]"
            :aria-pressed="period === item.value"
            @click="period = item.value"
          >{{ t(item.labelKey) }}</button>
        </div>
      </div>
    </section>

    <section class="shell pb-24">
      <UiAlert v-if="failure" tone="danger" :title="t('site.rkErrorTitle')">
        {{ failure }}
        <UiButton variant="link" size="sm" class="ml-1 h-auto p-0" @click="load">{{ t('common.retry') }}</UiButton>
      </UiAlert>

      <div v-else-if="!loaded || pending" class="space-y-6">
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
          <div v-for="index in 3" :key="index" class="rounded-card border border-line bg-surface p-5 max-sm:last:col-span-2">
            <UiSkeleton :rows="2" />
          </div>
        </div>
        <div class="rounded-card border border-line bg-surface p-5">
          <UiSkeleton :rows="8" />
        </div>
      </div>

      <UiEmptyState
        v-else-if="!hasTraffic"
        class="rounded-card border border-line bg-surface"
        :title="t('site.rkEmptyTitle')"
        :description="t('site.rkEmptyBody')"
      />

      <template v-else-if="rankings">
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
          <div v-for="item in stats" :key="item.key" class="rounded-card border border-line bg-surface px-5 py-4">
            <p class="text-xs text-muted">{{ t(item.key) }}</p>
            <p class="numeric mt-1 text-2xl text-ink">{{ item.value }}</p>
          </div>
          <div class="col-span-2 flex flex-wrap items-center justify-between gap-2 rounded-card border border-line bg-surface px-5 py-3 sm:col-span-1 sm:block sm:py-4">
            <p class="text-xs text-muted">{{ t('common.updatedAt') }}</p>
            <p class="mt-1 text-sm text-muted">
              {{ formatDateTime(rankings.updated_at) }}
            </p>
          </div>
        </div>

        <UiTabs v-model="tab" :items="tabs" class="mt-6">
          <div class="pt-3">
            <RankingsModelTable v-if="tab === 'models'" :rows="rankings.models" />

            <template v-else-if="tab === 'vendors'">
              <RankingsVendorTable v-if="rankings.vendors.length" :rows="rankings.vendors" />
              <UiEmptyState v-else :title="t('common.empty')" />
            </template>

            <template v-else>
              <UiEmptyState
                v-if="!rankings.users.length"
                class="rounded-card border border-line bg-surface"
                :title="t('site.rkUsersEmptyTitle')"
                :description="t('site.rkUsersEmptyBody')"
              />
              <div v-else class="space-y-3">
                <RankingsUserTable :rows="rankings.users" />
                <p class="text-xs text-muted">{{ t('site.rkPrivacyNote') }}</p>
              </div>
            </template>
          </div>
        </UiTabs>

        <div class="mt-10 grid gap-4 md:grid-cols-2">
          <RankingsMoverList
            :rows="rankings.top_movers"
            direction="up"
            :title="t('site.rkMoversTitle')"
            :description="t('site.rkMoversLead')"
          />
          <RankingsMoverList
            :rows="rankings.top_droppers"
            direction="down"
            :title="t('site.rkDroppersTitle')"
            :description="t('site.rkDroppersLead')"
          />
        </div>
      </template>
    </section>
  </div>
</template>
