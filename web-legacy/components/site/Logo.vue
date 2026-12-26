<script setup lang="ts">
import { BRAND_ICON_URL } from '~/src/frontend-version'

const props = defineProps<{ name?: string; iconUrl?: string; compact?: boolean }>()

const { t } = useI18n()
const failed = ref(false)
watch(() => props.iconUrl, () => { failed.value = false })
const displayName = computed(() => props.name || t('common.brand'))
</script>

<template>
  <NuxtLink to="/" class="group inline-flex min-w-0 items-center gap-2.5" :aria-label="`${displayName} · ${t('common.home')}`" :title="compact ? displayName : undefined">
    <span class="inline-flex size-7 shrink-0 transition-transform duration-150 ease-out motion-safe:group-hover:scale-105" aria-hidden="true">
      <img v-if="iconUrl && !failed" :src="iconUrl" alt="" class="size-full rounded-[8px] object-cover" @error="failed = true">
      <img v-else :src="BRAND_ICON_URL" alt="" class="size-full">
    </span>
    <span v-if="!compact" :title="displayName" class="min-w-0 max-w-36 truncate text-base leading-tight font-[650] tracking-[-0.035em] text-ink sm:max-w-52 lg:max-w-64">
      {{ displayName }}
    </span>
  </NuxtLink>
</template>
