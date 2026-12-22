<script setup lang="ts">
import { Search as SearchIcon } from 'lucide-vue-next'

const { t } = useI18n()
const model = defineModel<string>({ default: '' })

defineProps<{ placeholder?: string }>()
</script>

<template>
  <div class="min-w-0 w-full sm:w-64">
    <UiInput v-model="model" type="search" :placeholder="placeholder || t('common.search')" :aria-label="placeholder || t('common.search')">
      <template #leading>
        <SearchIcon class="size-4" aria-hidden="true" />
      </template>
    </UiInput>
  </div>
</template>
