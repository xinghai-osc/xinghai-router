<script setup lang="ts">
const open = defineModel<boolean>('open', { default: false })

defineProps<{
  title?: string
  description?: string
  size?: 'sm' | 'md' | 'lg'
}>()
</script>

<template>
  <UiDialog v-model:open="open" :title="title" :description="description" :size="size" side-panel>
    <template v-if="$slots.title" #title><slot name="title" /></template>
    <slot />
    <template v-if="$slots.footer" #footer><slot name="footer" /></template>
  </UiDialog>
</template>
