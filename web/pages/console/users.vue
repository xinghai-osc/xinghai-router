<script setup lang="ts">
import { MoreHorizontal, Plus, Users } from 'lucide-vue-next'
import { endpoints, type AdminUserSubscription, type BillingPeriod, type Group, type SubscriptionProduct, type User, type UserBatchUpdateForm, type UserCreate, type UserUpdate } from '~/src/api'
import { formatCurrency, formatDateTime, formatMoney, formatNumber } from '~/src/format'
import { periodLabel, tierOptions, tierPrices } from '~/src/subscriptions'
import { canAuthorizeUser, canManageUser } from '~/src/user-permissions'

definePageMeta({ layout: 'console', middleware: 'console-auth' })

const { t } = useI18n()
const { account, can, isAdmin } = useAccount()
const { toast } = useToast()
const { busy, run } = useAction()

const allowed = computed(() => can('users.read'))
const canManage = computed(() => can('users.manage'))
const canAdjustWallet = computed(() => can('wallets.manage'))
const canManageGroups = computed(() => can('system.manage'))

// Must stay in sync with availablePermissions in internal/app/admin.go —
// a permission missing here would be stripped from the user on save.
const PERMISSIONS = [
  { value: 'users.read', labelKey: 'admin.permUsersRead' },
  { value: 'users.manage', labelKey: 'admin.permUsersManage' },
  { value: 'users.authorize', labelKey: 'admin.permUsersAuthorize' },
  { value: 'keys.manage', labelKey: 'admin.permKeysManage' },
  { value: 'channels.read', labelKey: 'admin.permChannelsRead' },
  { value: 'channels.manage', labelKey: 'admin.permChannelsManage' },
  { value: 'logs.read', labelKey: 'admin.permLogsRead' },
  { value: 'audit.read', labelKey: 'admin.permAuditRead' },
  { value: 'pricing.read', labelKey: 'admin.permPricingRead' },
  { value: 'pricing.manage', labelKey: 'admin.permPricingManage' },
  { value: 'wallets.manage', labelKey: 'admin.permWalletsManage' },
  { value: 'routes.manage', labelKey: 'admin.permRoutesManage' },
  { value: 'quotas.manage', labelKey: 'admin.permQuotasManage' },
  { value: 'system.manage', labelKey: 'admin.permSystemManage' },
]

const page = ref(1)
const pageSize = ref('50')

function pageQuery(): string {
  const params = new URLSearchParams()
  params.set('page', String(page.value))
  params.set('page_size', pageSize.value)
  const term = search.value.trim()
  if (term) params.set('q', term)
  return `?${params.toString()}`
}

const users = useResource(() => endpoints.getAdminUsers(pageQuery()), { data: [] as User[], total: 0, page: 1, page_size: 50 })

const selected = ref<Set<number>>(new Set())

function clearSelection() {
  selected.value = new Set()
}

watch(page, () => { clearSelection(); void users.refresh() })
watch(pageSize, async () => {
  clearSelection()
  if (page.value !== 1) page.value = 1
  else await users.refresh()
})
const groups = useResource(() => endpoints.getAdminGroups('?page_size=100'), { data: [] as Group[], total: 0, page: 1, page_size: 100 })

const search = ref('')

watch(search, () => {
  clearSelection()
  if (page.value !== 1) page.value = 1
  else void users.refresh()
})

const selectableUsers = computed(() => users.data.value.data.filter(user => canManageUser(account.value, user)))
const selectedUsers = computed(() => users.data.value.data.filter(user => selected.value.has(user.id)))
const selectedCount = computed(() => selectedUsers.value.length)
const allSelected = computed(() => selectableUsers.value.length > 0 && selectableUsers.value.every(user => selected.value.has(user.id)))

function toggleSelected(user: User) {
  if (!canManageUser(account.value, user)) return
  const next = new Set(selected.value)
  if (next.has(user.id)) next.delete(user.id)
  else next.add(user.id)
  selected.value = next
}

function toggleAll() {
  if (allSelected.value) {
    const next = new Set(selected.value)
    for (const user of selectableUsers.value) next.delete(user.id)
    selected.value = next
  } else {
    selected.value = new Set([...selected.value, ...selectableUsers.value.map(user => user.id)])
  }
}

const groupOptions = computed(() => groups.data.value.data)
const groupNames = computed(() => new Map(groupOptions.value.map(group => [group.id, group.display_name || group.name])))

const roleOptions = computed(() => [
  { value: 'user', label: t('admin.roleUser') },
  { value: 'operator', label: t('admin.roleOperator') },
  { value: 'admin', label: t('admin.roleAdmin') },
])

const roleTone = (role: string): 'clay' | 'warn' | 'neutral' =>
  (role === 'admin' ? 'clay' : role === 'operator' ? 'warn' : 'neutral')
const roleLabel = (role: string) => roleOptions.value.find(option => option.value === role)?.label ?? role

const dialogOpen = ref(false)
const editing = ref<User | null>(null)
const creating = ref(false)
const canAuthorize = computed(() => can('users.authorize') && canAuthorizeUser(account.value, editing.value))
const editingSelf = computed(() => editing.value?.id === account.value?.id)
const formError = ref('')
const form = reactive({
  id: '',
  name: '',
  email: '',
  role: 'user',
  enabled: true,
  password: '',
  balance: '',
  note: '',
  permissions: [] as string[],
  groups: [] as string[],
  leaderboardOptIn: true,
  leaderboardMaskName: false,
  dataUsageEnabled: true,
  maxConcurrency: '',
  inviterId: '',
})

function openCreate() {
  if (!canManage.value) return
  creating.value = true
  editing.value = null
  formError.value = ''
  form.id = ''
  form.name = ''
  form.email = ''
  form.role = 'user'
  form.enabled = true
  form.password = ''
  form.balance = ''
  form.note = ''
  form.permissions = []
  form.groups = []
  form.leaderboardOptIn = true
  form.leaderboardMaskName = false
  form.dataUsageEnabled = true
  form.maxConcurrency = ''
  form.inviterId = ''
  dialogOpen.value = true
}

function openManage(user: User) {
  if (!canManageUser(account.value, user)) return
  creating.value = false
  editing.value = user
  formError.value = ''
  form.id = ''
  form.name = user.name
  form.email = user.email
  form.role = user.role
  form.enabled = user.enabled
  form.password = ''
  form.balance = ''
  form.note = ''
  form.permissions = [...user.permissions]
  form.groups = [...user.groups]
  form.leaderboardOptIn = user.leaderboard_opt_in
  form.leaderboardMaskName = user.leaderboard_mask_name
  form.dataUsageEnabled = user.data_usage_enabled
  form.maxConcurrency = user.max_concurrency === null ? '' : String(user.max_concurrency)
  form.inviterId = user.inviter_id ?? ''
  dialogOpen.value = true
}

