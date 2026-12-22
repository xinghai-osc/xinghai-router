<script setup lang="ts">
import { computed, inject, useAttrs } from 'vue'
import { Eye, EyeOff } from 'lucide-vue-next'
import { cn } from '~/lib/utils'
import { uiFieldContextKey } from './field-context'

const model = defineModel<string | number>({ default: '' })

const props = withDefaults(defineProps<{
  type?: string
  placeholder?: string
  disabled?: boolean
  readonly?: boolean
  revealable?: boolean
  invalid?: boolean
  mono?: boolean
  autocomplete?: string
  id?: string
}>(), { type: 'text' })

defineOptions({ inheritAttrs: false })

const attrs = useAttrs()
const { t } = useI18n()
const revealed = ref(false)
const canReveal = computed(() => props.revealable && props.type === 'password')
watch(() => props.disabled, () => { revealed.value = false })
const field = inject(uiFieldContextKey, null)
const inputId = computed(() => props.id ?? field?.id.value)
const describedBy = computed(() => [attrs['aria-describedby'], field?.describedBy.value].filter(value => typeof value === 'string' && value).join(' ') || undefined)
const invalid = computed(() => props.invalid || field?.invalid.value || attrs['aria-invalid'] === true || attrs['aria-invalid'] === 'true')
const required = computed(() => Boolean(field?.required.value || attrs.required === '' || attrs.required === true))
const inputAttrs = computed(() => {
  const { class: _class, style: _style, ...nativeAttrs } = attrs
  return nativeAttrs
})
const rootClass = computed(() => cn('relative flex min-w-0 items-center', typeof attrs.class === 'string' ? attrs.class : undefined))
</script>

<template>
  <div :class="rootClass" :style="attrs.style">
    <span v-if="$slots.leading" class="pointer-events-none absolute left-3 z-10 flex text-faint">
      <slot name="leading" />
    </span>

    <input
      v-bind="inputAttrs"
      :id="inputId"
      v-model="model"
      :type="canReveal && revealed ? 'text' : type"
      :placeholder="placeholder"
      :disabled="disabled"
      :readonly="readonly"
      :autocomplete="autocomplete"
      :aria-describedby="describedBy"
      :aria-invalid="invalid || undefined"
      :aria-required="required || undefined"
      :required="required || undefined"
      :class="cn(
        'ui-input h-10 min-w-0 w-full rounded-control border border-line-strong bg-surface px-3 text-sm leading-6 text-ink',
        'placeholder:text-faint transition-colors duration-150 ease-out motion-reduce:transition-none',
        'enabled:hover:border-faint focus:border-clay focus:outline-2 focus:outline-offset-1 focus:outline-clay/40',
        'disabled:cursor-not-allowed disabled:bg-sunken disabled:text-muted',
        'aria-invalid:border-danger aria-invalid:focus:border-danger aria-invalid:focus:outline-danger/60',
        mono && 'font-mono text-[13px]',
        $slots.leading && 'pl-9',
        ($slots.trailing || canReveal) && 'pr-11',
      )"
    >

    <button
      v-if="canReveal"
      type="button"
      class="absolute right-0 flex size-10 items-center justify-center rounded-control text-muted transition-colors duration-150 ease-out hover:text-ink disabled:cursor-not-allowed"
      :disabled="disabled"
      :aria-label="revealed ? t('auth.hidePassword') : t('auth.showPassword')"
      :aria-controls="inputId"
      @mousedown.prevent
      @click="revealed = !revealed"
    >
      <EyeOff v-if="revealed" class="size-4" aria-hidden="true" />
      <Eye v-else class="size-4" aria-hidden="true" />
    </button>
    <span v-else-if="$slots.trailing" class="absolute right-3 z-10 flex text-faint">
      <slot name="trailing" />
    </span>
  </div>
</template>
