<script setup lang="ts">
import { computed, provide, useId } from 'vue'
import { uiFieldContextKey } from './field-context'

const props = defineProps<{
  label?: string
  hint?: string
  error?: string
  required?: boolean
  for?: string
}>()

const generatedId = useId()
const fieldId = computed(() => props.for || `field-${generatedId}`)
const hintId = computed(() => props.hint && !props.error ? `${fieldId.value}-hint` : undefined)
const errorId = computed(() => props.error ? `${fieldId.value}-error` : undefined)
const describedBy = computed(() => [hintId.value, errorId.value].filter(Boolean).join(' ') || undefined)
const invalid = computed(() => Boolean(props.error))
const required = computed(() => Boolean(props.required))

provide(uiFieldContextKey, { id: fieldId, describedBy, invalid, required })
</script>

<template>
  <div class="min-w-0 space-y-1.5">
    <label v-if="label" :for="fieldId" class="flex flex-wrap items-center gap-1 text-[13px] leading-5 font-medium text-ink">
      {{ label }}
      <span v-if="required" aria-hidden="true" class="text-danger">*</span>
    </label>

    <slot />

    <p v-if="error" :id="errorId" role="alert" class="text-[13px] leading-5 wrap-anywhere text-danger">{{ error }}</p>
    <p v-else-if="hint" :id="hintId" class="text-[13px] leading-5 wrap-anywhere text-muted">{{ hint }}</p>
  </div>
</template>
