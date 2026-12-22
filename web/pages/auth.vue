<script setup lang="ts">
import { ArrowLeft, Github, LockKeyhole, Mail, UserRound } from 'lucide-vue-next'
import { endpoints, ApiError } from '~/src/api'
import { GEETEST_CANCELLED } from '~/composables/useGeetest'
import { CORPTCHA_CANCELLED, CORPTCHA_UNAVAILABLE } from '~/composables/useCorptcha'

const RESEND_SECONDS = 60

// Backend error codes that have friendlier localised text than the raw English
// message the Go handlers emit. Anything unmapped falls back to that message.
const AUTH_ERROR_KEYS: Record<string, string> = {
  account_restricted: 'auth.accountRestricted',
  email_not_allowed: 'auth.emailNotAllowed',
  invalid_credentials: 'auth.invalidCredentials',
  rate_limit_exceeded: 'auth.rateLimitExceeded',
  captcha_failed: 'auth.captchaRequired',
  code_required: 'auth.codeRequired',
  invalid_code: 'auth.invalidCode',
  invalid_invitation_code: 'auth.invalidInvitationCode',
  conflict: 'auth.emailOrUsernameExists',
  email_send_failed: 'auth.emailSendFailed',
}

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const { settings } = useSiteSettings()
const { authenticated, loadAccount, signIn } = useAccount()
const { toast } = useToast()
const { prepare: prepareRiskContext } = useRiskContext()
const { challenge: geetestChallenge } = useGeetest()
const { challenge: corptchaChallenge } = useCorptcha()

const routeMode = computed(() => route.query.mode === 'register' ? 'register' : route.query.mode === 'reset' ? 'reset' : 'signin')
const mode = ref<string>(routeMode.value)
watch(routeMode, next => { mode.value = next })
const form = reactive({ name: '', email: '', password: '', code: '', invitationCode: typeof route.query.invite === 'string' ? route.query.invite : '' })
const formError = ref('')
const invalidField = ref('')
const fieldMessage = ref('')
const oauthPending = ref('')
const busy = ref(false)
const sending = ref(false)
const cooldown = ref(0)
const resetSent = ref(false)
let cooldownTimer: ReturnType<typeof setInterval> | null = null

const isRegister = computed(() => mode.value === 'register')
const isReset = computed(() => mode.value === 'reset')
const tier = computed(() => (typeof route.query.tier === 'string' ? route.query.tier : ''))
const period = computed(() => (typeof route.query.period === 'string' ? route.query.period : ''))
/** Effective captcha provider as resolved by the Go service. */
const captchaProvider = computed(() => settings.value.captcha_provider ?? '')
const geetestCaptchaId = computed(() => settings.value.geetest_captcha_id ?? '')
const corptchaSiteKey = computed(() => settings.value.corptcha_site_id ?? '')
const captchaEnabled = computed(() =>
  captchaProvider.value === 'geetest' ? geetestCaptchaId.value !== '' : captchaProvider.value === 'corptcha' ? corptchaSiteKey.value !== '' : false,
)
const emailCodeEnabled = computed(() => Boolean(settings.value.email_verification_enabled))

// Registration always verifies the captcha at submit (like sign-in and reset);
// when email verification is also on, the code is verified in addition.
const captchaOnSubmit = computed(() => captchaEnabled.value)

const tabs = computed(() => [
  { value: 'signin', label: t('common.signIn') },
  { value: 'register', label: t('common.signUp') },
])

const title = computed(() => (isRegister.value ? t('auth.signUpTitle') : isReset.value ? t('auth.resetTitle') : t('auth.signInTitle')))
const lead = computed(() => (isRegister.value ? t('auth.signUpLead') : isReset.value ? t('auth.resetLead') : t('auth.signInLead')))

usePageSeo({
  title: () => `${title.value} · ${settings.value.name}`,
  description: () => lead.value,
  noindex: true,
})

watch(mode, (next) => {
  if (routeMode.value !== next && route.path === '/auth') {
    void router.replace({ query: { ...route.query, mode: next === 'signin' ? undefined : next } })
  }
  formError.value = ''
  resetSent.value = false
  invalidField.value = ''
  form.password = ''
  form.code = ''
})

