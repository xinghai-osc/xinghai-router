<script setup lang="ts">
import type { Component } from 'vue'

withDefaults(defineProps<{
  pending: boolean
  error?: string | null
  retry?: () => unknown
  empty?: boolean
  emptyIcon?: Component
  emptyTitle: string
  emptyDescription?: string
  rows?: number
}>(), { rows: 6 })

const { t } = useI18n()
</script>

<template>
  <div v-if="pending" class="rounded-card border border-line bg-surface p-4" role="status" aria-busy="true" :aria-label="t('common.loading')">
    <UiSkeleton :rows="rows" />
  </div>
  <UiAlert v-else-if="error" tone="danger" :title="t('common.loadFailed')">
    <p class="[overflow-wrap:anywhere]">{{ error }}</p>
    <UiButton v-if="retry" class="mt-2" variant="secondary" size="sm" @click="retry()">{{ t('common.retry') }}</UiButton>
  </UiAlert>
  <div v-else-if="empty" class="rounded-card border border-line bg-surface" role="status">
    <UiEmptyState :icon="emptyIcon" :title="emptyTitle" :description="emptyDescription">
      <template v-if="$slots['empty-action']" #default><slot name="empty-action" /></template>
    </UiEmptyState>
  </div>
  <slot v-else />
</template>
