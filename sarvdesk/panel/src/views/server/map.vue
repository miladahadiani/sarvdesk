<template>
  <div v-if="list" class="atlas">
    <div class="sea" :class="{ placing }">
      <svg ref="svg" :viewBox="`0 0 ${W} ${H}`" preserveAspectRatio="xMidYMid slice" role="group" :aria-label="L('Online computers on a map')" @wheel.prevent="wheel" @pointerdown="grab" @pointermove="drag" @pointerup="drop" @pointercancel="held = null">
        <g :transform="`translate(${view.x} ${view.y}) scale(${view.k})`">
          <path class="land" :d="land"/>
          <path class="border" :d="border" vector-effect="non-scaling-stroke"/>
        </g>
        <text v-for="n in names" :key="n.name" :class="n.sea ? 'water' : 'country'" :x="n.x" :y="n.y">{{ n.name }}</text>
        <g v-for="p in pins" :key="p.key" class="pin" :class="{ on: chosen === p.key }" role="button" tabindex="0" :aria-label="`${p.name}: ${p.list.length}`" @click="choose(p)" @keydown.enter="choose(p)" @keydown.space.prevent="choose(p)">
          <circle class="halo" :cx="p.x" :cy="p.y" :r="p.r + 7"/>
          <circle :cx="p.x" :cy="p.y" :r="p.r"/>
          <text class="count" :x="p.x" :y="p.y">{{ p.list.length }}</text>
          <text v-if="p.label" class="city" :x="p.x" :y="p.y + p.r + 17">{{ p.name }}</text>
        </g>
        <g v-for="t in people" :key="`t${t.list[0].id}`" class="person" :class="{ on: t.list.some(p => p.id === person) }" role="img" :aria-label="`${L('Technicians')}: ${t.names}`">
          <title>{{ t.names }}</title>
          <rect :x="t.x - 15" :y="t.y - 15" width="30" height="30" rx="9"/>
          <text v-if="t.list.length > 1" class="count" :x="t.x" :y="t.y">{{ t.list.length }}</text>
          <path v-else :transform="`translate(${t.x} ${t.y})`" d="M0-8.5a4 4 0 1 1 0 8 4 4 0 0 1 0-8M-7.5 8a7.5 6.5 0 0 1 15 0z"/>
        </g>
        <g v-if="spot" class="spot"><circle :cx="spot[0] * view.k + view.x" :cy="spot[1] * view.k + view.y" r="9"/></g>
      </svg>
      <div class="views">
        <button type="button" :aria-label="L('Zoom in')" @click="zoom(1.6)">+</button>
        <button type="button" :aria-label="L('Zoom out')" @click="zoom(1 / 1.6)">−</button>
        <button type="button" class="wide" @click="fit()">{{ L('My customers') }}</button>
        <button type="button" class="wide" @click="world">{{ L('Whole world') }}</button>
      </div>
      <p class="note">{{ L('Places come from internet addresses, so they are approximate.') }} <a href="https://db-ip.com" target="_blank" rel="noopener noreferrer">IP Geolocation by DB-IP</a></p>
    </div>

    <aside>
      <header><strong>{{ shown.length }}</strong><span>{{ L('Online now') }}</span></header>
      <el-select v-model="group" clearable :placeholder="L('All customer groups')" :aria-label="L('Customer group')" :disabled="placing">
        <el-option v-for="g in groups" :key="g.id" :value="g.id" :label="g.name"/>
      </el-select>
      <form v-if="placing" class="place" @submit.prevent="keepPlace">
        <p>{{ L('Click on the map where this customer is, and write the name of the place.') }}</p>
        <el-input v-model="placeName" maxlength="60" :placeholder="L('Name of the place, for example Shiraz')" :aria-label="L('Name of the place')"/>
        <div><el-button type="primary" native-type="submit" :disabled="!spot || !placeName.trim()">{{ L('Save') }}</el-button><el-button @click="stopPlacing">{{ L('Cancel') }}</el-button></div>
      </form>
      <div v-else-if="canPlace && group" class="place">
        <el-button @click="startPlacing">{{ L(fixed ? 'Change the place of this group' : 'Set the place of this group') }}</el-button>
        <el-button v-if="fixed" text @click="save('', 0, 0)">{{ L('Use the internet address again') }}</el-button>
      </div>
      <section v-if="technicians && !placing" class="team">
        <label><span>{{ L('Technicians') }} <b>{{ technicians.length }}</b></span><el-switch v-model="showTeam" :aria-label="L('Show technicians on the map')"/></label>
        <ol v-if="showTeam">
          <li v-for="t in technicians" :key="t.id" :class="{ on: person === t.id }">
            <button type="button" :disabled="!t.by" @click="goTo(t)"><span><bdi>{{ t.name }}</bdi><small>{{ L(t.app ? 'In the Technician app' : 'In this panel') }}</small></span><bdi class="id">{{ t.by ? cityName(t.place) : L('Place not known') }}</bdi></button>
          </li>
        </ol>
      </section>
      <p v-if="!shown.length" class="none">{{ L('No computer is online now.') }}</p>
      <ul v-else>
        <li v-for="p in places" :key="p.key" :class="{ open: chosen === p.key }">
          <button type="button" :aria-expanded="chosen === p.key" @click="choose(p)"><bdi>{{ p.name }}</bdi><b>{{ p.list.length }}</b></button>
          <ol v-if="chosen === p.key">
            <li v-for="c in p.list" :key="c.id"><span><bdi>{{ c.name || c.id }}</bdi><small><bdi>{{ c.group || L('No group assigned') }}</bdi></small></span><bdi dir="ltr" class="id">{{ spaced(c.id) }}</bdi></li>
          </ol>
        </li>
      </ul>
    </aside>
  </div>
