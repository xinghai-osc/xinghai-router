<script setup lang="ts">
import { Activity, ArrowRight, KeyRound, Lock, ReceiptText, RefreshCw, Wallet } from 'lucide-vue-next'
import { endpoints, type DailyUsageRecord } from '~/src/api'
import { formatCompact, formatMoney, formatNumber } from '~/src/format'
import { dayKey, usageWindow, type ChartPeriod } from '~/components/console/overview/-usage'

definePageMeta({ layout: 'console', middleware: 'console-auth' })

const periods = [7, 14] as const
const period = ref<ChartPeriod>(14)
const HEATMAP_WEEKS = 53
const HEATMAP_DAYS = HEATMAP_WEEKS * 7

const { t, locale } = useI18n()
const { account, error: accountError, loadAccount } = useAccount()
const { current: workspace } = useWorkspace()
const { settings } = useSiteSettings()
const mounted = ref(false)
onMounted(() => { mounted.value = true })

const accountName = computed(() => account.value?.name?.trim() || account.value?.email || '')
useHead({ title: () => `${t('console.overviewTitle')} · ${settings.value.name}` })

const { data: dailyUsage, pending, error, refresh: refreshDaily } = useResource(
  async () => {
    const asOf = new Date()
    const result = await endpoints.getAccountUsageDaily(14, -asOf.getTimezoneOffset())
    return { ...result, asOf }
  },
  { data: [] as DailyUsageRecord[], asOf: new Date() },
)
const daily = computed(() => usageWindow(dailyUsage.value.data, period.value, dailyUsage.value.asOf))
const today = computed(() => daily.value[daily.value.length - 1]!)
const dailyTokensTotal = computed(() => daily.value.reduce((sum, point) => sum + point.total, 0))
const dateCaption = computed(() => new Intl.DateTimeFormat(locale.value, { dateStyle: 'full' }).format(dailyUsage.value.asOf))

const { data: heatmapUsage, pending: heatmapPending, error: heatmapError, refresh: refreshHeatmap } = useResource(
  () => endpoints.getAccountUsageDaily(400, -new Date().getTimezoneOffset()),
  { data: [] as DailyUsageRecord[] },
  { immediate: false },
)
const { target: heatmapTarget, started: heatmapStarted } = useDeferredLoad(() => { void refreshHeatmap() }, { rootMargin: '240px 0px' })

const { data: summary, pending: summaryPending, error: summaryError, refresh: refreshSummary } = useResource(
  () => endpoints.getAccountUsageSummary(),
  { requests: 0, tokens: 0, cost: '0' },
)
const monthlyMetrics = computed(() => [
  { label: t('console.periodRequests'), hint: t('console.overviewRequestsHint'), value: formatNumber(summary.value.requests) },
  { label: t('console.periodTokens'), hint: t('console.overviewTokensHint'), value: formatCompact(summary.value.tokens) },
  { label: t('console.periodSpend'), hint: t('console.overviewSpendHint'), value: formatMoney(summary.value.cost) },
])
const funds = computed(() => [
  { label: t('console.balance'), hint: t('console.balanceHint'), icon: Wallet, value: account.value?.balance },
  { label: t('console.reserved'), hint: t('console.reservedHint'), icon: Lock, value: account.value?.reserved },
  { label: t('console.pendingSettlement'), hint: t('console.pendingSettlementHint'), icon: ReceiptText, value: account.value?.pending_settlement },
])

const dashboardRefreshing = ref(false)
async function refreshDashboard() {
  if (dashboardRefreshing.value) return
  dashboardRefreshing.value = true
  try {
    await Promise.all([loadAccount(true), refreshDaily(), refreshSummary(), refreshHeatmap()])
  } finally {
    dashboardRefreshing.value = false
  }
}

const origin = useRequestURL().origin
const endpointUrls = computed(() => {
  const configured = settings.value.api_base_urls ?? []
  if (configured.length) return configured.map(base => `${base.replace(/\/+$/, '')}/api/v1`)
  return [`${origin}/api/v1`]
})
const endpointUrl = computed(() => endpointUrls.value.join('\n'))

