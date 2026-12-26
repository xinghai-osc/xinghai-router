<script setup lang="ts">
import { useClipboard } from '@vueuse/core'
import { Check, Copy } from 'lucide-vue-next'
import { TabsContent, TabsIndicator, TabsList, TabsRoot, TabsTrigger } from 'reka-ui'

const { t } = useI18n()
const { settings } = useSiteSettings()
const origin = ref('https://your-gateway.example.com')
onMounted(() => { origin.value = window.location.origin })
const baseUrl = computed(() => `${(settings.value.api_base_urls?.[0] || origin.value).replace(/\/+$/, '')}/api/v1`)
const shellUrl = computed(() => baseUrl.value.replaceAll("'", '%27'))

const props = defineProps<{ model?: string }>()
const active = ref('curl')
const modelLiteral = computed(() => JSON.stringify(props.model || t('site.previewFallbackModel')).replaceAll("'", '\\u0027'))
const sampleId = useId()

const samples = computed(() => [
  {
    value: 'curl',
    label: t('site.codeCurl'),
    code: `curl '${shellUrl.value}/chat/completions' \\
  -H "Authorization: Bearer $XINGHAI_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": ${modelLiteral.value},
    "messages": [{"role": "user", "content": "${t('site.codeGreeting')}"}]
  }'`,
  },
  {
    value: 'python',
    label: t('site.codePython'),
    code: `import os
from openai import OpenAI

client = OpenAI(
    base_url=${JSON.stringify(baseUrl.value)},
    api_key=os.environ["XINGHAI_API_KEY"],
)

response = client.chat.completions.create(
    model=${modelLiteral.value},
    messages=[{"role": "user", "content": "${t('site.codeGreeting')}"}],
)`,
  },
  {
    value: 'anthropic',
    label: t('site.codeAnthropic'),
    code: `curl '${shellUrl.value}/messages' \\
  -H "x-api-key: $XINGHAI_API_KEY" \\
  -H "anthropic-version: 2023-06-01" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": ${modelLiteral.value},
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "${t('site.codeGreeting')}"}]
  }'`,
  },
])

const current = computed(() => samples.value.find(sample => sample.value === active.value) ?? samples.value[0]!)
const { copy, copied, text } = useClipboard({ copiedDuring: 1600, legacy: true })
const copiedCurrent = computed(() => copied.value && text.value === current.value.code)
</script>

<template>
  <TabsRoot v-model="active" class="min-w-0 overflow-hidden rounded-card border border-line bg-surface text-left">
    <div class="flex items-center justify-between gap-1 border-b border-line px-1 sm:px-3">
      <TabsList class="relative flex min-w-0 overflow-x-auto" :aria-label="t('site.codeLanguage')">
        <TabsIndicator aria-hidden="true" class="tab-indicator bottom-0 h-0.5 bg-clay" />
        <TabsTrigger
          v-for="sample in samples"
          :id="`${sampleId}-${sample.value}-tab`"
          :key="sample.value"
          :value="sample.value"
          :aria-controls="`${sampleId}-${sample.value}-panel`"
          class="min-h-12 shrink-0 px-2 pb-0.5 text-xs font-medium text-muted transition-colors duration-150 ease-out hover:text-ink focus-visible:-outline-offset-4 data-[state=active]:text-clay sm:px-3"
        >{{ sample.label }}</TabsTrigger>
      </TabsList>
      <button
        type="button"
        class="inline-flex min-h-11 shrink-0 items-center gap-2 rounded-control px-3 text-xs font-medium text-muted transition-colors duration-150 ease-out hover:bg-sunken hover:text-ink focus-visible:-outline-offset-2"
        :aria-label="copiedCurrent ? t('common.copied') : t('site.codeCopy')"
        @click="copy(current.code)"
      >
        <Check v-if="copiedCurrent" class="animate-check size-3.5 text-success" aria-hidden="true" />
        <Copy v-else class="size-3.5" aria-hidden="true" />
        <span class="sr-only sm:not-sr-only" aria-live="polite">{{ copiedCurrent ? t('common.copied') : t('common.copy') }}</span>
      </button>
    </div>

    <TabsContent
      v-for="sample in samples"
      :id="`${sampleId}-${sample.value}-panel`"
      :key="sample.value"
      :value="sample.value"
      :aria-labelledby="`${sampleId}-${sample.value}-tab`"
      class="min-w-0 motion-safe:data-[state=active]:animate-fade"
    >
      <pre tabindex="0" :aria-label="t('site.codeTerminal')" class="overflow-x-auto p-card font-mono text-xs leading-6 text-ink focus-visible:-outline-offset-4 sm:text-[13px]"><code><slot name="code" :code="sample.code">{{ sample.code }}</slot></code></pre>
    </TabsContent>
  </TabsRoot>
</template>