function stopCooldown() {
  if (!cooldownTimer) return
  clearInterval(cooldownTimer)
  cooldownTimer = null
}

function startCooldown() {
  stopCooldown()
  cooldown.value = RESEND_SECONDS
  cooldownTimer = setInterval(() => {
    cooldown.value -= 1
    if (cooldown.value <= 0) stopCooldown()
  }, 1000)
}

onBeforeUnmount(stopCooldown)

onMounted(async () => {
  await loadAccount()
  if (authenticated.value && route.path === '/auth' && !busy.value) await navigateTo(consoleTarget())
})

/** Post-sign-in destination. `redirect` (e.g. a shared redeem link) wins over
 * the console; only same-origin relative paths are accepted. A `tier` from a
 * public plan card opens the console subscriptions view with that tier chosen. */
function consoleTarget() {
  const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
  if (redirect && redirect.startsWith('/') && !redirect.startsWith('//') && !redirect.includes('\\') && !Array.from(redirect).some(char => char.charCodeAt(0) < 32) && !/^\/auth(?:[/?#]|$)/.test(redirect)) return redirect
  if (!tier.value) return { path: '/console' }
  return {
    path: '/console/subscriptions',
    query: period.value ? { tier: tier.value, period: period.value } : { tier: tier.value },
  }
}

function showError(field: string, key: string) {
  invalidField.value = field
  fieldMessage.value = t(key)
  void nextTick(() => document.getElementById(`auth-${field}`)?.focus())
  return false
}

function validateEmail() {
  const field = isReset.value ? 'reset-email' : 'email'
  return /^[^\s@]+@[^\s@]+$/.test(form.email.trim()) || showError(field, 'auth.emailInvalid')
}

function validate() {
  if (isRegister.value && !form.name.trim()) return showError('name', 'auth.nameRequired')
  if (isRegister.value && !validateEmail()) return false
  if (!form.email.trim()) return showError('email', 'auth.identityRequired')
  if (form.password.length < 8) return showError('password', 'auth.passwordTooShort')
  if (form.password.length > 72) return showError('password', 'auth.passwordTooLong')
  if (isRegister.value && emailCodeEnabled.value && !form.code.trim()) return showError('code', 'auth.codeRequired')
  return true
}

/**
 * Runs the active provider's challenge and resolves with the payload the Go
 * handlers expect: captcha_token/captcha_purpose for Corptcha, the Geetest
 * fields otherwise. Resolves to null when the challenge was dismissed or
 * could not be shown.
 */
async function runCaptcha(purpose: string): Promise<Record<string, string> | null> {
  try {
    if (captchaProvider.value === 'corptcha') {
      return await corptchaChallenge(corptchaSiteKey.value, purpose)
    }
    return await geetestChallenge(geetestCaptchaId.value)
  } catch (cause) {
    const reason = cause instanceof Error ? cause.message : ''
    const cancelled = reason === GEETEST_CANCELLED || reason === CORPTCHA_CANCELLED
    formError.value = cancelled || reason === CORPTCHA_UNAVAILABLE ? t('auth.captchaRequired') : t('auth.captchaUnavailable')
    return null
  }
}

function describe(cause: unknown): string {
  if (cause instanceof ApiError) {
    const key = AUTH_ERROR_KEYS[cause.code]
    if (key) return t(key)
  }
  return cause instanceof Error && cause.message ? cause.message : t('common.requestFailed')
}

async function sendCode() {
  if (sending.value || busy.value || cooldown.value > 0) return
  invalidField.value = ''
  formError.value = ''
  if (!validateEmail()) return
  const email = form.email.trim()
  sending.value = true
  try {
    let captcha: Record<string, string> | null = null
    if (captchaEnabled.value) {
      captcha = await runCaptcha('email_code')
      if (!captcha) return
    }
    await endpoints.sendEmailCode(email, captcha ?? undefined)
    toast.success(t('auth.codeSent'))
    startCooldown()
  } catch (cause) {
    formError.value = describe(cause)
  } finally {
    sending.value = false
  }
}

async function submitReset() {
  if (busy.value || resetSent.value) return
  formError.value = ''
  const email = form.email.trim()
  invalidField.value = ''
  if (!validateEmail()) return
  busy.value = true
  try {
    let captcha: Record<string, string> | null = null
    if (captchaEnabled.value) {
      captcha = await runCaptcha('reset')
      if (!captcha) return
    }
    await endpoints.requestPasswordReset(email, captcha ?? undefined)
    resetSent.value = true
  } catch (cause) {
    formError.value = describe(cause)
  } finally {
    busy.value = false
  }
}

async function startOAuth(provider: string) {
  if (busy.value || !import.meta.client) return
  busy.value = true
  oauthPending.value = provider
  formError.value = ''
  try {
    const contextId = await prepareRiskContext('oauth')
    const query = contextId ? `?risk_context_id=${encodeURIComponent(contextId)}` : ''
    window.location.assign(`/api/auth/oauth/${encodeURIComponent(provider)}${query}`)
  } catch (cause) {
    formError.value = describe(cause)
    oauthPending.value = ''
    busy.value = false
  }
}

async function submit() {
  if (busy.value || sending.value) return
  formError.value = ''
  invalidField.value = ''
  if (!validate()) return
  const registering = isRegister.value
  busy.value = true
  try {
    let captcha: Record<string, string> | null = null
    if (captchaOnSubmit.value) {
      captcha = await runCaptcha(registering ? 'register' : 'login')
      if (!captcha) return
    }
    const email = form.email.trim()
    if (registering) {
      const risk_context_id = await prepareRiskContext('register')
      await endpoints.register({ name: form.name.trim(), email, password: form.password, code: form.code.trim(), invitation_code: form.invitationCode.trim(), risk_context_id, ...captcha })
    } else {
      await endpoints.login({ email, password: form.password, ...captcha })
    }
    form.password = ''
    await signIn()
    toast.success(registering ? t('auth.signUpSuccess') : t('auth.signInSuccess'))
    await navigateTo(consoleTarget())
  } catch (cause) {
    formError.value = describe(cause)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <NuxtPage v-if="route.path !== '/auth'" />
  <AuthPanel v-else :title="title" :lead="lead" :mode="mode">
    <UiTabs v-if="!isReset" v-model="mode" stretch :items="tabs" :disabled="busy || sending" class="mb-5" />
    <form v-if="!isReset" :key="mode" class="space-y-4" novalidate @submit.prevent="submit" @input="invalidField = ''">
      <UiField v-if="isRegister" :label="t('auth.displayName')" for="auth-name" :error="invalidField === 'name' ? fieldMessage : ''" required>
        <UiInput id="auth-name" v-model="form.name" autocomplete="nickname" :placeholder="t('auth.displayNamePlaceholder')">
          <template #leading><UserRound class="size-4" aria-hidden="true" /></template>
        </UiInput>
      </UiField>

      <UiField :label="isRegister ? t('auth.email') : t('auth.emailOrUsername')" for="auth-email" :error="invalidField === 'email' ? fieldMessage : ''" required>
        <UiInput
          id="auth-email"
          v-model="form.email"
          :type="isRegister ? 'email' : 'text'"
          :autocomplete="isRegister ? 'email' : 'username'"
          :placeholder="isRegister ? t('auth.emailPlaceholder') : t('auth.emailOrUsernamePlaceholder')"
          autocapitalize="none"
          :spellcheck="false"
        >
          <template #leading><Mail class="size-4" aria-hidden="true" /></template>
        </UiInput>
      </UiField>

      <UiField
        :label="t('auth.password')"
        for="auth-password"
        :hint="isRegister ? t('auth.passwordHint') : undefined"
        :error="invalidField === 'password' ? fieldMessage : ''"
        required
      >
        <UiInput id="auth-password" v-model="form.password" type="password" revealable :autocomplete="isRegister ? 'new-password' : 'current-password'">
          <template #leading><LockKeyhole class="size-4" aria-hidden="true" /></template>
        </UiInput>
      </UiField>

      <div v-if="!isRegister && emailCodeEnabled" class="-mt-2 flex justify-end">
        <button type="button" class="min-h-8 text-[13px] text-clay underline-offset-4 hover:underline" :disabled="busy" @click="mode = 'reset'">
          {{ t('auth.forgotPassword') }}
        </button>
      </div>

      <UiField v-if="isRegister && emailCodeEnabled" :label="t('auth.emailCode')" for="auth-code" :error="invalidField === 'code' ? fieldMessage : ''" required>
        <div class="flex flex-wrap items-center gap-2">
          <UiInput id="auth-code" v-model="form.code" class="flex-1 basis-32" inputmode="numeric" autocomplete="one-time-code" :placeholder="t('auth.emailCodePlaceholder')" />
          <UiButton variant="secondary" :loading="sending" :disabled="busy || cooldown > 0" @click="sendCode">
            {{ cooldown > 0 ? t('auth.resendIn', { seconds: cooldown }) : t('auth.sendCode') }}
          </UiButton>
        </div>
      </UiField>

      <UiField v-if="isRegister && settings.invitations_enabled" :label="t('auth.invitationCode')" for="auth-invitation" :hint="t('auth.invitationCodeHint')">
        <UiInput id="auth-invitation" v-model="form.invitationCode" autocomplete="off" mono :placeholder="t('auth.invitationCodePlaceholder')" />
      </UiField>

      <UiAlert v-if="formError" tone="danger" dismissible @dismiss="formError = ''">{{ formError }}</UiAlert>

      <p v-if="settings.risk_probe?.enabled && (isRegister || settings.oauth_providers?.length)" class="text-xs leading-relaxed text-muted">
        {{ t('auth.riskProbeNotice') }}
        <NuxtLink to="/privacy#collected" class="text-clay underline-offset-4 hover:underline">{{ t('site.riskProbePrivacyLink') }}</NuxtLink>
      </p>

      <UiButton type="submit" size="lg" block :loading="busy && !oauthPending" :disabled="busy || sending">
        {{ isRegister ? t('common.signUp') : t('common.signIn') }}
      </UiButton>

      <template v-if="!isRegister && settings.oauth_providers?.length">
        <div class="flex items-center gap-3 text-xs text-muted">
          <span class="h-px flex-1 bg-line" />{{ t('auth.orContinueWith') }}<span class="h-px flex-1 bg-line" />
        </div>
        <div class="grid gap-2">
          <UiButton v-for="provider in settings.oauth_providers" :key="provider" variant="secondary" block :disabled="busy" :loading="oauthPending === provider" @click="startOAuth(provider)">
            <Github v-if="provider === 'github'" class="size-4" aria-hidden="true" />
            {{ t('auth.oauthContinue', { provider: provider === 'github' ? 'GitHub' : provider }) }}
          </UiButton>
        </div>
      </template>
    </form>

    <form v-else class="space-y-4" novalidate @submit.prevent="submitReset" @input="invalidField = ''; resetSent = false">
      <UiField :label="t('auth.email')" for="auth-reset-email" :error="invalidField === 'reset-email' ? fieldMessage : ''" required>
        <UiInput id="auth-reset-email" v-model="form.email" type="email" autocomplete="email" :placeholder="t('auth.emailPlaceholder')">
          <template #leading><Mail class="size-4" aria-hidden="true" /></template>
        </UiInput>
      </UiField>
      <UiAlert v-if="formError" tone="danger" dismissible @dismiss="formError = ''">{{ formError }}</UiAlert>
      <UiAlert v-if="resetSent" tone="success" dismissible @dismiss="resetSent = false">{{ t('auth.resetSent') }}</UiAlert>
      <UiButton type="submit" size="lg" block :loading="busy" :disabled="resetSent">{{ t('auth.sendResetLink') }}</UiButton>
    </form>
    <template v-if="isReset" #footer>
      <button type="button" class="inline-flex min-h-9 items-center gap-2 text-clay underline-offset-4 hover:underline" :disabled="busy" @click="mode = 'signin'">
        <ArrowLeft class="size-4" aria-hidden="true" />{{ t('auth.resetBackToSignIn') }}
      </button>
    </template>
  </AuthPanel>
</template>