const heatmapDateFormatter = computed(() => new Intl.DateTimeFormat(locale.value, { year: 'numeric', month: 'short', day: 'numeric' }))
const heatmap = computed(() => {
  const end = new Date()
  end.setHours(0, 0, 0, 0)
  end.setDate(end.getDate() + (6 - end.getDay()))
  const buckets = new Map(heatmapUsage.value.data.map(record => [record.day, record.requests]))
  return Array.from({ length: HEATMAP_DAYS }, (_, index) => {
    const date = new Date(end)
    date.setDate(date.getDate() - (HEATMAP_DAYS - 1) + index)
    const key = dayKey(date)
    return { key, date: key, label: heatmapDateFormatter.value.format(date), requests: buckets.get(key) ?? 0 }
  })
})
const heatmapTotal = computed(() => heatmap.value.reduce((sum, point) => sum + point.requests, 0))
const heatmapActiveDays = computed(() => heatmap.value.filter(point => point.requests > 0).length)

const quickLinks = computed(() => [
  { to: '/console/keys?create=1', icon: KeyRound, title: t('console.quickCreateKey'), hint: t('console.quickCreateKeyHint') },
  { to: '/console/wallet', icon: Wallet, title: t('console.quickTopUp'), hint: t('console.quickTopUpHint') },
  { to: '/console/usage', icon: Activity, title: t('console.quickUsage'), hint: t('console.quickUsageHint') },
  { to: '/console/ledger', icon: ReceiptText, title: t('console.quickLedger'), hint: t('console.quickLedgerHint') },
])
</script>

