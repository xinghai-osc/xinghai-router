<script setup lang="ts">
import { Check, ChevronDown } from 'lucide-vue-next'
import type { TokenUnit } from '~/src/marketplace'

const unit = defineModel<TokenUnit>({ required: true })
const { t } = useI18n()
const options = [
  { value: 'M', label: 'site.sqUnitHintMillion' },
  { value: 'K', label: 'site.sqUnitHintThousand' },
] as const
</script>

<template>
  <UiDropdownMenu>
    <template #trigger>
      <button type="button" class="inline-flex min-h-10 shrink-0 items-center gap-1 rounded-control px-2 text-[13px] text-muted hover:bg-sunken hover:text-ink" :aria-label="t('site.sqUnitLabel')">
        {{ t(unit === 'M' ? 'site.sqUnitMillion' : 'site.sqUnitThousand') }}
        <span class="hidden sm:inline">{{ t('site.sqTokens') }}</span>
        <ChevronDown class="size-3.5" aria-hidden="true" />
      </button>
    </template>
    <UiDropdownItem v-for="option in options" :key="option.value" :aria-current="unit === option.value" @select="unit = option.value">
      {{ t(option.label) }} <Check v-if="unit === option.value" class="ml-auto size-4" aria-hidden="true" />
    </UiDropdownItem>
  </UiDropdownMenu>
</template>
