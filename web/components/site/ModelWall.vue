<script setup lang="ts">
import { extractVendors, type SquareModel } from '~/src/marketplace'

const props = defineProps<{ models: SquareModel[]; loading: boolean; error: string }>()
defineEmits<{ retry: [] }>()

const { t } = useI18n()
const vendors = computed(() => extractVendors(props.models).slice(0, 4))
</script>

<template>
  <section class="border-y border-line bg-surface/40" :aria-label="t('site.wallTitle')">
    <div class="shell flex min-h-28 items-center justify-center py-4">
      <div v-if="loading" class="grid w-full max-w-4xl grid-cols-2 gap-6 sm:grid-cols-4" role="status" :aria-label="t('site.dataLoading')">
        <UiSkeleton v-for="i in 4" :key="i" class="mx-auto h-6 w-28" />
      </div>
      <UiAlert v-else-if="error" tone="danger" :title="t('site.sqErrorTitle')">
        <UiButton variant="secondary" size="sm" @click="$emit('retry')">{{ t('common.retry') }}</UiButton>
      </UiAlert>
      <UiEmptyState v-else-if="!vendors.length" class="py-2 sm:py-2" :title="t('site.wallEmptyTitle')" />
      <nav v-else class="stagger-in flex w-full max-w-5xl flex-wrap justify-center gap-y-2 sm:flex-nowrap" :aria-label="t('site.sqVendorLabel')">
        <NuxtLink
          v-for="vendor in vendors"
          :key="vendor.name"
          :to="{ path: '/models', query: { vendor: vendor.name } }"
          class="group inline-flex min-h-11 w-1/2 min-w-0 items-center justify-center gap-1 rounded-control px-2 text-base font-semibold tracking-tight text-ink/80 transition-colors duration-150 ease-out hover:text-clay sm:w-1/4 sm:text-lg lg:text-xl"
          :aria-label="t('site.sqVendorChipLabel', { name: vendor.name, count: vendor.count })"
        >
          <SiteVendorMark :name="vendor.name" :slug="vendor.slug" size="lg" class="bg-transparent! text-current! transition-transform duration-150 ease-out motion-safe:group-hover:scale-110" />
          <span class="truncate">{{ vendor.name }}</span>
        </NuxtLink>
      </nav>
    </div>
  </section>
</template>
