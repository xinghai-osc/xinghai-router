<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'
import type { SquareModel } from '~/src/marketplace'
import { extractVendors, squareModelKey } from '~/src/marketplace'

const props = withDefaults(defineProps<{
  models: SquareModel[]
  loading?: boolean
  error?: string
  maxVendors?: number
  perVendor?: number
}>(), { maxVendors: 6, perVendor: 5 })

defineEmits<{ retry: [] }>()

const { t } = useI18n()

const vendors = computed(() => {
  const ordered = extractVendors(props.models).slice(0, props.maxVendors)
  return ordered.map(vendor => ({
    ...vendor,
    models: props.models.filter(model => model.vendor_name === vendor.name).slice(0, props.perVendor),
  }))
})
</script>

<template>
  <section class="border-y border-line bg-sunken/50">
    <div class="shell py-20 md:py-24">
      <div class="flex flex-wrap items-end justify-between gap-4">
        <div class="max-w-xl space-y-3">
          <p class="text-2xs font-medium tracking-wide text-clay uppercase">{{ t('site.wallEyebrow') }}</p>
          <h2 class="display text-4xl text-ink md:text-5xl">{{ t('site.wallTitle') }}</h2>
          <p class="text-muted">{{ t('site.wallLead') }}</p>
        </div>
        <UiButton to="/models" variant="secondary">
          {{ t('site.wallCta') }}
          <ArrowRight class="size-4" />
        </UiButton>
      </div>

      <SiteDataLoader v-if="loading" class="mt-12" />

      <UiAlert v-else-if="error" class="mt-12" tone="danger" :title="t('site.sqErrorTitle')">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <p>{{ error }}</p>
          <UiButton variant="secondary" size="sm" @click="$emit('retry')">{{ t('common.retry') }}</UiButton>
        </div>
      </UiAlert>

      <UiEmptyState
        v-else-if="!vendors.length"
        class="mt-12"
        :title="t('site.wallEmptyTitle')"
        :description="t('site.wallEmptyBody')"
      />

      <div v-else class="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <article
          v-for="vendor in vendors"
          :key="vendor.name"
          class="group min-w-0 rounded-card border border-line bg-surface p-6 transition-colors duration-150 ease-out hover:border-clay/35"
        >
          <NuxtLink :to="{ path: '/models', query: { vendor: vendor.name } }" class="flex items-center gap-3 rounded-control hover:text-clay">
            <span class="transition-transform duration-150 ease-out group-hover:scale-105">
              <SiteVendorMark :name="vendor.name" :slug="vendor.slug" />
            </span>
            <div class="min-w-0">
              <p class="truncate text-sm font-semibold text-ink">{{ vendor.name }}</p>
              <p class="numeric text-2xs text-faint">{{ t('site.wallModelCount', { count: vendor.count }) }}</p>
            </div>
            <ArrowRight class="ml-auto size-4 shrink-0 text-clay" aria-hidden="true" />
          </NuxtLink>

          <ul class="mt-4 border-t border-line pt-2">
            <li v-for="model in vendor.models" :key="squareModelKey(model)">
              <NuxtLink
                :to="{ path: '/models', query: { vendor: vendor.name, model: model.model } }"
                class="block truncate rounded-control py-2 font-mono text-[13px] text-muted transition-colors duration-150 ease-out hover:text-clay"
                :aria-label="t('site.sqOpenDetail', { model: model.model })"
              >{{ model.model }}</NuxtLink>
            </li>
          </ul>
        </article>
      </div>
    </div>
  </section>
</template>
