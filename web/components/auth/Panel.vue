<script setup lang="ts">
import { KeyRound, UserRound, UserRoundPlus } from 'lucide-vue-next'

defineProps<{ title: string; lead: string; mode: string }>()
</script>

<template>
  <div class="shell flex min-h-[calc(100dvh-8rem)] items-center justify-center py-8 sm:py-14">
    <section class="w-full max-w-[28rem] rounded-card border border-line bg-surface p-5 sm:p-8">
      <div class="mb-6 flex items-start gap-4">
        <div class="flex size-11 shrink-0 items-center justify-center rounded-control bg-clay-soft text-clay" aria-hidden="true">
          <KeyRound v-if="mode === 'reset'" class="size-5" />
          <UserRoundPlus v-else-if="mode === 'register'" class="size-5" />
          <UserRound v-else class="size-5" />
        </div>
        <div class="min-w-0">
          <h1 class="text-2xl font-semibold tracking-tight text-ink">{{ title }}</h1>
          <p v-if="lead" class="mt-1 text-sm leading-6 text-muted">{{ lead }}</p>
        </div>
      </div>
      <slot />
      <div v-if="$slots.footer" class="mt-6 border-t border-line pt-4 text-center text-sm text-muted">
        <slot name="footer" />
      </div>
    </section>
  </div>
</template>