function togglePermission(permission: string, checked: boolean) {
  if (!canAuthorize.value) return
  const next = new Set(form.permissions)
  if (checked) next.add(permission)
  else next.delete(permission)
  form.permissions = PERMISSIONS.filter(item => next.has(item.value)).map(item => item.value)
}

function buildUpdate(): UserUpdate | null {
  const name = form.name.trim()
  const email = form.email.trim()
  if (!name) { formError.value = t('admin.nameRequired'); return null }
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) { formError.value = t('admin.emailRequired'); return null }
  if (form.password && form.password.length < 8) { formError.value = t('admin.passwordTooShort'); return null }

  const rawConcurrency = String(form.maxConcurrency ?? '').trim()
  const maxConcurrency = rawConcurrency === '' ? null : Number(rawConcurrency)
  if (maxConcurrency !== null && (!Number.isInteger(maxConcurrency) || maxConcurrency < 1 || maxConcurrency > 10000)) {
    formError.value = t('admin.userConcurrencyInvalid')
    return null
  }

  const rawInviterId = String(form.inviterId ?? '').trim()
  const inviterId = rawInviterId === '' ? null : Number(rawInviterId)
  if (inviterId !== null && (!Number.isSafeInteger(inviterId) || inviterId <= 0)) {
    formError.value = t('admin.inviterInvalid')
    return null
  }

  const update: UserUpdate = {
    name,
    leaderboard_opt_in: form.leaderboardOptIn,
    leaderboard_mask_name: form.leaderboardMaskName,
    data_usage_enabled: form.dataUsageEnabled,
    max_concurrency: maxConcurrency,
    inviter_id: inviterId,
  }
  if (creating.value || form.enabled !== editing.value?.enabled) update.enabled = form.enabled
  if (creating.value || email !== editing.value?.email) update.email = email
  if (canAuthorize.value) {
    if (creating.value || form.role !== editing.value?.role) update.role = form.role
    if (creating.value || JSON.stringify([...form.permissions].sort()) !== JSON.stringify([...(editing.value?.permissions ?? [])].sort())) update.permissions = form.permissions
  }
  if (canManageGroups.value) update.groups = form.groups
  if (form.password) update.password = form.password

  const id = String(form.id ?? '').trim()
  if (id && isAdmin.value) {
    const value = Number(id)
    if (!Number.isSafeInteger(value) || value <= 0) { formError.value = t('admin.idInvalid'); return null }
    update.id = value
  }

  const balance = String(form.balance ?? '').trim()
  if (balance && canAdjustWallet.value) {
    const amount = Number(balance)
    if (!Number.isFinite(amount) || amount < 0) { formError.value = t('admin.balanceInvalid'); return null }
    update.balance = amount
    const note = form.note.trim()
    if (note) update.note = note
  } else if (form.note.trim() && canAdjustWallet.value) {
    formError.value = t('admin.noteNeedsBalance')
    return null
  }

  return update
}

async function save() {
  if (!canManage.value || (!creating.value && (!editing.value || !canManageUser(account.value, editing.value)))) return
  formError.value = ''
  if (creating.value) {
    const update = buildUpdate()
    if (!update || !update.password) { if (!update?.password) formError.value = t('admin.passwordRequired'); return }
    const create: UserCreate = { name: update.name!, email: update.email!, password: update.password, role: update.role ?? 'user', enabled: update.enabled!, permissions: update.permissions ?? [], groups: update.groups ?? [] }
    const ok = await run(() => endpoints.createUser(create))
    if (!ok) { toast.error(t('common.actionFailed')); return }
    toast.success(t('admin.userCreated'))
  } else {
    const target = editing.value
    if (!target) return
    const update = buildUpdate()
    if (!update) return
    const ok = await run(() => endpoints.updateUser(target.id, update))
    if (!ok) { toast.error(t('common.actionFailed')); return }
    toast.success(t('admin.userSaved'))
  }
  dialogOpen.value = false
  await users.refresh()
}

const batchOpen = ref(false)
const batchError = ref('')
const batchForm = reactive({
  applyEnabled: false,
  enabled: true,
  applyRole: false,
  role: 'user',
  applyPermissions: false,
  permissions: [] as string[],
  applyGroups: false,
  groups: [] as string[],
  applyConcurrency: false,
  maxConcurrency: '',
  applyDataUsage: false,
  dataUsageEnabled: true,
  applyLeaderboard: false,
  leaderboardOptIn: true,
  leaderboardMaskName: false,
})
const canBatchAuthorize = computed(() => isAdmin.value && can('users.authorize'))

function openBatch() {
  const first = selectedUsers.value[0]
  if (!first) return
  batchError.value = ''
  batchForm.applyEnabled = false
  batchForm.enabled = first.enabled
  batchForm.applyRole = false
  batchForm.role = first.role
  batchForm.applyPermissions = false
  batchForm.permissions = [...first.permissions]
  batchForm.applyGroups = false
  batchForm.groups = [...first.groups]
  batchForm.applyConcurrency = false
  batchForm.maxConcurrency = first.max_concurrency === null ? '' : String(first.max_concurrency)
  batchForm.applyDataUsage = false
  batchForm.dataUsageEnabled = first.data_usage_enabled
  batchForm.applyLeaderboard = false
  batchForm.leaderboardOptIn = first.leaderboard_opt_in
  batchForm.leaderboardMaskName = first.leaderboard_mask_name
  batchOpen.value = true
}

function toggleBatchPermission(permission: string, checked: boolean) {
  const next = new Set(batchForm.permissions)
  if (checked) next.add(permission)
  else next.delete(permission)
  batchForm.permissions = PERMISSIONS.filter(item => next.has(item.value)).map(item => item.value)
}

