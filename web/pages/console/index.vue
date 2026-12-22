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
    await Promise.all([loadAccount(true), refreshDaily(), refreshSummary(), heatmapStarted.value && refreshHeatmap()])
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
  <div class="console-overview min-w-0 space-y-4">
    <header class="flex flex-wrap items-center justify-between gap-x-5 gap-y-2">
      <div class="min-w-0">
        <h1 class="text-xl leading-tight font-semibold tracking-tight text-ink sm:text-2xl">{{ t('console.overviewTitle') }}</h1>
        <div class="mt-1 flex flex-wrap gap-x-3 text-xs leading-5 text-muted">
          <span class="[overflow-wrap:anywhere]">{{ accountName ? t('console.overviewWelcome', { name: accountName }) : t('console.overviewWelcomeFallback') }}</span>
          <time v-if="mounted" :datetime="today.day">{{ dateCaption }}</time>
        </div>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <UiButton size="sm" variant="secondary" :loading="dashboardRefreshing" :aria-label="t('console.overviewRefresh')" @click="refreshDashboard">
          <RefreshCw class="size-4" aria-hidden="true" />{{ t('common.refresh') }}
        </UiButton>
        <UiButton size="sm" to="/console/keys?create=1"><KeyRound class="size-4" aria-hidden="true" />{{ t('console.quickCreateKey') }}</UiButton>
      </div>
    </header>

    <UiCard flush :aria-label="t('console.overviewStats')">
      <div class="grid items-center gap-4 p-card sm:grid-cols-[minmax(0,1fr)_minmax(0,2fr)] sm:gap-5">
        <div class="min-w-0" :aria-busy="!mounted || pending">
          <h2 class="text-[13px] font-medium text-muted">{{ t('console.overviewTodayRequests') }}</h2>
          <UiSkeleton v-if="!mounted || pending" class="my-2 h-9 w-32 max-w-full" />
          <p v-else class="numeric my-1 text-3xl font-semibold tracking-tight text-ink [overflow-wrap:anywhere] xl:text-4xl">{{ error ? t('console.overviewUnavailable') : formatNumber(today.requests) }}</p>
          <p class="flex flex-wrap items-baseline gap-x-2 text-xs text-muted">
            {{ t('console.overviewTodayTokens') }}
            <span v-if="mounted && !pending" class="numeric font-medium text-ink [overflow-wrap:anywhere]">{{ error ? t('console.overviewUnavailable') : formatNumber(today.total) }}</span>
          </p>
        </div>
        <dl class="grid gap-2 border-t border-line pt-3 min-[440px]:grid-cols-3 sm:gap-4 sm:border-t-0 sm:border-l sm:pt-0 sm:pl-5" :aria-busy="!mounted || summaryPending">
          <div v-for="metric in monthlyMetrics" :key="metric.label" class="flex min-w-0 items-baseline justify-between gap-2 min-[440px]:block" :title="metric.hint">
            <dt class="shrink-0 text-xs text-muted sm:text-[13px]">{{ metric.label }}</dt>
            <dd class="numeric text-base font-semibold tracking-tight text-ink [overflow-wrap:anywhere] min-[440px]:mt-1 sm:text-xl xl:text-2xl">
              <UiSkeleton v-if="!mounted || summaryPending" class="h-7 w-20 max-w-full" />
              <template v-else>{{ summaryError ? t('console.overviewUnavailable') : metric.value }}</template>
            </dd>
          </div>
        </dl>
      </div>
    </UiCard>
    <UiAlert v-if="summaryError" tone="danger" :title="t('console.overviewSummaryError')">
      <p class="[overflow-wrap:anywhere]">{{ summaryError }}</p>
      <UiButton class="mt-2" variant="secondary" size="sm" @click="refreshSummary()">{{ t('console.overviewRetry') }}</UiButton>
    </UiAlert>

    <div class="grid gap-4 md:grid-cols-[minmax(0,1.7fr)_minmax(16rem,1fr)]">
      <UiCard class="flex flex-col [&>footer]:mt-auto" :title="t('console.dailyTokens')" :description="workspace ? t('console.workspaceActive', { name: workspace.is_personal ? t('console.workspacePersonal') : workspace.name }) : undefined">
        <template #actions>
          <div class="flex rounded-control border border-line bg-sunken p-0.5" role="group" :aria-label="t('console.overviewChartRange')">
            <button v-for="days in periods" :key="days" type="button" class="rounded-control px-3 py-1.5 text-xs font-medium focus-visible:outline-2 focus-visible:outline-clay" :class="period === days ? 'bg-surface text-ink' : 'text-muted hover:text-ink'" :aria-pressed="period === days" @click="period = days">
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
            <p class="numeric mt-1 text-2xl font-semibold tracking-tight text-ink [overflow-wrap:anywhere]">{{ formatNumber(dailyTokensTotal) }}</p>
          </div>
          <ConsoleOverviewTokenTrend :points="daily" />
        </div>
        <template #footer>
          <UiButton to="/console/usage" variant="link" size="sm" class="h-auto px-0">{{ t('console.quickUsage') }}<ArrowRight class="size-3.5" aria-hidden="true" /></UiButton>
        </template>
      </UiCard>

      <UiCard class="flex flex-col [&>footer]:mt-auto" :title="t('console.overviewFundsTitle')">
        <UiAlert v-if="accountError" tone="danger" :title="t('console.overviewAccountError')">
          <p class="[overflow-wrap:anywhere]">{{ accountError }}</p>
          <UiButton class="mt-2" variant="secondary" size="sm" @click="loadAccount(true)">{{ t('console.overviewRetry') }}</UiButton>
        </UiAlert>
        <dl class="divide-y divide-line" :aria-busy="!account && !accountError">
          <div v-for="metric in funds" :key="metric.label" class="flex items-start gap-3 py-4 first:pt-0 last:pb-0">
            <span class="mt-0.5 shrink-0 text-muted"><component :is="metric.icon" class="size-4" aria-hidden="true" /></span>
            <div class="min-w-0 flex-1">
              <dt class="text-xs font-medium text-muted">{{ metric.label }}</dt>
              <dd class="mt-0.5">
                <UiSkeleton v-if="!account && !accountError" class="h-6 w-20" />
                <span v-else class="numeric text-xl font-medium tracking-tight text-ink [overflow-wrap:anywhere]">{{ accountError ? t('console.overviewUnavailable') : formatMoney(metric.value) }}</span>
                <p class="mt-0.5 text-xs leading-5 text-muted">{{ metric.hint }}</p>
              </dd>
            </div>
          </div>
        </dl>
        <template #footer>
          <UiButton to="/console/wallet" variant="link" size="sm" class="h-auto px-0">{{ t('console.overviewWallet') }}<ArrowRight class="size-3.5" aria-hidden="true" /></UiButton>
        </template>
      </UiCard>
    </div>

    <nav class="grid grid-cols-2 gap-px overflow-hidden rounded-card border border-line bg-line md:grid-cols-4" :aria-label="t('console.quickActions')">
      <NuxtLink v-for="link in quickLinks" :key="link.to" :to="link.to" :title="link.hint" class="flex min-h-12 items-center gap-2 bg-surface px-3 py-2 text-[13px] font-medium text-ink transition-colors duration-150 ease-out hover:bg-sunken focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-clay sm:px-4">
        <component :is="link.icon" class="size-4 shrink-0 text-clay" aria-hidden="true" />
        <span class="min-w-0 flex-1">{{ link.title }}</span>
        <ArrowRight class="hidden size-3.5 shrink-0 text-muted xl:block" aria-hidden="true" />
      </NuxtLink>
    </nav>

    <UiCard :title="t('console.apiEndpoint')" :description="t('console.apiEndpointHint')">
      <div class="space-y-3">
        <p class="text-xs font-medium text-muted">{{ t('console.overviewBaseUrl') }}</p>
        <div class="flex flex-wrap items-center gap-2 rounded-control border border-line bg-sunken px-3 py-2">
          <code class="min-w-0 flex-1 basis-48 font-mono text-[13px] leading-6 whitespace-pre-wrap text-ink [overflow-wrap:anywhere]">{{ endpointUrl }}</code>
          <ConsoleUserCopyButton :value="endpointUrl" :label="t('console.overviewCopyEndpoint')" :success-message="t('console.endpointCopied')" />
        </div>
        <ConsoleMiniMaxApiHelp :base-url="endpointUrls[0]!" />
        <ConsoleMediaApiHelp :base-url="endpointUrls[0]!" />
      </div>
      <template #footer><p class="text-xs leading-5 text-muted">{{ t('console.overviewEndpointNote') }}</p></template>
    </UiCard>

    <div ref="heatmapTarget" class="min-w-0">
      <UiCard :title="t('console.callHeatmap')" :description="t('console.callHeatmapHint')">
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
  </div>
</template>
