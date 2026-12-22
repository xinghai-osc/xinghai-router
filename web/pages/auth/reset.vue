<script setup lang="ts">
import { endpoints, ApiError } from '~/src/api'

const RESET_ERROR_KEYS: Record<string, string> = {
  invalid_token: 'auth.resetInvalidToken',
  rate_limit_exceeded: 'auth.rateLimitExceeded',
}

const route = useRoute()
const { t } = useI18n()
const { settings } = useSiteSettings()
const { toast } = useToast()

const token = computed(() => (typeof route.query.token === 'string' ? route.query.token.trim() : ''))
const form = reactive({ password: '', confirm: '' })
const formError = ref('')
const busy = ref(false)
const done = ref(false)

const title = computed(() => t('auth.resetTitle'))
const lead = computed(() => token.value ? t('auth.newPasswordLead') : '')
const expired = ref(false)

usePageSeo({
  title: () => `${title.value} · ${settings.value.name}`,
  description: () => lead.value,
  noindex: true,
})

function validate(): string {
  if (form.password.length < 8) return t('auth.passwordTooShort')
  if (form.password.length > 72) return t('auth.passwordTooLong')
  if (form.password !== form.confirm) return t('auth.passwordsMismatch')
  return ''
}

async function submit() {
  if (busy.value || done.value) return
  formError.value = ''
  const invalid = validate()
  if (invalid) {
    formError.value = invalid
    return
  }
  busy.value = true
  try {
    await endpoints.confirmPasswordReset(token.value, form.password)
    done.value = true
    toast.success(t('auth.resetSuccess'))
    await navigateTo('/auth')
  } catch (cause) {
    if (cause instanceof ApiError) {
      if (cause.code === 'invalid_token') expired.value = true
      const key = RESET_ERROR_KEYS[cause.code]
      if (key) { formError.value = t(key); return }
    }
    formError.value = cause instanceof Error && cause.message ? cause.message : t('common.requestFailed')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AuthPanel :title="title" :lead="expired ? '' : lead" mode="reset">
    <form v-if="token && !expired" class="space-y-4" novalidate @submit.prevent="submit">
      <UiAlert tone="warn">{{ t('auth.resetRevocationNotice') }}</UiAlert>
      <UiField :label="t('auth.newPassword')" for="auth-reset-password" :hint="t('auth.passwordHint')" required>
        <UiInput id="auth-reset-password" v-model="form.password" type="password" revealable autocomplete="new-password" />
      </UiField>
      <UiField :label="t('auth.confirmPassword')" for="auth-reset-confirm" required>
        <UiInput id="auth-reset-confirm" v-model="form.confirm" type="password" revealable autocomplete="new-password" />
      </UiField>
      <UiAlert v-if="formError" tone="danger" dismissible @dismiss="formError = ''">{{ formError }}</UiAlert>
      <UiButton type="submit" size="lg" block :loading="busy">{{ t('auth.resetTitle') }}</UiButton>
    </form>
    <div v-else class="space-y-4">
      <UiAlert tone="danger">{{ t('auth.resetInvalidToken') }}</UiAlert>
      <UiButton to="/auth?mode=reset" size="lg" block>{{ t('auth.requestNewLink') }}</UiButton>
    </div>
    <template #footer>
      <NuxtLink to="/auth" class="inline-flex min-h-9 items-center text-clay underline-offset-4 hover:underline">{{ t('auth.resetBackToSignIn') }}</NuxtLink>
    </template>
  </AuthPanel>
</template>