</template>

<script setup>
  import { computed, nextTick, onActivated, onDeactivated, onMounted, onUnmounted, ref, watch } from 'vue'
  import { geoMercator, geoPath } from 'd3-geo'
  import { feature, mesh } from 'topojson-client'
  import atlas from 'world-atlas/countries-50m.json'
  import { onlineMap, setGroupPlace } from '@/api/server'
  import { L } from '@/utils/i18n'
  import { CITIES, COUNTRIES, SEAS } from './mapNames'

  const W = 1000, H = 760, EARTH = 6283
  const persian = document.documentElement.lang === 'fa'
  const project = geoMercator().scale(1000).translate([0, 0])
  const path = geoPath(project)
  const earth = feature(atlas, atlas.objects.countries)
  earth.features = earth.features.filter(f => f.properties.name !== 'Antarctica')
  const land = path(earth)
  const border = path(mesh(atlas, atlas.objects.countries, (a, b) => a !== b))
  const labels = earth.features.filter(f => COUNTRIES[f.properties.name]).map(f => {
    const [fa, at] = COUNTRIES[f.properties.name]
    return { name: persian ? fa : f.properties.name, at: at ? project(at) : path.centroid(f) }
  }).concat(SEAS.map(([en, fa, at]) => ({ name: persian ? fa : en, at: project(at), sea: true })))
  const spaced = id => /^\d+$/.test(id) ? id.replace(/\B(?=(\d{3})+(?!\d))/g, ' ') : id

  const list = ref(null)
  const canPlace = ref(false)
  // Only admins get these.
  const technicians = ref(null)
  const showTeam = ref(true)
  const person = ref()
  const cityName = place => (persian && CITIES[place]) || place
  const group = ref()
  const chosen = ref('')
  const groups = computed(() => [...new Map((list.value || []).filter(c => c.group_id).map(c => [c.group_id, { id: c.group_id, name: c.group }])).values()].sort((a, b) => a.name.localeCompare(b.name)))
  const shown = computed(() => (list.value || []).filter(c => !group.value || c.group_id === group.value))
  const fixed = computed(() => shown.value.some(c => c.by === 'group'))
  // The list has one line for each place. Computers without a known place come last.
  const places = computed(() => {
    const m = new Map()
    for (const c of shown.value) {
      const key = c.by ? `${c.place}|${c.country}|${c.lat}|${c.lon}` : ''
      if (!m.has(key)) m.set(key, { key, name: c.by ? cityName(c.place) : L('Place not known'), at: c.by ? project([c.lon, Math.max(-84, Math.min(84, c.lat))]) : null, list: [] })
      m.get(key).list.push(c)
    }
    return [...m.values()].sort((a, b) => !a.at - !b.at || b.list.length - a.list.length || a.name.localeCompare(b.name))
  })

  const view = ref({ x: 0, y: 0, k: 1 })
  const look = (x0, x1, y0, y1) => {
    // The picture fills its box, so a narrow box shows less of its width, and a flat one less of its height.
    const b = svg.value?.getBoundingClientRect(), ratio = b?.height ? b.width / b.height : W / H
    const w = Math.min(W, H * ratio), h = Math.min(H, W / ratio)
    const k = Math.min(7, w * .74 / Math.max(x1 - x0, 200), h * .7 / Math.max(y1 - y0, 200))
    view.value = { k, x: W / 2 - k * (x0 + x1) / 2, y: H / 2 - k * (y0 + y1) / 2 }
  }
  const world = () => { view.value = { k: W / EARTH, x: W / 2, y: H * .6 } }
  // One far away computer does not shrink the rest: the view goes to where most of them are.
  const fit = () => {
    const all = places.value.filter(p => p.at)
    const each = i => all.flatMap(p => p.list.map(() => p.at[i])).sort((a, b) => a - b)
    const xs = each(0), ys = each(1)
    if (!xs.length) return look(...project([44, 0]).slice(0, 1), ...project([63, 0]).slice(0, 1), project([0, 40])[1], project([0, 25])[1])
    const x = xs[xs.length >> 1], y = ys[ys.length >> 1]
    const near = all.filter(p => Math.abs(p.at[0] - x) < 260 && Math.abs(p.at[1] - y) < 260).map(p => p.at)
    look(Math.min(...near.map(a => a[0])), Math.max(...near.map(a => a[0])), Math.min(...near.map(a => a[1])), Math.max(...near.map(a => a[1])))
  }
  const zoom = (f, cx = W / 2, cy = H / 2) => {
    const v = view.value, k = Math.min(40, Math.max(W / EARTH, v.k * f)), r = k / v.k
    view.value = { k, x: cx - (cx - v.x) * r, y: cy - (cy - v.y) * r }
  }
  const svg = ref()
  const point = e => {
    const b = svg.value.getBoundingClientRect(), s = Math.max(b.width / W, b.height / H)
    return [(e.clientX - b.left - (b.width - W * s) / 2) / s, (e.clientY - b.top - (b.height - H * s) / 2) / s]
  }
  const wheel = e => zoom(e.deltaY < 0 ? 1.2 : 1 / 1.2, ...point(e))
  const held = ref(null)
  const grab = e => { const p = point(e); held.value = { at: p, from: p } }
  const drag = e => {
    if (!held.value) return
    const p = point(e), { at, from } = held.value
    view.value = { ...view.value, x: view.value.x + p[0] - at[0], y: view.value.y + p[1] - at[1] }
    held.value = { at: p, from }
  }
  const drop = e => {
    const p = point(e), from = held.value?.from
    held.value = null
    if (placing.value && from && Math.hypot(p[0] - from[0], p[1] - from[1]) < 5) spot.value = [(p[0] - view.value.x) / view.value.k, (p[1] - view.value.y) / view.value.k]
  }

  const pins = computed(() => {
    const v = view.value, done = []
    const size = n => 11 + 4.2 * Math.sqrt(Math.min(n, 60))
    for (const p of places.value) {
      if (!p.at) continue
      const x = p.at[0] * v.k + v.x, y = p.at[1] * v.k + v.y, r = size(p.list.length)
      // Places that would cover each other are one dot until the view is closer.
      const near = done.find(o => Math.hypot(o.x - x, o.y - y) < (o.r + r) * .8)
      if (near) { near.list = near.list.concat(p.list); near.r = size(near.list.length); near.more = true; continue }
      done.push({ ...p, x, y, r })
    }
    for (const p of done) p.label = !done.some(o => o !== p && Math.abs(o.x - p.x) < 60 && o.y - o.r < p.y + p.r + 20 && o.y + o.r > p.y + p.r + 4)
    return done
  })
  // Technicians stand beside the dot of a place, never on it.
  const people = computed(() => {
    const v = view.value, done = []
    for (const t of showTeam.value && !placing.value && technicians.value || []) {
      if (!t.by) continue
      const at = project([t.lon, t.lat])
      let x = at[0] * v.k + v.x, y = at[1] * v.k + v.y
      const dot = pins.value.find(p => Math.hypot(p.x - x, p.y - y) < p.r + 16)
      if (dot) { x = dot.x + dot.r + 19; y = dot.y - 8 }
      const near = done.find(o => Math.hypot(o.x - x, o.y - y) < 30)
      if (near) near.list.push(t)
      else done.push({ x, y, list: [t] })
    }
    for (const o of done) o.names = o.list.map(t => t.name).join(persian ? '، ' : ', ')
    return done
  })
  const goTo = t => {
    if (person.value === t.id) { person.value = null; return fit() }
    person.value = t.id
    const [x, y] = project([t.lon, t.lat]), k = Math.max(view.value.k, 1.5)
    view.value = { k, x: W / 2 - x * k, y: H / 2 - y * k }
  }
  const names = computed(() => view.value.k < .6 ? [] : labels.map(c => ({ ...c, x: c.at[0] * view.value.k + view.value.x, y: c.at[1] * view.value.k + view.value.y }))
    .filter(c => c.x > 50 && c.x < W - 50 && c.y > 80 && c.y < H - 60 && !pins.value.some(p => Math.abs(p.x - c.x) < 62 && Math.abs(p.y + 8 - c.y) < p.r + 24)))
  const choose = p => {
    if (placing.value) return
    if (p.more) return zoom(2.4, p.x, p.y)
    chosen.value = chosen.value === p.key && p.key !== undefined ? null : p.key
  }

  const placing = ref(false)
  const placeName = ref('')
  const spot = ref(null)
  const startPlacing = () => { placing.value = true; spot.value = null; placeName.value = '' }
  const stopPlacing = () => { placing.value = false; spot.value = null }
  const save = async (name, lat, lon) => {
    if (!await setGroupPlace({ id: group.value, name, lat, lon }).catch(_ => null)) return
    stopPlacing()
    await load()
    fit()
  }
  const keepPlace = () => { const [lon, lat] = project.invert(spot.value); return save(placeName.value.trim(), lat, lon) }

  const load = async () => {
    const d = (await onlineMap().catch(_ => null))?.data
    if (!d) return
    const first = !list.value
    list.value = d.list
    canPlace.value = d.can_place
    technicians.value = d.technicians || null
    if (first) { chosen.value = null; await nextTick(); fit() }
  }
  watch(group, () => { chosen.value = null; fit() })
  let timer
  const begin = () => { clearInterval(timer); load(); timer = setInterval(load, 30000) }
  onMounted(begin)
  onActivated(begin)
  onDeactivated(() => clearInterval(timer))
  onUnmounted(() => clearInterval(timer))
