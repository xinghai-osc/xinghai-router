<script setup lang="ts">
import { Check, Languages } from 'lucide-vue-next'

const { locale, locales, t, setLocale } = useI18n()
defineOptions({ inheritAttrs: false })
</script>

<template>
  <UiDropdownMenu align="end">
    <template #trigger>
      <button
        v-bind="$attrs"
        type="button"
        class="toolbar-trigger"
        :aria-label="t('common.language')"
        :title="t('common.language')"
      >
        <Languages class="size-[18px]" aria-hidden="true" />
      </button>
    </template>

    <UiDropdownItem as="label">{{ t('common.language') }}</UiDropdownItem>
    <UiDropdownItem v-for="item in locales" :key="item.value" :aria-current="locale === item.value ? 'true' : undefined" @select="setLocale(item.value)">
      <span class="numeric w-6 shrink-0 text-2xs text-faint">{{ item.short }}</span>
      <span class="min-w-0 flex-1 truncate">{{ item.label }}</span>
      <Check v-if="locale === item.value" class="size-3.5 shrink-0 text-clay" aria-hidden="true" />
    </UiDropdownItem>
  </UiDropdownMenu>
</template>
