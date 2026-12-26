<script setup lang="ts">
const props = defineProps<{ name?: string; iconUrl?: string; compact?: boolean }>()

const { t } = useI18n()
const displayName = computed(() => props.name || t('common.brand'))
</script>

<template>
  <NuxtLink to="/" class="group inline-flex min-w-0 items-center gap-2.5 rounded-control" :aria-label="`${displayName} · ${t('common.home')}`" :title="compact ? displayName : undefined">
    <SiteBrandMark :icon-url="iconUrl" class="size-8 transition-transform duration-150 ease-out motion-safe:group-hover:scale-105" />
    <span v-if="!compact" :title="displayName" class="min-w-0 max-w-36 truncate text-lg leading-tight font-[650] tracking-[-0.035em] text-ink sm:max-w-52 sm:text-[19px] lg:max-w-64">
      {{ displayName }}
    </span>
  </NuxtLink>
</template>