async function runBatch() {
  batchError.value = ''
  const ids = selectedUsers.value.map(user => user.id)
  if (!ids.length) {
    batchOpen.value = false
    return
  }
  const currentUserID = account.value?.id
  if (currentUserID && (batchForm.applyRole || batchForm.applyPermissions) && ids.includes(currentUserID)) {
    batchError.value = t('admin.batchEditSelfAuthorization')
    return
  }
  if (currentUserID && batchForm.applyEnabled && !batchForm.enabled && ids.includes(currentUserID)) {
    batchError.value = t('admin.batchEditSelfDisable')
    return
  }

  const update: UserBatchUpdateForm = {}
  if (batchForm.applyEnabled) update.enabled = batchForm.enabled
  if (batchForm.applyRole) update.role = batchForm.role
  if (batchForm.applyPermissions) update.permissions = [...batchForm.permissions]
  if (batchForm.applyGroups) update.groups = [...batchForm.groups]
  if (batchForm.applyDataUsage) update.data_usage_enabled = batchForm.dataUsageEnabled
  if (batchForm.applyLeaderboard) {
    update.leaderboard_opt_in = batchForm.leaderboardOptIn
    update.leaderboard_mask_name = batchForm.leaderboardOptIn && batchForm.leaderboardMaskName
  }
  if (batchForm.applyConcurrency) {
    const raw = String(batchForm.maxConcurrency ?? '').trim()
    const value = raw === '' ? null : Number(raw)
    if (value !== null && (!Number.isInteger(value) || value < 1 || value > 10000)) {
      batchError.value = t('admin.userConcurrencyInvalid')
      return
    }
    update.max_concurrency = value
  }
  if (!Object.keys(update).length) {
    batchError.value = t('admin.batchEditNoField')
    return
  }

  let result: { affected: number; user_ids: string[] } | null = null
  const ok = await run(async () => { result = await endpoints.batchUpdateUsers(ids, update) })
  if (!ok || !result) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.batchUsersUpdated', { count: result.affected }))
  batchOpen.value = false
  clearSelection()
  await users.refresh()
}

const balanceOpen = ref(false)
const balanceUser = ref<User | null>(null)
const balanceForm = reactive({ amount: '', note: '' })
const balanceError = ref('')

function openAdjustBalance(user: User) {
  balanceUser.value = user
  balanceForm.amount = ''
  balanceForm.note = ''
  balanceError.value = ''
  balanceOpen.value = true
}

const parsedAmount = computed(() => {
  const raw = String(balanceForm.amount ?? '').trim()
  if (!raw) return null
  const value = Number(raw)
  if (!Number.isFinite(value) || value === 0 || Math.abs(value) > 1_000_000_000) return null
  return value
})

const projectedBalance = computed(() => {
  const user = balanceUser.value
  if (!user || parsedAmount.value === null) return null
  const next = Number(user.balance) + parsedAmount.value
  return Number.isFinite(next) ? next : null
})

async function submitAdjustBalance() {
  const target = balanceUser.value
  if (!target) return
  balanceError.value = ''
  const amount = parsedAmount.value
  if (amount === null) { balanceError.value = t('admin.adjustAmountInvalid'); return }
  const note = balanceForm.note.trim()
  if (!note || note.length > 500) { balanceError.value = t('admin.adjustNoteRequired'); return }
  const ok = await run(() => endpoints.adjustBalance(target.id, amount, note))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.balanceAdjusted'))
  balanceOpen.value = false
  await users.refresh()
}

const STATUS_KEYS = {
  pending: 'system.statusPending',
  active: 'system.statusActive',
  expired: 'system.statusExpired',
  cancelled: 'system.statusCancelled',
} as const

const STATUS_TONES = {
  pending: 'warn',
  active: 'success',
  expired: 'neutral',
  cancelled: 'danger',
} as const

const subscriptionsOpen = ref(false)
const subsUser = ref<User | null>(null)
const subs = ref<AdminUserSubscription[]>([])
const subsPending = ref(false)
const subsError = ref('')
const subProducts = ref<SubscriptionProduct[]>([])
const editingSub = ref<AdminUserSubscription | null>(null)
const resetQuotaTarget = ref<AdminUserSubscription | null>(null)
const voidTarget = ref<AdminUserSubscription | null>(null)
const deleteTarget = ref<AdminUserSubscription | null>(null)
const issueCardTarget = ref<AdminUserSubscription | null>(null)
const issueCardForm = reactive({ quantity: '1', expires_at: '', note: '' })
const issueCardError = ref('')
const subForm = reactive({
  tier_id: '',
  billing_period: '' as BillingPeriod | '',
  period_days: '',
  start_at: '',
  end_at: '',
  auto_renew: false,
  remaining_requests: '' as string | number,
  remaining_credit: '' as string | number,
})
const subFormError = ref('')

function money(value: number | string | null | undefined, currency?: string): string {
  return formatCurrency(value, currency)
}

const subTierOptions = computed(() => tierOptions(subProducts.value))

const subPeriodOptions = computed(() => {
  const tier = subProducts.value
    .flatMap(product => product.tiers ?? [])
    .find(item => item.id === subForm.tier_id)
  if (!tier) return []
  return tierPrices(tier).map(price => ({
    value: price.billing_period,
    label: `${periodLabel(t, price.billing_period, 'system')} · ${money(price.price, price.currency)}`,
  }))
})

watch(() => subForm.tier_id, () => {
  if (editingSub.value) return
  const options = subPeriodOptions.value
  if (!options.some(option => option.value === subForm.billing_period)) {
    subForm.billing_period = options[0] ? options[0].value : ''
  }
})

function subQuotaLines(sub: AdminUserSubscription): string[] {
  const lines: string[] = []
  if (sub.max_requests_per_period !== null) {
    lines.push(t('system.remainingRequests', { remaining: formatNumber(sub.remaining_requests), max: formatNumber(sub.max_requests_per_period) }))
  }
  if (sub.max_credit_per_period !== null) {
    lines.push(t('system.remainingCredit', { remaining: formatMoney(sub.remaining_credit), max: formatMoney(sub.max_credit_per_period) }))
  }
  for (const quota of sub.model_usage) {
    if (quota.max_requests_per_period !== null) {
      lines.push(t('system.remainingModelRequests', { model: quota.model, remaining: formatNumber(quota.remaining_requests), max: formatNumber(quota.max_requests_per_period) }))
    }
    if (quota.max_credit_per_period !== null) {
      lines.push(t('system.remainingModelCredit', { model: quota.model, remaining: formatMoney(quota.remaining_credit), max: formatMoney(quota.max_credit_per_period) }))
    }
  }
  if (!lines.length) lines.push(t('system.unlimited'))
  return lines
}

function toLocalInput(iso: string | null): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function resetSubForm() {
  subForm.tier_id = ''
  subForm.billing_period = ''
  subForm.period_days = ''
  subForm.start_at = ''
  subForm.end_at = ''
  subForm.auto_renew = false
  subForm.remaining_requests = ''
  subForm.remaining_credit = ''
  subFormError.value = ''
}

