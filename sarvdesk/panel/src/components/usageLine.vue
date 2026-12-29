<template>
  <figure ref="box" class="line" dir="ltr" @pointermove="move" @pointerleave="at = null">
    <svg :viewBox="`0 0 ${W} ${H}`" :aria-label="label" role="img" preserveAspectRatio="none">
      <line v-for="v in [0, 50, 100]" :key="v" :x1="0" :x2="W" :y1="y(v)" :y2="y(v)" class="grid"/>
      <path v-if="points.length > 1" :d="area" class="area"/>
      <path v-if="points.length > 1" :d="path" class="mark"/>
      <line v-if="here" :x1="x(here)" :x2="x(here)" :y1="0" :y2="H" class="cross"/>
    </svg>
    <span class="axis" style="top: 0">100%</span>
    <span class="axis" style="top: 50%">50%</span>
    <i v-if="here" class="dot" :style="{ left: `${x(here) / W * 100}%`, top: `${y(here[field]) / H * 100}%` }"></i>
    <figcaption v-if="here" :style="{ left: `${Math.min(Math.max(x(here) / W * 100, 12), 88)}%` }">
      <b>{{ Math.round(here[field]) }}%</b> {{ clock(here.at) }}
    </figcaption>
  </figure>
</template>

<script setup>
  import { computed, ref } from 'vue'

  const props = defineProps({ points: { type: Array, required: true }, field: { type: String, required: true }, label: { type: String, required: true } })
  const W = 600
  const H = 120
  const HOUR = 3600
  const box = ref(null)
  const at = ref(null)

  const end = computed(() => props.points.at(-1)?.at || 0)
  const x = p => W - (end.value - p.at) / HOUR * W
  const y = v => H - 1 - v / 100 * (H - 2)
  const path = computed(() => props.points.map((p, i) => `${i ? 'L' : 'M'}${x(p).toFixed(1)} ${y(p[props.field]).toFixed(1)}`).join(''))
  const area = computed(() => `${path.value}L${W} ${H}L${x(props.points[0]).toFixed(1)} ${H}Z`)
  const here = computed(() => at.value === null || !props.points.length ? null
    : props.points.reduce((a, b) => Math.abs(x(b) - at.value) < Math.abs(x(a) - at.value) ? b : a))
  const move = e => {
    const r = box.value.getBoundingClientRect()
    at.value = (e.clientX - r.left) / r.width * W
  }
  const clock = s => new Date(s * 1000).toLocaleTimeString('en-CA', { hour: '2-digit', minute: '2-digit', hour12: false })
</script>

<style scoped lang="scss">
/*rtl:begin:ignore*/
/* Time runs from left to right in every language. */
.line { position: relative; height: 120px; margin: 0; touch-action: pan-y; }
svg { display: block; width: 100%; height: 100%; }
.grid { stroke: var(--line); stroke-width: 1; vector-effect: non-scaling-stroke; }
.mark { fill: none; stroke: var(--action); stroke-width: 2; stroke-linejoin: round; vector-effect: non-scaling-stroke; }
.area { fill: var(--action); opacity: .1; }
.cross { stroke: var(--ink-2); stroke-width: 1; vector-effect: non-scaling-stroke; }
.axis { position: absolute; inset-inline-start: 0; padding-block: 1px 0; padding-inline-end: 4px; background: var(--surface); color: var(--ink-2); font-size: 11px; line-height: 1.2; }
.dot { position: absolute; width: 9px; height: 9px; margin: -6.5px 0 0 -6.5px; border: 2px solid var(--surface); border-radius: 50%; background: var(--action); }
figcaption {
  position: absolute;
  bottom: calc(100% + 4px);
  transform: translateX(-50%);
  padding: 4px 9px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--surface);
  color: var(--ink-2);
  font-size: 12px;
  white-space: nowrap;
  pointer-events: none;
}
figcaption b { color: var(--ink); }
/*rtl:end:ignore*/
</style>
