<script setup lang="ts">
import { TabsIndicator, TabsList, TabsRoot, TabsTrigger } from 'reka-ui'

export interface TabItem { value: string; label: string; count?: number }

const model = defineModel<string>({ required: true })

defineProps<{ items: TabItem[]; disabled?: boolean; stretch?: boolean }>()
</script>

<template>
  <TabsRoot v-model="model" class="min-w-0 max-w-full">
    <TabsList
      class="ui-tabs-list relative flex max-w-full items-stretch gap-1 overflow-x-auto overscroll-x-contain rounded-control border border-line bg-sunken/55 p-1"
      :class="stretch ? 'w-full' : 'w-fit'"
    >
      <TabsIndicator aria-hidden="true" class="tab-indicator inset-y-1 rounded-[max(4px,calc(var(--radius-control-token)-4px))] border border-line bg-surface" />
      <TabsTrigger
        v-for="item in items"
        :key="item.value"
        :value="item.value"
        :disabled="disabled"
        :class="stretch && 'flex-1'"
        class="relative flex min-h-9 shrink-0 items-center justify-center gap-2 rounded-[max(4px,calc(var(--radius-control-token)-4px))] border border-transparent px-3 py-1.5 text-sm font-medium whitespace-nowrap text-muted transition-colors duration-150 ease-out hover:text-ink focus-visible:-outline-offset-2 disabled:cursor-not-allowed data-[state=active]:text-clay"
      >
        {{ item.label }}
        <span
          v-if="item.count !== undefined"
          class="numeric inline-flex min-w-5 items-center justify-center rounded-full border border-line bg-sunken px-1.5 text-2xs leading-5 text-muted"
        >{{ item.count }}</span>
      </TabsTrigger>
    </TabsList>

    <slot />
  </TabsRoot>
</template>
