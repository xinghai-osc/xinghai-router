<script setup lang="ts">
const props = defineProps<{ code: string }>()
const lines = computed(() => props.code.split('\n').map(line => {
  const parts = line.split(/("(?:[^"\\]|\\.)*"|https?:\/\/[^'\s]+|\b(?:curl|import|from|OpenAI)\b|-[Hd]\b)/g)
  return parts.map((value, index) => {
    if (index % 2 === 0) return { value, tone: '' }
    if (value.startsWith('"') && parts[index + 1]?.startsWith(':')) return { value, tone: 'text-muted' }
    if (value.startsWith('"') || value.startsWith('http')) return { value, tone: 'text-clay' }
    return { value, tone: 'font-semibold' }
  })
}))
</script>

<template>
  <span v-for="(line, index) in lines" :key="index" class="line" :data-line="index + 1"><span v-for="(part, i) in line" :key="i" :class="part.tone">{{ part.value }}</span>{{ index < lines.length - 1 ? '\n' : '' }}</span>
</template>

<style scoped>
@media (min-width: 40rem) {
  .line {
    position: relative;
    display: block;
    padding-left: 2.5em;
  }
  .line::before {
    content: attr(data-line);
    position: absolute;
    left: 0;
    width: 1.4em;
    text-align: right;
    color: var(--faint);
    user-select: none;
  }
}
</style>