<template>
  <div class="console-overview min-w-0 space-y-5">
    <header class="flex flex-wrap items-end justify-between gap-4">
      <div class="min-w-0">
        <p class="text-xs font-medium text-muted [overflow-wrap:anywhere]">{{ accountName ? t('console.overviewWelcome', { name: accountName }) : t('console.overviewWelcomeFallback') }}</p>
        <h1 class="mt-1 text-3xl leading-tight font-semibold tracking-tight text-ink sm:text-4xl">{{ t('console.overviewTitle') }}</h1>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <time v-if="mounted" class="numeric mr-1 text-xs text-muted" :datetime="today.day">{{ dateCaption }}</time>
        <UiButton size="sm" variant="ghost" :loading="dashboardRefreshing" :aria-label="t('console.overviewRefresh')" @click="refreshDashboard">
          <RefreshCw class="size-4" aria-hidden="true" />{{ t('console.overviewRefresh') }}
        </UiButton>
      </div>
    </header>

    <section class="hero overflow-hidden rounded-card border border-line-strong bg-surface" :aria-label="t('console.overviewStats')">
      <div class="hero-readout relative isolate overflow-hidden px-5 py-6 sm:px-7 sm:py-8">
        <ConsoleOverviewTide />
        <div class="relative flex flex-wrap items-start justify-between gap-x-6 gap-y-2">
          <h2 class="flex items-center gap-2 text-sm font-semibold text-ink sm:text-base"><Activity class="size-4 text-clay" aria-hidden="true" />{{ t('console.overviewTodayRequests') }}</h2>
          <span v-if="workspace" class="max-w-full rounded-full border border-line-strong bg-surface px-3 py-1 text-2xs font-medium text-muted [overflow-wrap:anywhere]">{{ t('console.workspaceActive', { name: workspace.name }) }}</span>
        </div>
        <div class="relative mt-2" :aria-busy="!mounted || pending">
          <UiSkeleton v-if="!mounted || pending" class="h-16 w-48 max-w-full" />
          <p v-else class="readout font-medium text-ink tabular-nums [overflow-wrap:anywhere]">{{ error ? t('console.overviewUnavailable') : formatNumber(today.requests) }}</p>
          <p class="mt-2 flex flex-wrap items-baseline gap-x-2 text-xs text-muted">
            {{ t('console.overviewTodayTokens') }}
            <span v-if="mounted && !pending" class="numeric font-semibold text-ink">{{ error ? t('console.overviewUnavailable') : formatNumber(today.total) }}</span>
          </p>
        </div>
      </div>
      <div class="border-t border-line bg-sunken/50 px-5 py-4 sm:px-7">
        <dl class="grid grid-cols-3 gap-2 divide-x divide-line sm:gap-4" :aria-busy="!mounted || summaryPending">
          <div v-for="metric in monthlyMetrics" :key="metric.label" class="min-w-0 pr-1" :title="metric.hint">
            <dt class="text-2xs text-muted sm:text-xs">{{ metric.label }}</dt>
            <dd class="numeric mt-1 text-base font-medium tracking-tight text-ink [overflow-wrap:anywhere] sm:text-2xl">
              <UiSkeleton v-if="!mounted || summaryPending" class="h-7 w-24 max-w-full" />
              <template v-else>{{ summaryError ? t('console.overviewUnavailable') : metric.value }}</template>
            </dd>
          </div>
        </dl>
        <UiAlert v-if="summaryError" class="mt-3" tone="danger" :title="t('console.overviewSummaryError')">
          <p class="[overflow-wrap:anywhere]">{{ summaryError }}</p>
          <UiButton class="mt-2" variant="secondary" size="sm" @click="refreshSummary()">{{ t('console.overviewRetry') }}</UiButton>
        </UiAlert>
      </div>
    </section>

    <div class="grid items-start gap-5 xl:grid-cols-[minmax(0,1.64fr)_minmax(17rem,1fr)]">
      <UiCard class="overview-panel" :title="t('console.dailyTokens')">
        <template #actions>
          <div class="flex rounded-control border border-line bg-sunken p-0.5" role="group" :aria-label="t('console.overviewChartRange')">
            <button v-for="days in periods" :key="days" type="button" class="rounded-lg px-3 py-1.5 text-xs font-medium focus-visible:outline-2 focus-visible:outline-clay" :class="period === days ? 'bg-surface text-ink' : 'text-muted hover:text-ink'" :aria-pressed="period === days" @click="period = days">
              {{ t('console.overviewDays', { days }) }}
            </button>
          </div>
        </template>
        <div v-if="!mounted || pending" class="min-h-52" aria-busy="true"><UiSkeleton :rows="5" /></div>
        <UiAlert v-else-if="error" tone="danger" :title="t('console.overviewDailyError')">
          <p class="[overflow-wrap:anywhere]">{{ error }}</p>
          <UiButton class="mt-3" variant="secondary" size="sm" @click="refreshDaily()">{{ t('console.overviewRetry') }}</UiButton>
        </UiAlert>
        <UiEmptyState v-else-if="dailyTokensTotal === 0" :icon="Activity" :title="t('console.chartEmptyTitle')" :description="t('console.chartEmptyBody', { days: period })">
          <UiButton to="/console/keys?create=1" variant="secondary" size="sm">{{ t('console.createKey') }}</UiButton>
        </UiEmptyState>
        <div v-else class="space-y-3">
          <div aria-live="polite" aria-atomic="true">
            <p class="text-xs text-muted">{{ t('console.overviewChartTotal', { days: period }) }}</p>
            <p class="numeric mt-1 text-3xl font-medium tracking-tight text-ink [overflow-wrap:anywhere]">{{ formatNumber(dailyTokensTotal) }}</p>
          </div>
          <ConsoleOverviewTokenTrend :points="daily" />
        </div>
        <template #footer>
          <UiButton to="/console/usage" variant="link" size="sm" class="h-auto px-0">{{ t('console.quickUsage') }}<ArrowRight class="size-3.5" aria-hidden="true" /></UiButton>
        </template>
      </UiCard>

      <UiCard class="overview-panel" :title="t('console.overviewFundsTitle')">
        <UiAlert v-if="accountError" tone="danger" :title="t('console.overviewAccountError')">
          <p class="[overflow-wrap:anywhere]">{{ accountError }}</p>
          <UiButton class="mt-2" variant="secondary" size="sm" @click="loadAccount(true)">{{ t('console.overviewRetry') }}</UiButton>
        </UiAlert>
        <dl class="divide-y divide-line" :aria-busy="!account && !accountError">
          <div v-for="metric in funds" :key="metric.label" class="flex items-start gap-3 py-4 first:pt-0 last:pb-0">
            <span class="grid size-9 shrink-0 place-items-center rounded-control border border-line bg-sunken text-clay"><component :is="metric.icon" class="size-4" aria-hidden="true" /></span>
            <div class="min-w-0 flex-1">
              <dt class="text-xs font-medium text-muted">{{ metric.label }}</dt>
              <dd class="mt-0.5">
                <UiSkeleton v-if="!account && !accountError" class="h-6 w-20" />
                <span v-else class="numeric text-xl font-medium tracking-tight text-ink [overflow-wrap:anywhere]">{{ accountError ? t('console.overviewUnavailable') : formatMoney(metric.value) }}</span>
                <p class="mt-0.5 text-2xs leading-5 text-muted">{{ metric.hint }}</p>
              </dd>
            </div>
          </div>
        </dl>
        <template #footer>
          <UiButton to="/console/wallet" variant="link" size="sm" class="h-auto px-0">{{ t('console.overviewWallet') }}<ArrowRight class="size-3.5" aria-hidden="true" /></UiButton>
        </template>
      </UiCard>
    </div>

    <UiCard class="overview-panel" :title="t('console.quickActions')" flush>
      <ul class="grid gap-2 px-3 pb-3 sm:grid-cols-2 2xl:grid-cols-4">
        <li v-for="link in quickLinks" :key="link.to">
          <NuxtLink :to="link.to" class="flex h-full items-center gap-3 rounded-control p-3 hover:bg-sunken focus-visible:outline-2 focus-visible:outline-clay">
            <span class="grid size-9 shrink-0 place-items-center rounded-control bg-clay-soft text-clay"><component :is="link.icon" class="size-4" aria-hidden="true" /></span>
            <span class="min-w-0 flex-1"><span class="block text-sm font-medium text-ink">{{ link.title }}</span><span class="mt-0.5 block text-xs leading-5 text-muted">{{ link.hint }}</span></span>
            <ArrowRight class="size-3.5 shrink-0 text-muted" aria-hidden="true" />
          </NuxtLink>
        </li>
      </ul>
    </UiCard>

    <div ref="heatmapTarget" class="min-w-0">
      <UiCard class="overview-panel" :title="t('console.callHeatmap')" :description="t('console.callHeatmapHint')">
        <template #actions>
          <span v-if="heatmapStarted && !heatmapPending && !heatmapError" class="numeric max-w-full rounded-control bg-clay-soft px-2.5 py-1 text-xs font-medium text-clay [overflow-wrap:anywhere]">
            {{ t('console.heatmapTotal', { count: formatNumber(heatmapTotal) }) }}
          </span>
        </template>
        <div v-if="!heatmapStarted || heatmapPending" class="min-h-40" aria-busy="true"><UiSkeleton :rows="5" /></div>
        <UiAlert v-else-if="heatmapError" tone="danger" :title="t('console.heatmapError')">
          <p class="[overflow-wrap:anywhere]">{{ heatmapError }}</p>
          <UiButton class="mt-3" variant="secondary" size="sm" @click="refreshHeatmap()">{{ t('console.overviewRetry') }}</UiButton>
        </UiAlert>
        <div v-else class="space-y-3">
          <ConsoleUserCallHeatmap :points="heatmap" />
          <p v-if="heatmapTotal === 0" class="rounded-control bg-sunken px-3 py-2 text-xs leading-5 text-muted">{{ t('console.overviewHeatmapEmpty') }}</p>
          <p v-else class="text-xs text-muted">{{ t('console.heatmapActiveDays', { count: heatmapActiveDays }) }}</p>
        </div>
      </UiCard>
    </div>

    <UiCard class="overview-panel" :title="t('console.apiEndpoint')" :description="t('console.apiEndpointHint')">
      <div class="space-y-3">
        <p class="text-xs font-medium text-muted">{{ t('console.overviewBaseUrl') }}</p>
        <code class="block min-w-0 whitespace-pre-wrap rounded-control border border-line bg-sunken px-3 py-3 font-mono text-[13px] leading-6 text-ink [overflow-wrap:anywhere]">{{ endpointUrl }}</code>
        <ConsoleUserCopyButton :value="endpointUrl" :label="t('console.overviewCopyEndpoint')" :success-message="t('console.endpointCopied')" />
        <ConsoleMiniMaxApiHelp :base-url="endpointUrls[0]!" />
        <ConsoleMediaApiHelp :base-url="endpointUrls[0]!" />
      </div>
      <template #footer><p class="text-xs leading-5 text-muted">{{ t('console.overviewEndpointNote') }}</p></template>
    </UiCard>
  </div>
</template>

<style scoped>
.hero-readout {
  background-color: color-mix(in srgb, var(--clay) 8%, var(--surface));
  background-image: radial-gradient(color-mix(in srgb, var(--clay) 19%, transparent) 0.7px, transparent 0.8px);
  background-size: 16px 16px;
}
.readout { font-size: clamp(3.25rem, 6vw, 5.25rem); line-height: 1.1; letter-spacing: -0.055em; }
.overview-panel :deep(.ui-card-header) { border-bottom: 0; background: transparent; padding-bottom: 0.75rem; }
.overview-panel :deep(.ui-card-header h2) { font-size: 1.125rem; }
</style>
