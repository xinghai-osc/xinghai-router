<script setup lang="ts">
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
import { formatNumber } from '~/src/format'

const props = withDefaults(defineProps<{
  page: number
  pageSize: string
  total: number
  pageSizeOptions?: string[]
}>(), { pageSizeOptions: () => ['20', '50', '100'] })

const emit = defineEmits<{
  'update:page': [value: number]
  'update:pageSize': [value: string]
}>()

const { t } = useI18n()

const sizeId = useId()
const pageSizeNumber = computed(() => Math.max(1, parseInt(props.pageSize, 10) || 1))
const totalPages = computed(() => Math.max(1, Math.ceil(props.total / pageSizeNumber.value)))

function goToPage(next: number) {
  if (next < 1 || next > totalPages.value) return
  emit('update:page', next)
}
</script>

<template>
  <div class="flex min-w-0 flex-wrap items-center justify-between gap-x-4 gap-y-2 pt-2">
    <p class="numeric text-xs text-muted" aria-live="polite">{{ t('common.totalItems', { total: formatNumber(total) }) }}</p>
    <div class="contents sm:flex sm:flex-wrap sm:items-center sm:gap-4">
      <div class="flex items-center gap-2">
        <label :for="sizeId" class="text-xs text-muted">{{ t('admin.pageSize') }}</label>
        <div class="w-20">
          <UiSelect
            :id="sizeId"
            :model-value="pageSize"
            :options="pageSizeOptions.map(value => ({ value, label: value }))"
            size="sm"
            @update:model-value="emit('update:pageSize', String($event))"
          />
        </div>
      </div>
      <div class="flex w-full items-center justify-between gap-2 sm:w-auto">
        <UiButton variant="secondary" size="sm" :disabled="page <= 1" @click="goToPage(page - 1)">
          <ChevronLeft class="size-4" aria-hidden="true" />{{ t('common.prev') }}
        </UiButton>
        <span class="numeric text-[13px] text-muted">{{ t('admin.pageOf', { page, pages: totalPages }) }}</span>
        <UiButton variant="secondary" size="sm" :disabled="page >= totalPages" @click="goToPage(page + 1)">
          {{ t('common.next') }}<ChevronRight class="size-4" aria-hidden="true" />
        </UiButton>
      </div>
    </div>
  </div>
</template>