<script setup lang="ts">
import { X } from 'lucide-vue-next'
import {
  DialogClose, DialogContent, DialogDescription, DialogOverlay,
  DialogPortal, DialogRoot, DialogTitle,
} from 'reka-ui'
import { cn } from '~/lib/utils'

const open = defineModel<boolean>('open', { default: false })

withDefaults(defineProps<{
  title?: string
  description?: string
  size?: 'sm' | 'md' | 'lg'
  zIndex?: number
  sidePanel?: boolean
}>(), { size: 'md', zIndex: 50 })

const WIDTHS = { sm: 'max-w-md', md: 'max-w-xl', lg: 'max-w-3xl' }

const { t } = useI18n()
</script>

<template>
  <DialogRoot v-model:open="open">
    <DialogPortal>
      <DialogOverlay
        class="animate-fade fixed inset-0 bg-[var(--overlay)] backdrop-blur-sm"
        :style="{ zIndex }"
      />

      <DialogContent
        :style="{ zIndex }"
        v-bind="description ? {} : { 'aria-describedby': undefined }"
        :class="cn(
          'ui-dialog-content fixed flex flex-col overflow-hidden bg-surface shadow-pop focus:outline-none',
          sidePanel
            ? 'animate-slide-in inset-y-0 right-0 h-dvh w-full border-l border-line pt-[env(safe-area-inset-top)]'
            : 'animate-pop top-1/2 left-1/2 max-h-[calc(100dvh-2rem)] w-[calc(100%-1.5rem)] -translate-x-1/2 -translate-y-1/2 rounded-card border border-line sm:max-h-[90dvh]',
          sidePanel && size === 'lg' ? 'max-w-2xl' : WIDTHS[size],
        )"
      >
        <header class="flex max-h-[35dvh] shrink-0 items-start justify-between gap-3 overflow-y-auto border-b border-line px-card py-4">
          <div class="min-w-0 wrap-anywhere">
            <DialogTitle class="text-base font-semibold tracking-tight text-ink">
              <slot name="title">{{ title }}</slot>
            </DialogTitle>
            <DialogDescription v-if="description" class="mt-1 text-[13px] leading-5 text-muted">
              {{ description }}
            </DialogDescription>
          </div>
          <DialogClose
            class="-my-1.5 -mr-2 flex size-10 shrink-0 items-center justify-center rounded-control text-muted transition-colors duration-150 ease-out hover:bg-sunken hover:text-ink focus-visible:outline-2 focus-visible:outline-clay"
            :aria-label="t('common.close')"
          >
            <X class="size-4" />
          </DialogClose>
        </header>

        <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain p-card">
          <slot />
        </div>

        <footer v-if="$slots.footer" class="flex max-h-[35dvh] shrink-0 flex-wrap items-center justify-end gap-2 overflow-y-auto border-t border-line bg-sunken/25 px-card py-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
          <slot name="footer" />
        </footer>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
