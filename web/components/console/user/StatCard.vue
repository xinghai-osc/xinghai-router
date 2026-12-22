<script setup lang="ts">
import type { Component } from 'vue'

type Tone = 'accent' | 'success' | 'warn'

withDefaults(defineProps<{
  label: string
  value: string
  hint?: string
  icon?: Component
  loading?: boolean
  tone?: Tone
}>(), { tone: 'accent' })

const TONES: Record<Tone, string> = {
  accent: 'text-muted',
  success: 'text-success',
  warn: 'text-warn',
}
</script>

<template>
  <UiCard flush class="flex h-full flex-col p-3.5 sm:p-4" :aria-busy="loading || undefined">
    <div class="flex items-center justify-between gap-2">
      <p class="min-w-0 text-[13px] leading-5 font-medium text-muted">{{ label }}</p>
      <component :is="icon" v-if="icon" class="size-4 shrink-0" :class="TONES[tone]" aria-hidden="true" />
    </div>
    <UiSkeleton v-if="loading" class="mt-2 h-7 w-24 max-w-full" />
    <p v-else class="numeric mt-2 text-xl leading-tight font-semibold tracking-tight text-ink [overflow-wrap:anywhere] sm:text-2xl" :title="value">{{ value }}</p>
    <p v-if="hint" class="mt-1.5 text-xs leading-5 text-muted">{{ hint }}</p>
  </UiCard>
</template>
