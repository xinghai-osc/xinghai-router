<script setup lang="ts">
import type { Component } from 'vue'

const props = withDefaults(defineProps<{
  pending: boolean
  retry?: () => unknown
  error: string
  empty: boolean
  emptyTitle: string
  emptyDescription?: string
  emptyIcon?: Component
  rows?: number
}>(), { rows: 5 })
</script>

<template>
  <ConsoleOpsListState v-bind="props">
    <template v-if="$slots['empty-action']" #empty-action><slot name="empty-action" /></template>
    <slot />
  </ConsoleOpsListState>
</template>