async function loadSubscriptions() {
  if (!subsUser.value) return
  subsPending.value = true
  subsError.value = ''
  try {
    const result = await endpoints.getAdminUserSubscriptions(subsUser.value.id)
    subs.value = result.data
  } catch {
    subsError.value = t('common.actionFailed')
  } finally {
    subsPending.value = false
  }
}

async function openSubscriptions(user: User) {
  subsUser.value = user
  editingSub.value = null
  resetSubForm()
  subscriptionsOpen.value = true
  await loadSubscriptions()
  try {
    const result = await endpoints.getAdminSubscriptionProducts()
    subProducts.value = result.data
  } catch {
    subProducts.value = []
  }
}

function startEditSubscription(sub: AdminUserSubscription) {
  editingSub.value = sub
  subFormError.value = ''
  subForm.tier_id = sub.tier_id
  subForm.billing_period = sub.billing_period
  subForm.period_days = ''
  subForm.start_at = toLocalInput(sub.current_period_start)
  subForm.end_at = toLocalInput(sub.current_period_end)
  subForm.auto_renew = sub.auto_renew
  subForm.remaining_requests = sub.remaining_requests === null ? '' : String(sub.remaining_requests)
  subForm.remaining_credit = sub.remaining_credit === null ? '' : String(sub.remaining_credit)
}

async function saveSubscription() {
  subFormError.value = ''
  if (subForm.start_at && Number.isNaN(new Date(subForm.start_at).getTime())) {
    subFormError.value = t('admin.invalidTime')
    return
  }
  if (subForm.end_at && Number.isNaN(new Date(subForm.end_at).getTime())) {
    subFormError.value = t('admin.invalidTime')
    return
  }
  const startIso = subForm.start_at ? new Date(subForm.start_at).toISOString() : ''
  const endIso = subForm.end_at ? new Date(subForm.end_at).toISOString() : ''
  if (startIso && endIso && new Date(endIso) <= new Date(startIso)) {
    subFormError.value = t('admin.startAfterEnd')
    return
  }
  const target = subsUser.value
  if (!target) return
  if (editingSub.value) {
    const remainingRequests = String(subForm.remaining_requests).trim()
    const remainingCredit = String(subForm.remaining_credit).trim()
    if ((remainingRequests && (!Number.isInteger(Number(remainingRequests)) || Number(remainingRequests) < 0))
      || (remainingCredit && (!Number.isFinite(Number(remainingCredit)) || Number(remainingCredit) < 0))) {
      subFormError.value = t('admin.invalidRemainingQuota')
      return
    }
    const ok = await run(() => endpoints.updateAdminSubscription(editingSub.value!.id, {
      current_period_start: startIso,
      current_period_end: endIso,
      auto_renew: subForm.auto_renew,
      ...(remainingRequests ? { remaining_requests: Number(remainingRequests) } : {}),
      ...(remainingCredit ? { remaining_credit: Number(remainingCredit) } : {}),
    }))
    if (!ok) { toast.error(t('common.actionFailed')); return }
    toast.success(t('admin.subscriptionUpdated'))
  } else {
    const tierId = subForm.tier_id
    const billingPeriod = subForm.billing_period
    if (!tierId) { subFormError.value = t('admin.tierRequired'); return }
    if (!billingPeriod) { subFormError.value = t('admin.billingPeriodRequired'); return }
    const rawPeriodDays = String(subForm.period_days).trim()
    const periodDays = rawPeriodDays === '' ? null : Number(rawPeriodDays)
    if (periodDays !== null && (!Number.isInteger(periodDays) || periodDays < 1 || periodDays > 3650)) {
      subFormError.value = t('admin.customPeriodDaysInvalid')
      return
    }
    const ok = await run(() => endpoints.createAdminUserSubscription(target.id, {
      tier_id: tierId,
      billing_period: billingPeriod,
      period_days: periodDays,
      start_at: startIso,
      end_at: endIso,
      auto_renew: subForm.auto_renew,
    }))
    if (!ok) { toast.error(t('common.actionFailed')); return }
    toast.success(t('admin.subscriptionAdded'))
  }
  editingSub.value = null
  resetSubForm()
  await loadSubscriptions()
}

async function resetSubscriptionQuota() {
  const target = resetQuotaTarget.value
  if (!target) return
  resetQuotaTarget.value = null
  const ok = await run(() => endpoints.resetAdminSubscriptionQuota(target.id))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.subscriptionQuotaReset'))
  await loadSubscriptions()
}

async function voidSubscription() {
  const target = voidTarget.value
  if (!target) return
  voidTarget.value = null
  const ok = await run(() => endpoints.voidAdminSubscription(target.id))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.subscriptionVoided'))
  await loadSubscriptions()
}

async function deleteSubscription() {
  const target = deleteTarget.value
  if (!target) return
  deleteTarget.value = null
  const ok = await run(() => endpoints.deleteAdminSubscription(target.id))
  if (!ok) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.subscriptionDeleted'))
  await loadSubscriptions()
}

function openIssueCard(sub: AdminUserSubscription) {
  issueCardTarget.value = sub
  issueCardForm.quantity = '1'
  issueCardForm.expires_at = ''
  issueCardForm.note = ''
  issueCardError.value = ''
}

async function issueResetCards() {
  const target = issueCardTarget.value
  if (!target) return
  issueCardError.value = ''
  const quantity = Number(String(issueCardForm.quantity ?? '').trim())
  if (!Number.isInteger(quantity) || quantity < 1 || quantity > 1000) {
    issueCardError.value = t('admin.resetCardQuantityHint')
    return
  }
  let result: { quantity: number } | null = null
  const ok = await run(async () => {
    result = await endpoints.createResetCards({
      subscription_id: target.id,
      quantity,
      expires_at: issueCardForm.expires_at,
      note: issueCardForm.note.trim(),
    })
  })
  if (!ok || !result) { toast.error(t('common.actionFailed')); return }
  toast.success(t('admin.resetCardCodesCreated', { count: result.quantity }))
  issueCardTarget.value = null
  await loadSubscriptions()
}
</script>

