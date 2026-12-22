<script setup lang="ts">
import { extractVendors, type SquareModel } from '~/src/marketplace'
import { vendorIcon } from '~/src/vendor-icons'

const props = withDefaults(defineProps<{ models?: SquareModel[] }>(), { models: () => [] })
const { t } = useI18n()
const vendors = computed(() => {
  const liveVendors = extractVendors(props.models).slice(0, 5)
  return liveVendors.length ? liveVendors : [
    { name: 'OpenAI', slug: 'openai', count: 0 },
    { name: 'Anthropic', slug: 'anthropic', count: 0 },
    { name: 'Google', slug: 'google', count: 0 },
    { name: 'DeepSeek', slug: 'deepseek', count: 0 },
    { name: 'Mistral', slug: 'mistral', count: 0 },
  ]
})
const vendorPoints = [
  { x: 246, y: 329 },
  { x: 520, y: 330 },
  { x: 972, y: 302 },
  { x: 1190, y: 330 },
  { x: 1330, y: 204 },
]

function iconSource(name: string, slug: string) {
  return vendorIcon(name, slug)
}
</script>

<template>
  <figure class="flow-art relative mx-auto w-full max-w-[90rem]">
    <svg class="block w-full overflow-visible" viewBox="0 0 1440 560" fill="none" role="img" :aria-labelledby="'flow-title flow-description'">
      <title id="flow-title">{{ t('site.previewRouteLabel') }}</title>
      <desc id="flow-description">{{ t('site.heroBodyTail') }}</desc>

      <defs>
        <linearGradient id="flow-ribbon" x1="70" y1="405" x2="1370" y2="125" gradientUnits="userSpaceOnUse">
          <stop stop-color="var(--clay)" stop-opacity=".02" />
          <stop offset=".2" stop-color="var(--clay)" stop-opacity=".09" />
          <stop offset=".52" stop-color="var(--clay)" stop-opacity=".16" />
          <stop offset=".82" stop-color="var(--clay)" stop-opacity=".08" />
          <stop offset="1" stop-color="var(--clay)" stop-opacity=".015" />
        </linearGradient>
        <linearGradient id="flow-current" x1="30" y1="405" x2="1420" y2="165" gradientUnits="userSpaceOnUse">
          <stop stop-color="var(--clay)" stop-opacity=".12" />
          <stop offset=".42" stop-color="var(--clay)" stop-opacity=".74" />
          <stop offset=".74" stop-color="var(--clay)" stop-opacity=".3" />
          <stop offset="1" stop-color="var(--clay)" stop-opacity=".04" />
        </linearGradient>
        <linearGradient id="flow-thread" x1="80" y1="490" x2="1400" y2="66" gradientUnits="userSpaceOnUse">
          <stop stop-color="var(--clay)" stop-opacity=".025" />
          <stop offset=".48" stop-color="var(--clay)" stop-opacity=".3" />
          <stop offset=".82" stop-color="var(--clay)" stop-opacity=".14" />
          <stop offset="1" stop-color="var(--clay)" stop-opacity=".02" />
        </linearGradient>
        <radialGradient id="flow-light">
          <stop stop-color="var(--clay)" stop-opacity=".22" />
          <stop offset="1" stop-color="var(--clay)" stop-opacity="0" />
        </radialGradient>
        <pattern id="flow-grain" width="19" height="19" patternUnits="userSpaceOnUse">
          <circle cx="1.2" cy="1.2" r="1" fill="var(--clay)" fill-opacity=".25" />
        </pattern>
        <clipPath id="flow-ribbon-clip">
          <path d="M38 383C194 230 333 429 493 344C630 271 667 168 824 207C999 251 1058 431 1200 307C1290 229 1354 157 1434 128L1445 253C1340 283 1293 411 1170 423C1000 443 952 268 823 260C687 248 642 363 502 421C339 488 192 332 38 455Z" />
        </clipPath>
        <filter id="flow-blur" x="-30%" y="-40%" width="160%" height="180%">
          <feGaussianBlur stdDeviation="22" />
        </filter>
      </defs>

      <ellipse cx="750" cy="264" rx="540" ry="250" fill="url(#flow-light)" opacity=".6" />

      <path d="M38 383C194 230 333 429 493 344C630 271 667 168 824 207C999 251 1058 431 1200 307C1290 229 1354 157 1434 128L1445 253C1340 283 1293 411 1170 423C1000 443 952 268 823 260C687 248 642 363 502 421C339 488 192 332 38 455Z" fill="url(#flow-ribbon)" filter="url(#flow-blur)" />
      <path d="M38 383C194 230 333 429 493 344C630 271 667 168 824 207C999 251 1058 431 1200 307C1290 229 1354 157 1434 128L1445 253C1340 283 1293 411 1170 423C1000 443 952 268 823 260C687 248 642 363 502 421C339 488 192 332 38 455Z" fill="url(#flow-grain)" clip-path="url(#flow-ribbon-clip)" opacity=".55" />

      <g class="flow-strokes" stroke-linecap="round" aria-hidden="true">
        <path d="M-25 443C164 237 321 446 488 363C634 291 675 191 825 222C990 256 1068 402 1208 292C1310 211 1370 156 1460 113" stroke="url(#flow-current)" stroke-width="2.4" />
        <path d="M-20 420C169 214 319 427 479 342C626 264 678 151 832 193C1002 239 1073 387 1216 272C1318 190 1380 135 1460 94" stroke="url(#flow-thread)" stroke-width="1.2" />
        <path d="M-18 465C169 276 338 473 510 395C652 331 690 233 830 249C988 268 1063 451 1189 338C1282 255 1354 187 1460 152" stroke="url(#flow-thread)" stroke-width="1.2" />
        <path d="M64 411C203 286 336 416 477 354C623 290 676 183 824 222C982 263 1060 414 1204 298C1294 226 1367 154 1432 132" stroke="url(#flow-current)" stroke-width="1" stroke-dasharray="1 11" class="flow-dashes" />
      </g>

      <g class="flow-particles" fill="var(--clay)" aria-hidden="true">
        <circle r="2.7"><animateMotion dur="5.6s" repeatCount="indefinite" path="M66 404C203 287 336 416 477 354C623 290 676 183 824 222C982 263 1060 414 1204 298C1294 226 1367 154 1432 132" /></circle>
        <circle r="1.7"><animateMotion dur="7.8s" begin="-2.8s" repeatCount="indefinite" path="M-18 420C169 214 319 427 479 342C626 264 678 151 832 193C1002 239 1073 387 1216 272C1318 190 1380 135 1460 94" /></circle>
        <circle r="1.5"><animateMotion dur="8.5s" begin="-5.2s" repeatCount="indefinite" path="M-18 465C169 276 338 473 510 395C652 331 690 233 830 249C988 268 1063 451 1189 338C1282 255 1354 187 1460 152" /></circle>
      </g>

      <g v-for="(vendor, index) in vendors" :key="vendor.slug || vendor.name" class="flow-vendor" :style="{ '--vendor-index': index }">
        <circle :cx="vendorPoints[index]?.x" :cy="vendorPoints[index]?.y" r="26" fill="var(--paper)" fill-opacity=".82" />
        <circle :cx="vendorPoints[index]?.x" :cy="vendorPoints[index]?.y" r="25.5" stroke="var(--clay)" stroke-opacity=".2" />
        <image v-if="iconSource(vendor.name, vendor.slug)" :href="iconSource(vendor.name, vendor.slug)" :x="(vendorPoints[index]?.x ?? 0) - 13" :y="(vendorPoints[index]?.y ?? 0) - 13" width="26" height="26" preserveAspectRatio="xMidYMid meet" />
        <circle v-else :cx="vendorPoints[index]?.x" :cy="vendorPoints[index]?.y" r="3.5" fill="var(--clay)" />
        <text :x="vendorPoints[index]?.x" :y="(vendorPoints[index]?.y ?? 0) + 46" text-anchor="middle" class="vendor-label">{{ vendor.name }}</text>
      </g>

      <g class="flow-center">
        <circle cx="806" cy="232" r="72" fill="url(#flow-light)" />
        <circle cx="806" cy="232" r="31" fill="var(--paper)" />
        <circle cx="806" cy="232" r="30.5" stroke="var(--clay)" stroke-opacity=".4" />
        <circle cx="806" cy="232" r="4" fill="var(--clay)" />
        <circle cx="806" cy="232" r="50" stroke="var(--clay)" stroke-opacity=".12" stroke-dasharray="1 8" />
      </g>
    </svg>
  </figure>
</template>

<style scoped>
.flow-art {
  container-type: inline-size;
}

.vendor-label {
  fill: var(--muted);
  font-family: var(--app-font-sans);
  font-size: 13px;
  font-weight: 550;
}

.flow-vendor {
  transform-box: fill-box;
  transform-origin: center;
  animation: vendor-arrive 560ms cubic-bezier(0.2, 0.7, 0.2, 1) both;
  animation-delay: calc(var(--vendor-index) * 80ms);
}

.flow-particles {
  filter: drop-shadow(0 0 4px color-mix(in srgb, var(--clay) 60%, transparent));
}

@keyframes vendor-arrive {
  from {
    opacity: 0;
    scale: 0.86;
  }
  to {
    opacity: 1;
    scale: 1;
  }
}

@media (max-width: 1023px) {
  .flow-art {
    width: 116%;
    max-width: none;
    margin-left: -8%;
  }

  .vendor-label {
    font-size: 20px;
  }
}

@media (max-width: 639px) {
  .flow-art {
    width: 106%;
    margin-left: -3%;
  }

  .vendor-label {
    font-size: 27px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .flow-vendor {
    animation: none;
  }

  .flow-particles,
  .flow-dashes {
    display: none;
  }
}
</style>
