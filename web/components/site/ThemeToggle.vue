<script setup lang="ts">
import { Check, Moon, Palette, Sun } from 'lucide-vue-next'

const { mode, preset, presets, toggleMode, setPreset } = useTheme()
const { t } = useI18n()
</script>

<template>
  <div class="flex items-center gap-0.5">
    <UiDropdownMenu align="end">
      <template #trigger>
        <button
          type="button"
          class="toolbar-trigger"
          :aria-label="t('theme.choosePreset', { name: t(`theme.${preset}Label`) })"
          :title="t('theme.choosePreset', { name: t(`theme.${preset}Label`) })"
        >
          <Palette class="size-[18px]" aria-hidden="true" />
        </button>
      </template>

      <UiDropdownItem as="label">{{ t('common.theme') }}</UiDropdownItem>
      <UiDropdownItem
        v-for="item in presets"
        :key="item.value"
        :aria-current="preset === item.value ? 'true' : undefined"
        @select="setPreset(item.value)"
      >
        <span class="flex shrink-0 items-center -space-x-1">
          <span
            v-for="(color, index) in item.swatch"
            :key="index"
            class="size-3 rounded-full border border-line"
            :style="{ backgroundColor: color }"
          />
        </span>
        <span class="min-w-0 flex-1">
          <span class="block truncate">{{ t(`theme.${item.value}Label`) }}</span>
          <span class="block truncate text-2xs text-faint">{{ t(`theme.${item.value}Hint`) }}</span>
        </span>
        <Check v-if="preset === item.value" class="size-3.5 shrink-0 text-clay" aria-hidden="true" />
      </UiDropdownItem>
    </UiDropdownMenu>

    <button
      type="button"
      class="toolbar-trigger"
      :aria-label="mode === 'dark' ? t('common.lightMode') : t('common.darkMode')"
      :title="mode === 'dark' ? t('common.lightMode') : t('common.darkMode')"
      @click="toggleMode"
    >
      <Sun class="hidden size-[18px] dark:block" aria-hidden="true" />
      <Moon class="size-[18px] dark:hidden" aria-hidden="true" />
    </button>
  </div>
</template>
