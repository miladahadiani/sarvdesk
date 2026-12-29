<template>
  <div v-if="s" class="page">
    <div class="tiles">
      <el-card v-for="m in meters" :key="m.name">
        <h2>{{ m.name }}</h2>
        <strong class="big">{{ Math.round(m.value) }}%</strong>
        <div class="meter" :class="m.state" role="meter" :aria-label="m.name" aria-valuemin="0" aria-valuemax="100" :aria-valuenow="Math.round(m.value)"><i :style="{ width: `${Math.min(m.value, 100)}%` }"></i></div>
        <p>{{ m.note }}</p>
        <p v-if="m.state" class="state" :class="m.state"><el-icon><el-icon-warning-filled/></el-icon>{{ m.state === 'full' ? L('Almost full') : L('Getting full') }}</p>
      </el-card>
    </div>

    <div class="pair even charts">
      <el-card v-for="c in charts" :key="c.field">
        <h2>{{ c.name }}</h2>
        <usage-line :points="s.history" :field="c.field" :label="c.name"/>
        <p class="ends"><span>{{ L('One hour ago') }}</span><span>{{ L('Now') }}</span></p>
      </el-card>
    </div>

    <el-card>
      <h2>{{ L('Services') }}</h2>
      <ul class="files">
        <li v-for="p in s.parts" :key="p.name">
          <span>{{ L(p.name) }}</span>
          <span class="state" :class="p.up ? 'good' : 'full'"><el-icon><el-icon-success-filled v-if="p.up"/><el-icon-circle-close-filled v-else/></el-icon>{{ p.up ? L('Running') : L('Does not answer') }}</span>
        </li>
        <li>
          <span>{{ L('Admin panel') }}</span>
          <span class="state good"><el-icon><el-icon-success-filled/></el-icon>{{ L('Running') }}</span>
        </li>
      </ul>
    </el-card>

    <el-card>
      <h2>{{ L('Server details') }}</h2>
      <ul class="files">
        <li v-for="[name, value] in facts" :key="name"><span>{{ name }}</span><bdi>{{ value }}</bdi></li>
      </ul>
    </el-card>
    <p class="foot">{{ L('Updated every 10 seconds. Admins get an alert when the disk is 90% full, the memory stays above 95%, or a service stops answering for 5 minutes.') }}</p>
  </div>
</template>

<script setup>
  import { computed, onUnmounted, ref } from 'vue'
  import UsageLine from '@/components/usageLine.vue'
  import { systemState } from '@/api/server'
  import { L } from '@/utils/i18n'

  const s = ref(null)
  const load = async () => {
    const d = (await systemState().catch(_ => null))?.data
    if (d?.history?.length) s.value = d
    else if (!s.value) setTimeout(load, 1500)
  }
  load()
  const timer = setInterval(load, 10000)
  onUnmounted(() => clearInterval(timer))

  const gb = n => (n / 1073741824).toFixed(1)
  const share = (used, total) => total ? used / total * 100 : 0
  const state = v => v >= 90 ? 'full' : v >= 80 ? 'near' : ''
  const of = (used, total) => L('{0} of {1} GB used', [gb(used), gb(total)])

  const meters = computed(() => {
    const { cpu, cores, memory: m, disk_used: used, disk_total: total } = s.value
    const memory = share(m.used, m.total)
    const disk = share(used, total)
    return [
      { name: L('Processor'), value: cpu, note: L('Cores: {0}', [cores]) },
      { name: L('Memory'), value: memory, note: of(m.used, m.total), state: state(memory) },
      { name: L('Disk'), value: disk, note: of(used, total), state: state(disk) },
    ]
  })
  const charts = computed(() => [
    { field: 'cpu', name: L('Processor, last hour') },
    { field: 'memory', name: L('Memory, last hour') },
  ])
  const facts = computed(() => {
    const { os, kernel, uptime, load: l, memory: m } = s.value
    return [
      [L('System'), os || 'Linux'],
      [L('Kernel'), kernel],
      [L('Running for'), L('{0} days, {1} hours, {2} minutes', [Math.floor(uptime / 86400), Math.floor(uptime % 86400 / 3600), Math.floor(uptime % 3600 / 60)])],
      [L('Load over 1, 5 and 15 minutes'), l.map(n => n.toFixed(2)).join(' / ')],
      [L('Swap'), m.swap_total ? of(m.swap_used, m.swap_total) : L('None')],
    ]
  })
</script>

<style scoped lang="scss" src="./page.scss"></style>
<style scoped lang="scss">
.tiles { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 20px; }
.tiles h2, .charts h2 { font-size: 15px; }
.big { display: block; margin: 4px 0 12px; font-size: 40px; font-weight: 560; line-height: 1; letter-spacing: -.03em; font-variant-numeric: tabular-nums; }
.meter {
  height: 8px;
  margin-bottom: 12px;
  border-radius: 99px;
  background: var(--action-soft);
  overflow: hidden;

  i { display: block; height: 100%; border-radius: 99px; background: var(--action); transition: width .4s; }
  &.near i { background: #b8862b; }
  &.full i { background: var(--alert); }
}
.el-card .tiles p, .tiles .el-card p { margin: 0; }
.charts { gap: 20px !important; }
.charts h2 { margin-bottom: 26px; }
.el-card p.ends { display: flex; justify-content: space-between; max-width: none; margin: 6px 0 0; direction: ltr; font-size: 12px; }
.state { display: inline-flex; align-items: center; gap: 6px; font-weight: 550; }
.tiles .el-card p.state { margin-top: 8px; }
.state.good { color: var(--action); }
.state.full, .el-card p.state.full { color: var(--alert); }
.el-card p.state.near { color: color-mix(in srgb, #b8862b 72%, var(--ink)); }
.files bdi { color: var(--ink-2); font-variant-numeric: tabular-nums; }
@media (max-width: 720px) { .tiles { grid-template-columns: minmax(0, 1fr); gap: 12px; } }
@media (prefers-reduced-motion: reduce) { .meter i { transition: none; } }
</style>
