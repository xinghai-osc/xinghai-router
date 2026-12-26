<script setup lang="ts">
import { BRAND_ICON_URL } from '~/src/frontend-version'

const props = defineProps<{ iconUrl?: string }>()
const failed = ref(false)
watch(() => props.iconUrl, () => { failed.value = false })
</script>

<template>
  <span class="inline-flex shrink-0" aria-hidden="true">
    <img v-if="iconUrl && !failed" :src="iconUrl" alt="" class="size-full rounded-control object-cover" @error="failed = true">
    <img v-else :src="BRAND_ICON_URL" alt="" class="size-full">
  </span>
</template>
