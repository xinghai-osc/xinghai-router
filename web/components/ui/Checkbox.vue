<script setup lang="ts">
import { Check } from 'lucide-vue-next'
import { CheckboxIndicator, CheckboxRoot } from 'reka-ui'

const model = defineModel<boolean>({ default: false })

defineProps<{ disabled?: boolean; id?: string; label?: string; ariaLabel?: string }>()
</script>

<template>
  <label :class="['inline-flex min-h-6 items-center gap-2.5', disabled ? 'cursor-not-allowed opacity-45' : 'cursor-pointer']">
    <CheckboxRoot
      :id="id"
      v-model="model"
      :aria-label="ariaLabel"
      :disabled="disabled"
      class="flex size-[18px] shrink-0 items-center justify-center rounded-[5px] border border-line-strong bg-surface transition-colors duration-150 ease-out enabled:hover:border-clay focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-clay data-[state=checked]:border-clay data-[state=checked]:bg-clay"
    >
      <CheckboxIndicator class="flex text-clay-ink">
        <Check class="animate-check size-3" stroke-width="3" />
      </CheckboxIndicator>
    </CheckboxRoot>
    <span v-if="label || $slots.default" class="text-sm text-ink select-none">
      <slot>{{ label }}</slot>
    </span>
  </label>
</template>
