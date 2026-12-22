<script setup lang="ts">
defineProps<{ lead?: string }>()
</script>

<template>
  <div class="flex min-w-0 flex-wrap items-center justify-between gap-x-6 gap-y-3">
    <p v-if="lead" class="min-w-0 flex-1 basis-64 text-[13px] leading-6 text-muted [overflow-wrap:anywhere]">{{ lead }}</p>
    <div v-if="$slots.actions" class="flex min-w-0 max-w-full flex-wrap items-center gap-2 sm:ml-auto sm:justify-end">
      <slot name="actions" />
    </div>
  </div>
</template>