<template>
  <ConsoleOpsDenied v-if="!allowed" />

  <div v-else class="space-y-4">
    <ConsoleOpsPageHeader :lead="t('admin.usersLead')">
      <template #actions>
        <ConsoleOpsSearch v-model="search" :placeholder="t('admin.usersSearchPlaceholder')" />
        <UiButton variant="secondary" size="sm" :loading="users.pending.value" @click="users.refresh()">{{ t('common.refresh') }}</UiButton>
        <UiButton v-if="canManage" size="sm" @click="openCreate"><Plus class="size-4" aria-hidden="true" />{{ t('admin.createUser') }}</UiButton>
      </template>
    </ConsoleOpsPageHeader>

    <UiAlert v-if="!canManage" tone="info">{{ t('admin.readOnlyNotice') }}</UiAlert>

    <ConsoleOpsListState
      :pending="users.pending.value"
      :error="users.error.value"
      :retry="users.refresh"
      :empty="!users.data.value.data.length"
      :empty-icon="Users"
      :empty-title="t(search.trim() ? 'admin.noResultsTitle' : 'admin.usersEmptyTitle')"
      :empty-description="t(search.trim() ? 'admin.noResultsBody' : 'admin.usersEmptyBody')"
    >
      <template v-if="search.trim()" #empty-action>
        <UiButton variant="secondary" size="sm" @click="search = ''">{{ t('common.reset') }}</UiButton>
      </template>
      <div v-if="canManage && selectedCount" class="sticky top-14 z-10 mb-2 flex flex-wrap items-center gap-2 rounded-control border border-line bg-surface p-2">
        <span class="numeric mr-auto px-1 text-[13px] font-medium text-ink" role="status">{{ t('admin.selectedCount', { count: selectedCount }) }}</span>
        <UiButton variant="ghost" size="sm" @click="clearSelection">{{ t('common.cancel') }}</UiButton>
        <UiButton size="sm" @click="openBatch">{{ t('admin.batchEdit') }}</UiButton>
      </div>
      <UiTable dense>
        <thead>
          <tr>
            <th v-if="canManage" class="w-10">
               <UiCheckbox :model-value="allSelected" :aria-label="t('admin.selectAllUsers')" @update:model-value="toggleAll" />
             </th>
            <th>{{ t('admin.user') }}</th>
            <th>{{ t('admin.role') }}</th>
            <th>{{ t('common.status') }}</th>
            <th class="num">{{ t('admin.balance') }}</th>
                         <th class="num">{{ t('admin.availableAsset') }}</th>
             <th class="num">{{ t('admin.subscriptionValue') }}</th>
             <th class="num">{{ t('admin.maxConcurrency') }}</th>

            <th>{{ t('admin.groups') }}</th>
            <th>{{ t('admin.inviter') }}</th>
            <th>{{ t('common.createdAt') }}</th>
            <th v-if="canManage || canAdjustWallet" class="sticky right-0 bg-surface text-right">{{ t('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="user in users.data.value.data" :key="user.id">
            <td v-if="canManage">
               <UiCheckbox
                 :model-value="selected.has(user.id)"
                 :disabled="!canManageUser(account, user)"
                 :aria-label="t('admin.selectUser', { email: user.email })"
                 @update:model-value="toggleSelected(user)"
               />
             </td>
            <td>
              <div class="w-40 [overflow-wrap:anywhere] sm:w-52">
                <p class="font-medium text-ink">{{ user.name }} <span class="numeric text-xs font-normal text-muted">#{{ user.id }}</span></p>
                <p class="text-xs text-muted">{{ user.email }}</p>
              </div>
            </td>
            <td><UiBadge :tone="roleTone(user.role)">{{ roleLabel(user.role) }}</UiBadge></td>
            <td>
              <UiBadge :tone="user.enabled ? 'success' : 'neutral'" dot>
                {{ user.enabled ? t('common.enabled') : t('common.disabled') }}
              </UiBadge>
            </td>
            <td class="num">{{ formatMoney(user.balance) }}</td>
             <td class="num">{{ formatMoney(user.available_asset) }}</td>
             <td class="num">{{ Object.entries(user.subscription_values).map(([currency, value]) => `${formatMoney(value)} ${currency}`).join(', ') || t('common.none') }}</td>

            <td class="num">{{ user.max_concurrency ?? t('admin.concurrencyPlaceholder') }}</td>
            <td>
              <div v-if="user.groups.length" class="flex flex-wrap gap-1">
                <UiBadge v-for="id in user.groups" :key="id" tone="outline">{{ groupNames.get(id) ?? id }}</UiBadge>
              </div>
              <span v-else class="text-faint">{{ t('common.none') }}</span>
            </td>
            <td>
              <span v-if="user.inviter_id" class="text-muted">{{ user.inviter_name || user.inviter_email || user.inviter_id }}</span>
              <span v-else class="text-faint">{{ t('common.none') }}</span>
            </td>
            <td class="text-muted whitespace-nowrap">{{ formatDateTime(user.created_at) }}</td>
            <td v-if="canManage || canAdjustWallet" class="sticky right-0 bg-surface text-right">
              <div class="flex items-center justify-end gap-1">
                <UiButton v-if="canManageUser(account, user)" class="hidden sm:inline-flex" variant="ghost" size="sm" @click="openManage(user)">{{ t('admin.manage') }}</UiButton>
                <UiDropdownMenu v-if="canManageUser(account, user) || canAdjustWallet || canManageGroups">
                  <template #trigger>
                    <UiButton variant="ghost" size="icon" :aria-label="`${t('common.actions')} · ${user.email}`"><MoreHorizontal class="size-4" /></UiButton>
                  </template>
                  <UiDropdownItem as="label" class="max-w-60 truncate">{{ user.email }}</UiDropdownItem>
                  <UiDropdownItem v-if="canManageUser(account, user)" @select="openManage(user)">{{ t('admin.manage') }}</UiDropdownItem>
                  <UiDropdownItem v-if="canAdjustWallet" @select="openAdjustBalance(user)">{{ t('admin.adjustBalance') }}</UiDropdownItem>
                  <UiDropdownItem v-if="canManageGroups" @select="openSubscriptions(user)">{{ t('admin.subscriptions') }}</UiDropdownItem>
                </UiDropdownMenu>
              </div>
            </td>
          </tr>
        </tbody>
      </UiTable>

      <ConsoleOpsPagination
        v-model:page="page"
        v-model:page-size="pageSize"
        :total="users.data.value.total"
        :page-size-options="['20', '50', '100']"
      />
    </ConsoleOpsListState>

    <UiDialog
      v-model:open="batchOpen"
      size="lg"
      :title="t('admin.batchEditUsers')"
      :description="t('admin.batchEditUsersLead', { count: selectedUsers.length })"
    >
      <div class="space-y-4">
        <UiAlert v-if="batchError" tone="danger">{{ batchError }}</UiAlert>
        <p class="text-[13px] text-muted">{{ t('admin.batchEditUsersHint') }}</p>

        <div class="space-y-3 rounded-control border border-line bg-sunken px-3 py-3">
          <div class="flex items-center justify-between gap-4">
            <UiCheckbox v-model="batchForm.applyEnabled">{{ t('admin.batchEditEnabled') }}</UiCheckbox>
            <UiSwitch v-model="batchForm.enabled" :disabled="!batchForm.applyEnabled" :label="batchForm.enabled ? t('common.enabled') : t('common.disabled')" />
          </div>

          <div v-if="canBatchAuthorize" class="space-y-2 border-t border-line pt-3">
            <UiCheckbox v-model="batchForm.applyRole">{{ t('admin.batchEditRole') }}</UiCheckbox>
            <UiSelect v-if="batchForm.applyRole" v-model="batchForm.role" :options="roleOptions" :placeholder="t('common.selectPlaceholder')" />
          </div>

          <div v-if="canBatchAuthorize" class="space-y-2 border-t border-line pt-3">
            <UiCheckbox v-model="batchForm.applyPermissions">{{ t('admin.batchEditPermissions') }}</UiCheckbox>
            <div v-if="batchForm.applyPermissions" class="grid gap-x-4 gap-y-2 rounded-control border border-line bg-surface px-3 py-2.5 sm:grid-cols-2">
              <UiCheckbox
                v-for="permission in PERMISSIONS"
                :key="permission.value"
                :model-value="batchForm.permissions.includes(permission.value)"
                @update:model-value="toggleBatchPermission(permission.value, $event)"
              >
                {{ t(permission.labelKey) }}
              </UiCheckbox>
            </div>
          </div>

          <div v-if="canManageGroups" class="space-y-2 border-t border-line pt-3">
            <UiCheckbox v-model="batchForm.applyGroups">{{ t('admin.batchEditGroups') }}</UiCheckbox>
            <ConsoleOpsGroupPicker v-if="batchForm.applyGroups" v-model="batchForm.groups" :options="groupOptions" />
          </div>

          <div class="space-y-2 border-t border-line pt-3">
            <UiCheckbox v-model="batchForm.applyConcurrency">{{ t('admin.batchEditConcurrency') }}</UiCheckbox>
            <UiInput
              v-if="batchForm.applyConcurrency"
              v-model="batchForm.maxConcurrency"
              type="number"
              min="1"
              max="10000"
              step="1"
              mono
              :placeholder="t('admin.concurrencyPlaceholder')"
              :aria-label="t('admin.userConcurrency')"
            />
          </div>

          <div class="space-y-3 border-t border-line pt-3">
            <UiCheckbox v-model="batchForm.applyDataUsage">{{ t('admin.batchEditDataUsage') }}</UiCheckbox>
            <div class="flex items-center justify-between gap-4">
              <span class="text-[13px] text-muted">{{ t('console.dataUsageEnabled') }}</span>
              <UiSwitch v-model="batchForm.dataUsageEnabled" :disabled="!batchForm.applyDataUsage" :label="t('console.dataUsageEnabled')" />
            </div>
          </div>

          <div class="space-y-3 border-t border-line pt-3">
            <UiCheckbox v-model="batchForm.applyLeaderboard">{{ t('admin.batchEditLeaderboard') }}</UiCheckbox>
            <div class="space-y-3 pl-6">
              <div class="flex items-center justify-between gap-4">
                <span class="text-[13px] text-muted">{{ t('console.leaderboardOptIn') }}</span>
                <UiSwitch v-model="batchForm.leaderboardOptIn" :disabled="!batchForm.applyLeaderboard" :label="t('console.leaderboardOptIn')" />
              </div>
              <div class="flex items-center justify-between gap-4">
                <span class="text-[13px] text-muted">{{ t('console.leaderboardMaskName') }}</span>
                <UiSwitch v-model="batchForm.leaderboardMaskName" :disabled="!batchForm.applyLeaderboard || !batchForm.leaderboardOptIn" :label="t('console.leaderboardMaskName')" />
              </div>
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="batchOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="runBatch">{{ t('admin.batchEditApply') }}</UiButton>
      </template>
    </UiDialog>

    <UiSlidePanel v-model:open="dialogOpen" size="lg" :title="creating ? t('admin.createUser') : t('admin.manageUser')" :description="creating ? t('admin.createUserLead') : t('admin.manageUserLead')">
      <div class="space-y-4">
        <UiAlert v-if="formError" tone="danger">{{ formError }}</UiAlert>
        <UiAlert v-if="!canAuthorize" tone="info">{{ t('admin.userAuthorizationRestricted') }}</UiAlert>

        <div class="grid gap-4 sm:grid-cols-2">
          <UiField :label="t('common.name')" required>
            <UiInput v-model="form.name" />
          </UiField>
          <UiField :label="t('admin.email')" required>
            <UiInput v-model="form.email" type="email" autocomplete="off" />
          </UiField>
          <UiField v-if="!creating && isAdmin" :label="t('admin.id')" :hint="t('admin.idHint')">
            <UiInput v-model="form.id" type="number" mono :placeholder="editing?.id" />
          </UiField>
          <UiField v-if="canAuthorize" :label="t('admin.role')">
            <UiSelect v-model="form.role" :options="roleOptions" :placeholder="t('common.selectPlaceholder')" />
          </UiField>
          <UiField :label="t('admin.newPassword')" :hint="creating ? t('admin.passwordRequired') : t('admin.newPasswordHint')" :required="creating">
            <UiInput v-model="form.password" type="password" autocomplete="new-password" />
          </UiField>
          <UiField v-if="canAdjustWallet && !creating" :label="t('admin.balance')" :hint="t('admin.balanceHint')">
            <UiInput v-model="form.balance" type="number" mono />
          </UiField>
          <UiField :label="t('admin.userConcurrency')" :hint="t('admin.userConcurrencyHint')">
            <UiInput v-model="form.maxConcurrency" type="number" min="1" max="10000" step="1" mono :placeholder="t('admin.concurrencyPlaceholder')" />
          </UiField>
          <UiField :label="t('admin.inviter')" :hint="t('admin.inviterHint')">
            <UiInput v-model="form.inviterId" type="number" min="1" step="1" mono :placeholder="t('admin.inviterPlaceholder')" />
          </UiField>
          <UiField v-if="canAdjustWallet && !creating" :label="t('admin.note')" :hint="t('admin.noteHint')">
            <UiInput v-model="form.note" />
          </UiField>
        </div>

        <UiCheckbox v-model="form.enabled" :disabled="editingSelf">{{ t('admin.accountEnabled') }}</UiCheckbox>

        <UiField :label="t('admin.preferences')">
          <div class="space-y-3 rounded-control border border-line bg-sunken px-3 py-2.5">
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0">
                <p class="text-sm text-ink">{{ t('console.dataUsageEnabled') }}</p>
                <p class="text-[13px] text-muted">{{ t('console.dataUsageEnabledHint') }}</p>
              </div>
              <UiSwitch v-model="form.dataUsageEnabled" :label="t('console.dataUsageEnabled')" />
            </div>
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0">
                <p class="text-sm text-ink">{{ t('console.leaderboardOptIn') }}</p>
                <p class="text-[13px] text-muted">{{ t('console.leaderboardOptInHint') }}</p>
              </div>
              <UiSwitch v-model="form.leaderboardOptIn" :label="t('console.leaderboardOptIn')" />
            </div>
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0">
                <p class="text-sm text-ink">{{ t('console.leaderboardMaskName') }}</p>
                <p class="text-[13px] text-muted">{{ t('console.leaderboardMaskNameHint') }}</p>
              </div>
              <UiSwitch v-model="form.leaderboardMaskName" :disabled="!form.leaderboardOptIn" :label="t('console.leaderboardMaskName')" />
            </div>
          </div>
        </UiField>

        <UiField v-if="canAuthorize" :label="t('admin.permissions')">
          <div class="grid gap-x-4 gap-y-2 rounded-control border border-line bg-sunken px-3 py-2.5 sm:grid-cols-2">
            <UiCheckbox
              v-for="permission in PERMISSIONS"
              :key="permission.value"
              :model-value="form.permissions.includes(permission.value)"
              @update:model-value="togglePermission(permission.value, $event)"
            >
              {{ t(permission.labelKey) }}
            </UiCheckbox>
          </div>
        </UiField>

        <UiField v-if="canManageGroups" :label="t('admin.groups')">
          <ConsoleOpsGroupPicker v-model="form.groups" :options="groupOptions" />
        </UiField>
      </div>

      <template #footer>
        <UiButton variant="secondary" @click="dialogOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="save">{{ creating ? t('admin.createUser') : t('common.save') }}</UiButton>
      </template>
    </UiSlidePanel>

    <UiSlidePanel
      v-model:open="subscriptionsOpen"
      size="lg"
      :title="t('admin.manageSubscriptions')"
      :description="t('admin.manageSubscriptionsLead')"
    >
      <div class="space-y-4">
        <UiAlert v-if="subsError" tone="danger">{{ subsError }}</UiAlert>

        <UiCard :title="editingSub ? t('admin.editSubscription') : t('admin.addSubscription')">
          <div class="space-y-4">
            <UiAlert v-if="subFormError" tone="danger">{{ subFormError }}</UiAlert>
            <div class="grid gap-4 sm:grid-cols-2">
              <UiField v-if="editingSub" :label="t('admin.tier')">
                <UiInput :model-value="editingSub.display_name" disabled />
              </UiField>
              <UiField v-else :label="t('admin.tier')" required>
                <UiSelect
                  v-model="subForm.tier_id"
                  :options="subTierOptions"
                  :placeholder="t('common.selectPlaceholder')"
                />
              </UiField>
              <UiField v-if="editingSub" :label="t('admin.billingPeriod')">
                <UiInput :model-value="periodLabel(t, editingSub.billing_period, 'system')" disabled />
              </UiField>
              <UiField v-else :label="t('admin.billingPeriod')" required>
                <UiSelect
                  v-model="subForm.billing_period"
                  :options="subPeriodOptions"
                  :placeholder="t('common.selectPlaceholder')"
                />
              </UiField>
              <UiField
                v-if="!editingSub"
                :label="t('admin.customPeriodDays')"
                :hint="t('admin.customPeriodDaysHint')"
              >
                <UiInput v-model="subForm.period_days" type="number" min="1" max="3650" step="1" mono />
              </UiField>
              <UiField :label="t('admin.periodStart')">
                <UiInput v-model="subForm.start_at" type="datetime-local" />
              </UiField>
              <UiField :label="t('admin.periodEnd')" :hint="editingSub?.status === 'expired' ? t('admin.renewExpiredHint') : ''">
                <UiInput v-model="subForm.end_at" type="datetime-local" />
              </UiField>
            </div>
            <UiCheckbox v-model="subForm.auto_renew">{{ t('admin.autoRenew') }}</UiCheckbox>
            <div v-if="editingSub" class="grid gap-4 sm:grid-cols-2">
              <UiField v-if="editingSub.max_requests_per_period !== null" :label="t('admin.remainingRequests')" :hint="t('admin.remainingRequestsHint', { max: formatNumber(editingSub.max_requests_per_period) })">
                <UiInput v-model="subForm.remaining_requests" type="number" min="0" :max="editingSub.max_requests_per_period" mono />
              </UiField>
              <UiField v-if="editingSub.max_credit_per_period !== null" :label="t('admin.remainingCredit')" :hint="t('admin.remainingCreditHint', { max: formatMoney(editingSub.max_credit_per_period) })">
                <UiInput v-model="subForm.remaining_credit" type="number" min="0" :max="editingSub.max_credit_per_period" step="any" mono />
              </UiField>
            </div>
            <div class="flex justify-end gap-2">
              <UiButton v-if="editingSub" variant="secondary" @click="editingSub = null; resetSubForm()">
                {{ t('common.cancel') }}
              </UiButton>
              <UiButton :loading="busy" @click="saveSubscription">
                {{ editingSub ? t('common.save') : t('admin.addSubscription') }}
              </UiButton>
            </div>
          </div>
        </UiCard>

        <div class="min-w-0 space-y-1">
          <h3 class="text-sm font-semibold text-ink">{{ t('admin.subscriptions') }}</h3>
        </div>

        <UiSkeleton v-if="subsPending" :rows="3" />

        <div v-else-if="!subsError && !subs.length" class="rounded-card border border-line bg-surface p-6 text-center">
          <p class="text-[13px] text-muted">{{ t('admin.noSubscriptionsBody') }}</p>
        </div>

        <UiTable v-else-if="subs.length">
          <thead>
            <tr>
              <th>{{ t('admin.tier') }}</th>
              <th>{{ t('system.remainingQuota') }}</th>
              <th>{{ t('common.status') }}</th>
              <th class="num">{{ t('admin.periodStart') }}</th>
              <th class="num">{{ t('admin.periodEnd') }}</th>
              <th>{{ t('admin.autoRenew') }}</th>
              <th>{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="sub in subs" :key="sub.id">
              <td>
                <p class="font-medium text-ink">{{ sub.display_name }}</p>
                <p class="mt-0.5 text-[13px] text-muted">
                  {{ money(sub.price, sub.currency) }} / {{ periodLabel(t, sub.billing_period, 'system') }}
                </p>
              </td>
              <td>
                <p v-for="line in subQuotaLines(sub)" :key="line" class="whitespace-nowrap text-[13px] text-muted">
                  {{ line }}
                </p>
              </td>
              <td>
                <UiBadge :tone="STATUS_TONES[sub.status]" dot>{{ t(STATUS_KEYS[sub.status]) }}</UiBadge>
              </td>
              <td class="num text-muted whitespace-nowrap">{{ formatDateTime(sub.current_period_start) }}</td>
              <td class="num text-muted whitespace-nowrap">{{ formatDateTime(sub.current_period_end) }}</td>
              <td>{{ sub.auto_renew ? t('system.yes') : t('system.no') }}</td>
              <td>
                <div class="flex gap-1">
                  <UiButton variant="ghost" size="sm" @click="startEditSubscription(sub)">{{ t('common.edit') }}</UiButton>
                  <UiButton variant="ghost" size="sm" @click="openIssueCard(sub)">{{ t('admin.issueResetCard') }}</UiButton>
                  <UiButton variant="ghost" size="sm" @click="resetQuotaTarget = sub">{{ t('admin.resetSubscriptionQuota') }}</UiButton>
                  <UiButton variant="ghost" size="sm" @click="voidTarget = sub">{{ t('admin.void') }}</UiButton>
                  <UiButton variant="ghost" size="sm" class="text-danger" @click="deleteTarget = sub">
                    {{ t('admin.delete') }}
                  </UiButton>
                </div>
              </td>
            </tr>
          </tbody>
        </UiTable>
      </div>
    </UiSlidePanel>

    <UiDialog v-model:open="balanceOpen" size="sm" :title="t('admin.adjustBalance')" :description="t('admin.adjustBalanceLead')">
      <div class="space-y-4">
        <UiAlert v-if="balanceError" tone="danger">{{ balanceError }}</UiAlert>
        <div v-if="balanceUser" class="rounded-control border border-line bg-sunken px-3 py-2.5 text-sm">
          <div class="flex items-center justify-between gap-4">
            <span class="text-muted">{{ t('admin.email') }}</span>
            <span class="font-medium text-ink">{{ balanceUser.email }}</span>
          </div>
          <div class="mt-1.5 flex items-center justify-between gap-4">
            <span class="text-muted">{{ t('admin.currentBalance') }}</span>
            <span class="font-medium text-ink">{{ formatMoney(balanceUser.balance) }}</span>
          </div>
          <div v-if="projectedBalance !== null" class="mt-1.5 flex items-center justify-between gap-4 border-t border-line pt-1.5">
            <span class="text-muted">{{ t('admin.newBalance') }}</span>
            <span class="font-medium text-ink">{{ formatMoney(projectedBalance) }}</span>
          </div>
        </div>
        <UiField :label="t('admin.adjustAmount')" :hint="t('admin.adjustAmountHint')" required>
          <UiInput v-model="balanceForm.amount" type="number" mono />
        </UiField>
        <UiField :label="t('admin.note')" required>
          <UiInput v-model="balanceForm.note" />
        </UiField>
      </div>
      <template #footer>
        <UiButton variant="secondary" @click="balanceOpen = false">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="submitAdjustBalance">{{ t('common.confirm') }}</UiButton>
      </template>
    </UiDialog>

    <UiDialog :open="resetQuotaTarget !== null" size="sm" :title="t('admin.resetSubscriptionQuota')">
      <p class="text-sm text-muted">{{ t('admin.confirmResetSubscriptionQuota') }}</p>
      <template #footer>
        <UiButton variant="secondary" @click="resetQuotaTarget = null">{{ t('common.cancel') }}</UiButton>
        <UiButton :loading="busy" @click="resetSubscriptionQuota">{{ t('common.confirm') }}</UiButton>
      </template>
    </UiDialog>

    <UiDialog :open="voidTarget !== null" size="sm" :title="t('admin.void')">
      <p class="text-sm text-muted">{{ t('admin.confirmVoidSubscription') }}</p>
      <template #footer>
        <UiButton variant="secondary" @click="voidTarget = null">{{ t('common.cancel') }}</UiButton>
        <UiButton variant="danger" :loading="busy" @click="voidSubscription">{{ t('admin.void') }}</UiButton>
      </template>
    </UiDialog>

    <UiDialog :open="deleteTarget !== null" size="sm" :title="t('common.delete')">
      <p class="text-sm text-muted">{{ t('admin.confirmDeleteSubscription') }}</p>
      <template #footer>
        <UiButton variant="secondary" @click="deleteTarget = null">{{ t('common.cancel') }}</UiButton>
        <UiButton variant="danger" :loading="busy" @click="deleteSubscription">{{ t('common.delete') }}</UiButton>
      </template>
    </UiDialog>

    <UiDialog :open="issueCardTarget !== null" :title="t('admin.issueResetCard')" size="md">
      <div class="space-y-4">
        <p v-if="issueCardTarget" class="text-[13px] text-muted">
          {{ t('admin.issueResetCardLead', { plan: issueCardTarget.display_name }) }}
        </p>
        <UiAlert v-if="issueCardError" tone="danger" :title="issueCardError" />
        <UiField :label="t('admin.resetCardQuantity')" :hint="t('admin.resetCardQuantityHint')" required>
          <UiInput v-model="issueCardForm.quantity" type="number" min="1" max="1000" />
        </UiField>
        <UiField :label="t('admin.resetCardExpiresAt')" :hint="t('admin.resetCardExpiresAtHint')">
          <UiInput v-model="issueCardForm.expires_at" type="datetime-local" />
        </UiField>
        <UiField :label="t('admin.resetCardNote')">
          <UiTextarea v-model="issueCardForm.note" :rows="2" />
        </UiField>
      </div>
      <template #footer>
        <UiButton variant="secondary" @click="issueCardTarget = null">{{ t('admin.resetCardFormCancel') }}</UiButton>
        <UiButton :loading="busy" @click="issueResetCards">{{ t('admin.resetCardFormSubmit') }}</UiButton>
      </template>
    </UiDialog>
  </div>
</template>
