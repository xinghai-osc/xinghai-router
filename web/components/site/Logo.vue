<script setup lang="ts">
const props = defineProps<{ name?: string; iconUrl?: string; compact?: boolean }>()

const { t } = useI18n()
const failed = ref(false)
watch(() => props.iconUrl, () => { failed.value = false })
const displayName = computed(() => props.name || t('common.brand'))
</script>

<template>
  <NuxtLink to="/" class="group inline-flex min-w-0 items-center gap-2.5" :aria-label="t('common.home')">
    <img v-if="iconUrl && !failed" :src="iconUrl" alt="" class="size-7 shrink-0 rounded-control object-cover transition-transform duration-150 group-hover:scale-105" @error="failed = true">
    <svg v-else class="size-7 shrink-0 transition-transform duration-150 group-hover:scale-105" viewBox="0 0 28 28" fill="none" aria-hidden="true">
      <path d="M1 22 6 7h5L6 22zm8 4L17 2h5l-8 24zm10-6 3.5-10H28l-3.5 10z" fill="var(--clay)" />
    </svg>
    <span v-if="!compact" :title="displayName" class="min-w-0 max-w-36 truncate text-lg font-semibold tracking-tight whitespace-nowrap text-ink sm:max-w-52 lg:max-w-64">
      {{ displayName }}
    </span>
  </NuxtLink>
</template>
