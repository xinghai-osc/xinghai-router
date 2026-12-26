<script setup lang="ts">
import claude from '@lobehub/icons-static-svg/icons/claude-color.svg?url&no-inline'
import deepseek from '@lobehub/icons-static-svg/icons/deepseek-color.svg?url&no-inline'
import doubao from '@lobehub/icons-static-svg/icons/doubao-color.svg?url&no-inline'
import gemini from '@lobehub/icons-static-svg/icons/gemini-color.svg?url&no-inline'
import glm from '@lobehub/icons-static-svg/icons/zhipu-color.svg?url&no-inline'
import llama from '@lobehub/icons-static-svg/icons/meta-color.svg?url&no-inline'
import minimax from '@lobehub/icons-static-svg/icons/minimax-color.svg?url&no-inline'
import mistral from '@lobehub/icons-static-svg/icons/mistral-color.svg?url&no-inline'
import qwen from '@lobehub/icons-static-svg/icons/qwen-color.svg?url&no-inline'
import step from '@lobehub/icons-static-svg/icons/stepfun-color.svg?url&no-inline'
import type { SquareModel } from '~/src/marketplace'

const props = withDefaults(defineProps<{ model: SquareModel; size?: 'sm' | 'md' | 'lg' }>(), { size: 'md' })
const marks: Record<string, string> = { claude, deepseek, doubao, gemini, glm, llama, minimax, mistral, qwen, step }
const artwork = computed(() => {
  const family = props.model.model.split('/').at(-1)?.toLowerCase().match(/^[a-z]+/)?.[0]
  return family && Object.hasOwn(marks, family) ? marks[family] : undefined
})
const sizes = {
  sm: 'size-8 rounded-control [&_img]:size-5 [&_.vendor-icon]:size-5',
  md: 'size-11 rounded-xl [&_img]:size-[26px] [&_.vendor-icon]:size-[26px]',
  lg: 'size-12 rounded-card sm:size-16 [&_img]:size-7 sm:[&_img]:size-9 [&_.vendor-icon]:size-7 sm:[&_.vendor-icon]:size-9',
}
</script>

<template>
  <span class="inline-grid shrink-0 place-items-center border border-line bg-paper text-ink" :class="sizes[size]" aria-hidden="true">
    <img v-if="artwork" :src="artwork" alt="" class="object-contain">
    <SiteVendorMark v-else :name="model.vendor_name" :slug="model.vendor_slug" class="size-full! bg-transparent! text-current!" />
  </span>
</template>
