<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'

const { settings } = useSiteSettings()
const { t } = useI18n()
const { models, loading, loaded, error, loadCatalog } = useCatalog()
const siteOrigin = useSiteOrigin()
const exampleModel = computed(() => {
  const candidates = models.value.filter(model =>
    (!model.input_modalities?.length || model.input_modalities.includes('text'))
    && (!model.output_modalities?.length || model.output_modalities.includes('text')))
  const featured = settings.value.featured_enabled && candidates.find(model => model.model === settings.value.featured_model)
  return (featured || candidates[0])?.model
})

onMounted(() => { void loadCatalog() })

usePageSeo({
  title: () => `${settings.value.name} · ${t('common.tagline')}`,
  description: () => t('site.metaDescription'),
  structuredData: () => ({
    '@context': 'https://schema.org',
    '@type': 'WebSite',
    name: settings.value.name,
    url: siteOrigin.value,
    description: t('site.metaDescription'),
  }),
})
</script>

<template>
  <div>
    <SiteHero />
    <SiteModelWall :models="models" :loading="loading || (!loaded && !error)" :error="error" @retry="loadCatalog(true)" />
    <SiteFeatureGrid />
    <section id="quickstart" class="shell" aria-labelledby="quickstart-title">
      <div class="grid items-center gap-7 border-t border-line py-12 md:py-16 lg:grid-cols-[2fr_3fr] lg:gap-12">
        <div class="scroll-reveal max-w-md">
          <h2 id="quickstart-title" class="display text-3xl text-ink">{{ t('site.heroExample') }}</h2>
          <p class="mt-4 text-pretty text-sm leading-7 text-muted wrap-anywhere">{{ t('site.quickstartHint') }}</p>
          <div class="mt-3 flex flex-wrap items-center gap-x-6 text-sm font-semibold">
            <NuxtLink to="/console/keys" class="inline-flex min-h-11 items-center gap-2 text-clay hover:underline">
              {{ t('site.quickstartCreateKey') }} <ArrowRight class="size-4" aria-hidden="true" />
            </NuxtLink>
            <NuxtLink to="/models" class="inline-flex min-h-11 items-center text-muted hover:text-ink">{{ t('site.wallCta') }}</NuxtLink>
          </div>
        </div>
        <SiteCodeSample class="scroll-reveal" :model="exampleModel" />
      </div>
    </section>
    <SiteVideo />
  </div>
</template>
