<script setup lang="ts">
import { Loader2 } from 'lucide-vue-next'
import { cn } from '~/lib/utils'

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger' | 'link'
type Size = 'sm' | 'md' | 'lg' | 'icon'

const props = withDefaults(defineProps<{
  class?: string
  variant?: Variant
  size?: Size
  loading?: boolean
  disabled?: boolean
  type?: 'button' | 'submit' | 'reset'
  to?: string
  href?: string
  block?: boolean
}>(), { variant: 'primary', size: 'md', type: 'button' })

const VARIANTS: Record<Variant, string> = {
  primary: 'border border-transparent bg-clay text-clay-ink hover:bg-clay-hover active:translate-y-px',
  secondary: 'border border-line-strong bg-surface text-ink hover:border-faint hover:bg-sunken active:translate-y-px',
  ghost: 'border border-transparent text-muted hover:bg-sunken hover:text-ink',
  danger: 'border border-danger/25 bg-danger-soft text-danger hover:bg-danger/15 active:translate-y-px',
  link: 'text-clay underline-offset-4 hover:underline',
}

const SIZES: Record<Size, string> = {
  sm: 'min-h-8 gap-1.5 py-1 px-3 text-[13px]',
  md: 'min-h-10 gap-2 py-2 px-4 text-sm',
  lg: 'min-h-12 gap-2 py-2.5 px-6 text-[15px]',
  icon: 'size-9 justify-center',
}

const tag = computed(() => (props.to ? resolveComponent('NuxtLink') : props.href ? 'a' : 'button'))
const isDisabled = computed(() => props.disabled || props.loading)

function guardActivation(event: MouseEvent) {
  if (!isDisabled.value) return
  event.preventDefault()
  event.stopImmediatePropagation()
}
</script>

<template>
  <component
    :is="tag"
    :to="to"
    :href="href"
    :type="to || href ? undefined : type"
    :disabled="tag === 'button' ? isDisabled : undefined"
    :aria-busy="loading || undefined"
    :aria-disabled="isDisabled || undefined"
    :tabindex="isDisabled && (to || href) ? -1 : undefined"
    :class="cn(
      `ui-button ui-button-${variant}`,
      'relative inline-flex max-w-full shrink-0 items-center justify-center rounded-button text-center leading-5 font-medium transition-[background-color,border-color,color,opacity,translate] duration-150 ease-out motion-reduce:transition-none',
      'disabled:pointer-events-none disabled:opacity-45 aria-disabled:pointer-events-none aria-disabled:opacity-45',
      VARIANTS[variant],
      SIZES[size],
      block && 'w-full',
      props.class,
    )"
    @click.capture="guardActivation"
    @auxclick.capture="guardActivation"
  >
    <Loader2 v-if="loading" class="absolute size-4 animate-spin" aria-hidden="true" />
    <span class="inline-flex min-w-0 items-center justify-center gap-[inherit] wrap-anywhere" :class="loading && 'opacity-0'">
      <slot />
    </span>
  </component>
</template>
