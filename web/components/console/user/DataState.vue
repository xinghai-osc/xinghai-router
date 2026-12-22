<script setup lang="ts">
import type { Component } from 'vue'

const props = withDefaults(defineProps<{
  pending: boolean
  retry?: () => unknown
  error?: string | null
  empty?: boolean
  rows?: number
  emptyIcon?: Component
  emptyTitle: string
  emptyDescription?: string
}>(), { rows: 4 })
</script>

<template>
  <ConsoleOpsListState v-bind="props">
    <template v-if="$slots['empty-action']" #empty-action><slot name="empty-action" /></template>
    <slot />
  </ConsoleOpsListState>
</template>