</script>

<style scoped lang="scss">
.atlas { display: grid; grid-template-columns: minmax(0, 1fr) 320px; height: calc(100vh - 170px); min-height: 520px; border: 1px solid var(--line); border-radius: 20px; overflow: hidden; background: var(--surface); }
.sea { position: relative; overflow: hidden; background: #1b3d38; }
svg { position: absolute; inset: 0; width: 100%; height: 100%; cursor: grab; touch-action: none; user-select: none; }
svg:active { cursor: grabbing; }
.placing svg { cursor: crosshair; }
.land { fill: #2b534c; }
.border { fill: none; stroke: #1b3d38; stroke-width: 1.2; }
.country, .water { fill: #8fb5a9; font-size: 13px; text-anchor: middle; pointer-events: none; }
.water { fill: #6d978c; font-style: italic; }
.pin { cursor: pointer; outline: none; }
.placing .pin { opacity: .45; pointer-events: none; }
.pin circle { fill: #4cc79f; }
.pin .halo { opacity: .22; }
.pin:hover circle, .pin:focus-visible circle, .pin.on circle, .spot circle { fill: #ffd27a; }
.spot circle { stroke: #1b3d38; stroke-width: 3; pointer-events: none; }
.count { fill: #0f2a25; font-size: 14px; font-weight: 650; text-anchor: middle; dominant-baseline: central; pointer-events: none; }
.city { fill: #e4f1ec; font-size: 13.5px; font-weight: 550; text-anchor: middle; paint-order: stroke; stroke: #1b3d38; stroke-width: 3px; pointer-events: none; }
.person rect { fill: #a9d4ff; stroke: #1b3d38; stroke-width: 2; }
.person path { fill: #16324a; }
.person .count { fill: #16324a; }
.person.on rect { fill: #ffd27a; }
.team label { display: flex; justify-content: space-between; align-items: center; color: var(--ink); font-weight: 550; cursor: pointer; }
.team ol { padding: 4px 0 0; }
.team ol li { padding: 0; }
.team button { display: flex; justify-content: space-between; align-items: center; gap: 10px; width: 100%; padding: 7px 2px; border: 0; background: none; color: var(--ink); font: inherit; text-align: start; cursor: pointer; }
.team button:disabled { cursor: default; }
.team button:not(:disabled):hover, .team .on button { color: var(--action); }
.views { position: absolute; inset-block-start: 16px; inset-inline: 16px; display: flex; flex-wrap: wrap; gap: 6px; pointer-events: none; }
.views button { height: 36px; min-width: 36px; margin: 0; padding: 0; border: 0; border-radius: 10px; background: #44675f; color: #fff; font: inherit; font-size: 18px; cursor: pointer; pointer-events: auto; }
.views .wide { padding: 0 14px; font-size: 13.5px; }
.views button:hover { background: #56796f; }
.note { position: absolute; inset-block-end: 10px; inset-inline: 18px; margin: 0; color: #b5d1c8; font-size: 12.5px; pointer-events: none; }
.note a { color: inherit; pointer-events: auto; }
aside { display: flex; flex-direction: column; gap: 14px; min-height: 0; padding: 22px 20px; overflow-y: auto; }
aside header { display: flex; align-items: baseline; gap: 10px; color: var(--ink-2); }
aside strong { color: var(--ink); font-size: 38px; font-weight: 560; line-height: 1; letter-spacing: -.03em; font-variant-numeric: tabular-nums; }
.place { display: grid; justify-items: start; gap: 10px; }
.place p { margin: 0; line-height: 1.5; }
.place .el-button { margin: 0; margin-inline-end: 8px; }
.none { margin: 0; color: var(--ink-2); }
ul, ol { margin: 0; padding: 0; list-style: none; }
ul > li { border-top: 1px solid var(--line); }
ul > li > button { display: flex; justify-content: space-between; gap: 10px; width: 100%; padding: 12px 2px; border: 0; background: none; color: var(--ink); font: inherit; font-weight: 550; text-align: start; cursor: pointer; }
ul > li > button:hover, .open > button { color: var(--action); }
b { font-weight: 550; font-variant-numeric: tabular-nums; }
ol { padding: 0 2px 10px; }
ol li { display: flex; justify-content: space-between; align-items: center; gap: 10px; padding: 7px 0; }
ol small { display: block; color: var(--ink-2); }
.id { color: var(--ink-2); white-space: nowrap; font-variant-numeric: tabular-nums; }
@media (max-width: 900px) { .atlas { grid-template-columns: minmax(0, 1fr); height: auto; } .sea { height: 440px; } }
</style>
