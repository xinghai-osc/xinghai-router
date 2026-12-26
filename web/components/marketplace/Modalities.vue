<script setup lang="ts">
import { modalityKeys, type Modality } from '~/src/marketplace'

const props = defineProps<{ values: string[] }>()
const { t, locale } = useI18n()
const label = computed(() => props.values.map(value => Object.hasOwn(modalityKeys, value)
  ? t(modalityKeys[value as Modality]) : value).join(locale.value === 'en' ? ', ' : '、'))
</script>

<template>
  <span class="wrap-anywhere">{{ label || t('site.sqUnavailable') }}</span>
</template>
