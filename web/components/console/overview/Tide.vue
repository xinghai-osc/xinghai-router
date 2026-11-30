<script setup lang="ts">
const width = 800
const height = 180
const highlight = 29
const lines = 41

function wave(u: number, line: number) {
  const t = line / (lines - 1)
  return height * (0.5 + 0.2 * Math.sin(u * 8.8 - 3 + t * 1.6) + 0.11 * Math.sin(u * 17 - 2 + t * 0.5)
    + (t - 0.5) * (0.16 + 0.5 * Math.sin(u * 5.4 - 1.1) ** 2))
}

const contours = Array.from({ length: lines }, (_, line) => Array.from({ length: 101 }, (_, x) =>
  `${x === 0 ? 'M' : 'L'}${x * 8} ${wave(x / 100, line).toFixed(1)}`).join(' '))
</script>

<template>
  <svg class="tide pointer-events-none absolute inset-0 size-full" :viewBox="`0 0 ${width} ${height}`" preserveAspectRatio="none" fill="none" aria-hidden="true" focusable="false">
    <path
      v-for="(d, line) in contours" :key="line" :d="d"
      :stroke="line === highlight ? 'var(--warn)' : 'var(--clay)'"
      :stroke-width="line === highlight ? 2 : 1"
      :opacity="line === highlight ? 1 : 0.24 + line / lines * 0.52"
      vector-effect="non-scaling-stroke"
    />
    <g v-for="u in [0.59, 0.83]" :key="u" :transform="`translate(${u * width} ${wave(u, highlight)})`" stroke="var(--warn)">
      <circle r="5.5" vector-effect="non-scaling-stroke" />
      <circle r="2" fill="var(--warn)" />
    </g>
  </svg>
</template>

<style scoped>
.tide {
  mask-image: linear-gradient(90deg, transparent 10%, color-mix(in srgb, var(--ink) 8%, transparent) 27%, var(--ink) 62%);
}
@media (max-width: 639px) {
  .tide { mask-image: linear-gradient(90deg, transparent 28%, var(--ink) 82%); }
}
</style>
