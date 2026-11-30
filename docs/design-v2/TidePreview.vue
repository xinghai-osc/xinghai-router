<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Activity, Asterisk, Orbit, Waves } from 'lucide-vue-next'

const data = [
  4.62, 5.38, 4.91, 6.28, 5.72, 4.04, 4.58, 6.72, 6.28, 7.56, 6.08, 7.14, 8.03,
  8.42,
]
const days = ref(14)
const points = computed(() => data.slice(-days.value))
const total = computed(() =>
  points.value.reduce((sum, value) => sum + value, 0).toFixed(2),
)
const tide = ref(null)

function paintTide() {
  const canvas = tide.value
  if (!canvas) return
  const { width, height } = canvas.getBoundingClientRect()
  const ratio = Math.min(devicePixelRatio, 2)
  canvas.width = Math.round(width * ratio)
  canvas.height = Math.round(height * ratio)
  const ctx = canvas.getContext('2d')
  ctx.scale(ratio, ratio)
  ctx.fillStyle = '#12323b'
  ctx.fillRect(0, 0, width, height)
  ctx.fillStyle = '#64898c66'
  for (let x = 10; x < width; x += 16)
    for (let y = 8; y < height; y += 16) ctx.fillRect(x, y, 1, 1)
  const yAt = (u, t) =>
    height *
    (0.35 +
      0.19 * Math.sin(u * 8.8 - 3 + t * 1.6) +
      0.11 * Math.sin(u * 17 - 2 + t * 0.5) +
      (t - 0.5) * (0.16 + 0.5 * Math.pow(Math.sin(u * 5.4 - 1.1), 2)))
  for (let line = 0; line < 49; line++) {
    const t = line / 48
    ctx.beginPath()
    ctx.strokeStyle =
      line === 35
        ? '#ffda92'
        : `rgba(${80 + Math.round(55 * t)},${170 + Math.round(60 * t)},${168 + Math.round(52 * t)},${0.32 + t * 0.48})`
    ctx.lineWidth = line === 35 ? 2 : 0.95
    for (let x = 0; x <= width + 3; x += 3) {
      const y = yAt(x / width, t)
      if (x === 0) ctx.moveTo(x, y)
      else ctx.lineTo(x, y)
    }
    ctx.stroke()
  }
  for (const u of [0.59, 0.83]) {
    const x = u * width,
      y = yAt(u, 35 / 48)
    ctx.beginPath()
    ctx.arc(x, y, 6, 0, 2 * Math.PI)
    ctx.strokeStyle = '#ffda92'
    ctx.lineWidth = 1
    ctx.stroke()
    ctx.beginPath()
    ctx.arc(x, y, 2.8, 0, 2 * Math.PI)
    ctx.fillStyle = '#ffda92'
    ctx.fill()
  }
}
let observer
onMounted(() => {
  observer = new ResizeObserver(paintTide)
  observer.observe(tide.value)
  paintTide()
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <header>
    <div class="nav">
      <div class="brand">
        <span class="mark" aria-hidden="true"><i></i><i></i><i></i></span>星海
        Router
      </div>
      <div class="navitems">
        <span class="active">工作台</span><span>模型广场</span
        ><span>API 密钥</span><span>用量账单</span>
      </div>
      <span class="demo">V2 风格预览</span>
    </div>
  </header>
  <main>
    <div class="intro">
      <div>
        <p class="eyebrow">WORKSPACE / OVERVIEW</p>
        <h1>工作台总览</h1>
      </div>
      <p class="date">2026.11.30 <span>／ 星期一</span></p>
    </div>
    <section class="hero">
      <canvas ref="tide" aria-hidden="true" />
      <div class="hero-top">
        <div>
          <h2 class="hero-label">
            <Activity
              :size="16"
              class="activity-icon"
              aria-hidden="true"
            />今日网关请求
          </h2>
          <p class="readout">128,460</p>
          <p>
            <span class="up">↗ 18.6%</span
            ><span class="context">较昨日同期</span>
          </p>
        </div>
        <span class="status">网关运行正常</span>
      </div>
      <div class="metrics">
        <div class="metric">
          <p>今日 Token 用量</p>
          <strong>8.42</strong><small>M</small>
        </div>
        <div class="metric">
          <p>请求成功率</p>
          <strong>99.98</strong><small>%</small>
        </div>
        <div class="metric">
          <p>平均首 Token 延迟</p>
          <strong>286</strong><small>ms</small>
        </div>
      </div>
    </section>
    <div class="grid">
      <section class="card">
        <div class="cardhead">
          <h2>Token 用量趋势</h2>
          <div class="switch" aria-label="统计周期">
            <button
              v-for="period in [7, 14]"
              :key="period"
              type="button"
              :aria-pressed="days === period"
              @click="days = period"
            >
              {{ period }} 天
            </button>
          </div>
        </div>
        <div class="charttotal" aria-live="polite">
          <strong id="total">{{ total }}</strong
          ><span class="unit">M tokens</span>
        </div>
        <div class="legend"><span>输入</span><span>输出</span></div>
        <div class="plot">
          <div class="scale"><span>10M</span><span>5M</span><span>0</span></div>
          <div
            class="bars"
            role="img"
            :aria-label="`最近 ${days} 天每日 Token 用量（百万）：${points.join('，')}`"
          >
            <div
              v-for="(value, i) in points"
              :key="i"
              class="bar"
              :style="{
                height: `${value * 10}%`,
                '--split': `${70 + ((30 - days + i) % 4) * 3}%`,
              }"
              :title="`11/${31 - days + i} · ${value.toFixed(2)}M tokens`"
            />
          </div>
        </div>
        <div class="axis">
          <span
            v-for="day in [31 - days, 31 - days + Math.floor(days / 2), 30]"
            :key="day"
            >11/{{ day }}</span
          >
        </div>
      </section>
      <section class="card">
        <div class="cardhead">
          <h2>模型调用占比</h2>
          <span class="meta">今日 · 请求数</span>
        </div>
        <div class="model">
          <span class="symbol" aria-hidden="true"><Orbit :size="18" /></span>
          <div><b>GPT-5</b><small>OpenAI</small></div>
          <div class="share">
            48%
            <div class="track"><i style="width: 48%"></i></div>
          </div>
        </div>
        <div class="model">
          <span class="symbol" aria-hidden="true"><Asterisk :size="19" /></span>
          <div><b>Claude Sonnet 4.5</b><small>Anthropic</small></div>
          <div class="share">
            32%
            <div class="track"><i style="width: 32%"></i></div>
          </div>
        </div>
        <div class="model">
          <span class="symbol" aria-hidden="true"><Waves :size="18" /></span>
          <div><b>DeepSeek V3.2</b><small>DeepSeek</small></div>
          <div class="share">
            20%
            <div class="track"><i style="width: 20%"></i></div>
          </div>
        </div>
      </section>
    </div>
    <footer>
      <span>XINGHAI ROUTER</span><span>潮汐控制台 · 演示数据</span>
    </footer>
  </main>
</template>

<style>
:root {
  --bg: #0c1721;
  --panel: #12212c;
  --sea: #0e2e39;
  --ink: #eff4ee;
  --muted: #a4b9bf;
  --line: #30414b;
  --cyan: #74e3d4;
  --gold: #ffd387;
  --sans: Inter, 'Noto Sans CJK SC', 'Microsoft YaHei', sans-serif;
  --mono: 'IBM Plex Mono', 'DejaVu Sans Mono', monospace;
}
* {
  box-sizing: border-box;
}
body {
  margin: 0;
  background: var(--bg);
  color: var(--ink);
  font: 15px/1.5 var(--sans);
}
header {
  border-bottom: 1px solid var(--line);
}
.nav,
main {
  max-width: 1440px;
  margin: auto;
  padding: 0 clamp(20px, 4.4vw, 76px);
}
.nav {
  height: 72px;
  display: flex;
  align-items: center;
  gap: 55px;
}
.brand {
  display: flex;
  align-items: center;
  gap: 11px;
  font-size: 21px;
  font-weight: 750;
  letter-spacing: -0.7px;
}
.mark {
  display: flex;
  align-items: center;
  gap: 3px;
  transform: skew(-18deg);
  height: 28px;
}
.mark i {
  width: 6px;
  background: var(--cyan);
  height: 18px;
}
.mark i:nth-child(2) {
  height: 29px;
}
.mark i:last-child {
  height: 12px;
}
.navitems {
  display: flex;
  align-self: stretch;
  gap: 30px;
  color: var(--muted);
  font-size: 14px;
}
.navitems span {
  display: grid;
  align-items: center;
}
.navitems .active {
  color: var(--ink);
  border-bottom: 3px solid var(--cyan);
  padding-top: 3px;
}
.demo {
  margin-left: auto;
  color: var(--muted);
  font-size: 12px;
  border: 1px solid var(--line);
  padding: 4px 10px;
  border-radius: 20px;
  white-space: nowrap;
}
.intro {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 20px;
  margin: 30px 0 20px;
}
.eyebrow,
.unit,
.date,
.meta,
.model small,
footer {
  font: 11px/1.5 var(--mono);
  letter-spacing: 0.09em;
  color: var(--muted);
}
h1,
h2,
h3,
p {
  margin: 0;
}
h1 {
  font-size: clamp(32px, 3.1vw, 48px);
  letter-spacing: -2px;
  line-height: 1.25;
}
.date {
  letter-spacing: 0;
  margin-bottom: 5px;
}
.hero {
  isolation: isolate;
  overflow: hidden;
  position: relative;
  background: var(--sea);
  border: 1px solid #36515a;
  border-radius: 18px;
  padding: 28px 32px 0;
}
.hero canvas {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  z-index: -2;
}
.hero:after {
  content: '';
  position: absolute;
  inset: 0;
  z-index: -1;
  background: linear-gradient(
    90deg,
    #102e38 5%,
    #102e38ef 22%,
    transparent 59%
  );
  pointer-events: none;
}
.hero-top {
  display: flex;
  justify-content: space-between;
  align-items: start;
}
.hero-label {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 16px;
}
.activity-icon {
  color: var(--cyan);
}
.readout {
  font: 540 clamp(52px, 5.5vw, 88px)/1.14 var(--sans);
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.055em;
  margin: 6px 0 5px;
}
.up {
  color: var(--gold);
  font: 14px var(--mono);
}
.context {
  color: var(--muted);
  font-size: 12px;
  margin-left: 8px;
}
.status {
  border: 1px solid #53817d;
  background: #102e38e6;
  border-radius: 30px;
  padding: 4px 10px;
  font-size: 12px;
  white-space: nowrap;
}
.status:before {
  content: '';
  width: 6px;
  height: 6px;
  display: inline-block;
  background: var(--cyan);
  border-radius: 50%;
  margin-right: 7px;
}
.metrics {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  border-top: 1px solid #57727a77;
  margin-top: 24px;
  padding: 17px 0 19px;
  background: linear-gradient(90deg, transparent, #102e38a3);
  gap: 16px;
}
.metric + .metric {
  border-left: 1px solid #57727a77;
  padding-left: 25px;
}
.metric p {
  color: #c3d7d9;
  font-size: 12px;
}
.metric strong {
  font: 500 26px/1.3 var(--mono);
  letter-spacing: -1.4px;
}
.metric small {
  font: 12px var(--mono);
  margin-left: 4px;
  color: #c3d7d9;
}
.grid {
  display: grid;
  grid-template-columns: minmax(0, 1.64fr) minmax(288px, 1fr);
  gap: 18px;
  margin-top: 18px;
}
.card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 24px 26px;
}
.card headgroup,
.cardhead {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
h2 {
  font-size: 20px;
  letter-spacing: -0.6px;
}
.switch {
  display: flex;
  background: var(--bg);
  border-radius: 8px;
  padding: 3px;
  gap: 2px;
}
.switch button {
  background: none;
  color: var(--muted);
  border: 0;
  border-radius: 5px;
  padding: 5px 10px;
  font: 12px var(--sans);
  cursor: pointer;
}
.switch button[aria-pressed='true'] {
  background: #304550;
  color: var(--ink);
}
button:focus-visible {
  outline: 2px solid var(--gold);
}
.charttotal {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin: 18px 0 3px;
}
.charttotal strong {
  font: 32px/1.2 var(--sans);
  letter-spacing: -1.3px;
}
.unit {
  letter-spacing: 0;
}
.legend {
  display: flex;
  gap: 14px;
  color: var(--muted);
  font-size: 11px;
}
.legend span:before {
  content: '';
  background: var(--cyan);
  width: 7px;
  height: 7px;
  display: inline-block;
  margin-right: 5px;
  border-radius: 1px;
}
.legend span + span:before {
  background: var(--gold);
}
.plot {
  margin-top: 14px;
  display: grid;
  grid-template-columns: 31px 1fr;
  height: 98px;
}
.scale {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  font: 10px var(--mono);
  color: var(--muted);
}
.bars {
  display: flex;
  gap: clamp(4px, 1vw, 16px);
  align-items: flex-end;
  padding: 0 4px;
  background: repeating-linear-gradient(
    to top,
    var(--line) 0 1px,
    transparent 1px 50%
  );
  border-top: 1px solid var(--line);
}
.bar {
  background: linear-gradient(
    to top,
    #42a99f,
    var(--cyan) var(--split),
    var(--gold) var(--split)
  );
  flex: 1;
  border-radius: 3px 3px 0 0;
  max-width: 46px;
}
.axis {
  display: flex;
  justify-content: space-between;
  margin: 6px 0 0 32px;
  font: 10px var(--mono);
  color: var(--muted);
}
.meta {
  letter-spacing: 0;
}
.model {
  display: grid;
  grid-template-columns: 32px 1fr auto;
  gap: 12px;
  align-items: center;
  padding: 15px 0;
  border-bottom: 1px solid var(--line);
}
.model:last-child {
  border: 0;
  padding-bottom: 0;
}
.model:first-of-type {
  margin-top: 5px;
}
.symbol {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border-radius: 9px;
  background: #253a44;
  color: var(--cyan);
  font: 18px var(--mono);
}
.model:nth-last-child(2) .symbol {
  color: var(--gold);
}
.model:last-child .symbol {
  color: #acb8fd;
}
.model b {
  font-size: 14px;
  font-weight: 550;
}
.model small {
  display: block;
  font-size: 10px;
  letter-spacing: 0.01em;
}
.share {
  font: 16px var(--mono);
  text-align: right;
}
.track {
  width: 58px;
  height: 3px;
  background: var(--line);
  margin-top: 5px;
  border-radius: 8px;
}
.track i {
  display: block;
  background: var(--cyan);
  height: 100%;
  border-radius: 8px;
}
footer {
  display: flex;
  justify-content: space-between;
  border-top: 1px solid var(--line);
  margin: 24px 0 20px;
  padding: 12px 0 0;
  font-size: 10px;
}
@media (max-width: 800px) {
  .nav {
    gap: 25px;
  }
  .navitems {
    gap: 16px;
  }
  .grid {
    grid-template-columns: 1fr;
  }
  .hero {
    padding: 22px 22px 0;
  }
  .intro {
    margin-top: 22px;
  }
}
@media (max-width: 600px) {
  .nav {
    height: 58px;
  }
  .navitems {
    display: none;
  }
  .brand {
    font-size: 18px;
  }
  .intro {
    align-items: start;
  }
  .date {
    font-size: 10px;
    align-self: end;
  }
  .eyebrow {
    font-size: 9px;
  }
  .hero {
    padding: 18px 16px 0;
  }
  .hero:after {
    background: linear-gradient(
      90deg,
      #102e38fc 10%,
      #102e38c2 46%,
      transparent
    );
  }
  .hero-label {
    font-size: 14px;
  }
  .status {
    font-size: 10px;
  }
  .metrics {
    gap: 8px;
    margin-top: 22px;
  }
  .metric + .metric {
    padding-left: 8px;
  }
  .metric strong {
    font-size: 18px;
  }
  .metric small {
    font-size: 10px;
  }
  .metric p {
    font-size: 10px;
  }
  .card {
    padding: 18px;
  }
  .grid {
    gap: 12px;
    margin-top: 12px;
  }
  .readout {
    font-size: 52px;
  }
  footer {
    letter-spacing: 0;
  }
}
</style>
