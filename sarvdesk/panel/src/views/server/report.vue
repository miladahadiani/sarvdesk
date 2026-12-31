<template>
  <div class="report">
    <div class="tools">
      <el-select v-model="period" :aria-label="L('Period')" class="period">
        <el-option v-for="[id, name] in list" :key="id" :value="id" :label="name"/>
        <el-option value="own" :label="L('Own dates')"/>
      </el-select>
      <el-date-picker v-model="range" type="daterange" :clearable="false" :start-placeholder="L('From')" :end-placeholder="L('To')" @change="period = 'own'"/>
      <el-select v-model="group" clearable :placeholder="L('All customer groups')" :aria-label="L('Customer group')">
        <el-option v-for="r in groups" :key="r.key" :value="r.key" :label="r.name"/>
      </el-select>
      <el-select v-if="users.length > 1 || user" v-model="user" clearable :placeholder="L('All technicians')" :aria-label="L('Technician')">
        <el-option v-for="r in users" :key="r.key" :value="r.key" :label="r.name"/>
      </el-select>
      <el-input v-model="q" clearable :placeholder="L('Computer, ID or description')" :aria-label="L('Computer, ID or description')"/>
      <el-button type="primary" :disabled="!shown.length" :loading="saving" @click="save">{{ L('Export to Excel') }}</el-button>
    </div>

    <template v-if="all">
      <dl class="totals">
        <div><dt>{{ L('Supports') }}</dt><dd>{{ shown.length }}</dd></div>
        <div><dt>{{ L('Total time') }}</dt><dd>{{ hours(shown.reduce((n, s) => n + s.seconds, 0)) }}</dd></div>
        <div><dt>{{ L('Computers') }}</dt><dd>{{ new Set(shown.map(s => s.computer)).size }}</dd></div>
        <div><dt>{{ L('Without a description') }}</dt><dd>{{ shown.filter(s => !about(s)).length }}</dd></div>
      </dl>

      <el-card v-if="shown.length">
        <div class="head">
          <h2>{{ L('Who needed the most support') }}</h2>
          <el-radio-group v-model="by">
            <el-radio-button value="group">{{ L('Customer groups') }}</el-radio-button>
            <el-radio-button value="computer">{{ L('Computers') }}</el-radio-button>
            <el-radio-button value="user">{{ L('Technicians') }}</el-radio-button>
          </el-radio-group>
        </div>
        <div class="scroll">
          <table class="rank">
            <thead><tr><th>{{ { group: L('Customer group'), computer: L('Computer'), user: L('Technician') }[by] }}</th><th>{{ L('Supports') }}</th><th>{{ L('Total time') }}</th><th>{{ L('Last support') }}</th></tr></thead>
            <tbody>
              <tr v-for="r in more ? ranking : ranking.slice(0, 10)" :key="r.key">
                <td><button type="button" @click="pick(r)"><bdi>{{ r.name }}</bdi></button></td>
                <td><span class="bar" :style="{ '--w': r.count / ranking[0].count }"><i/>{{ r.count }}</span></td>
                <td>{{ hours(r.seconds) }}</td>
                <td>{{ showDate(r.last) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <el-button v-if="!more && ranking.length > 10" @click="more = true">{{ L('Show all') }}</el-button>
      </el-card>

      <el-card>
        <h2>{{ L('Each support') }}</h2>
        <p v-if="!shown.length">{{ all.length ? L('Nothing matches these filters.') : L('There were no supports in this period.') }}</p>
        <ul v-else>
          <li v-for="s in page" :key="s.ids[0]">
            <div class="when">
              <strong>{{ showDate(s.at, true) }}</strong>
              <small v-if="persian()">{{ solar(s.at) }}</small>
              <small>{{ s.ended ? hours(s.seconds) : L('Not ended yet') }}</small>
            </div>
            <div class="who">
              <strong><bdi>{{ s.name || s.computer }}</bdi></strong>
              <small><bdi>{{ s.group || L('No group assigned') }}</bdi>, <bdi dir="ltr">{{ s.computer }}</bdi></small>
              <small><bdi>{{ s.user }}</bdi>, {{ s.kinds.map(k => KINDS[k]).join(', ') }}</small>
            </div>
            <div class="what">
              <form v-if="editing === s.ids[0]" @submit.prevent="keep(s)">
                <el-input ref="box" v-model="text" type="textarea" autosize maxlength="500" dir="auto" :aria-label="L('What was it about?')" @keydown.enter.exact.prevent="keep(s)" @keydown.esc="editing = 0"/>
                <el-button native-type="submit" type="primary" size="small">{{ L('Save') }}</el-button>
                <el-button size="small" @click="editing = 0">{{ L('Cancel') }}</el-button>
              </form>
              <p v-else-if="!s.can_edit" dir="auto">{{ about(s) || '-' }}</p>
              <button v-else type="button" :class="{ none: !about(s) }" :title="L('Change')" @click="edit(s)"><bdi>{{ about(s) || L('What was it about?') }}</bdi></button>
            </div>
          </li>
        </ul>
        <el-pagination v-if="shown.length > SIZE" v-model:current-page="at" background layout="prev, pager, next" :page-size="SIZE" :total="shown.length"/>
      </el-card>
    </template>
  </div>
</template>

<script setup>
  import { computed, nextTick, ref, watch } from 'vue'
  import { report, saveReportNote } from '@/api/server'
  import { L, showDate } from '@/utils/i18n'
  import { about, bounds, hours, KINDS, periods, persian, rank, solar, toExcel } from './report'

  const SIZE = 25
  const list = periods()
  const period = ref('days')
  const range = ref(list.find(p => p[0] === 'days').slice(2))
  const all = ref(null)
  const group = ref()
  const user = ref()
  const q = ref('')
  const by = ref('group')
  const more = ref(false)
  const at = ref(1)

  let asked = 0
  const load = async () => {
    const mine = ++asked
    const [from, to] = bounds(range.value)
    const d = (await report(from, to).catch(_ => null))?.data
    if (d && mine === asked) all.value = d.list
  }
  load()
  watch(period, id => { const p = list.find(x => x[0] === id); if (p) range.value = p.slice(2) })
  watch(range, load)

  const groups = computed(() => rank(all.value || [], 'group'))
  const users = computed(() => rank(all.value || [], 'user'))
  const has = v => v !== undefined && v !== null && v !== ''
  const shown = computed(() => {
    const find = q.value.trim().toLowerCase()
    return (all.value || []).filter(s => (!has(group.value) || s.group_id === group.value) && (!has(user.value) || s.user === user.value)
      && (!find || [s.name, s.computer, about(s)].some(t => t.toLowerCase().includes(find))))
  })
  const ranking = computed(() => rank(shown.value, by.value))
  const page = computed(() => shown.value.slice((at.value - 1) * SIZE, at.value * SIZE))
  watch([group, user, q, range], () => { at.value = 1 })
  watch(by, () => { more.value = false })
  const pick = r => {
    if (by.value === 'group') { group.value = r.key; by.value = 'computer' }
    else if (by.value === 'user') { user.value = r.key; by.value = 'group' }
    else q.value = r.key
  }

  const editing = ref(0)
  const text = ref('')
  const box = ref()
  const edit = async s => {
    editing.value = s.ids[0]
    text.value = s.note || s.asked.slice(0, 500)
    await nextTick()
    box.value?.[0]?.focus()
  }
  const keep = async s => {
    if (await saveReportNote(s.ids, text.value.trim()).catch(_ => null)) { s.note = text.value.trim(); editing.value = 0 }
  }

  const saving = ref(false)
  const save = async () => {
    saving.value = true
    try { await toExcel(shown.value, range.value) } finally { saving.value = false }
  }
</script>

<style scoped lang="scss">
.report { display: grid; grid-template-columns: minmax(0, 1fr); gap: 20px; }
.tools { display: flex; flex-wrap: wrap; gap: 10px; }
.tools > * { flex: 1 1 170px; max-width: 260px; margin: 0; }
.tools :deep(.el-date-editor) { flex: 1 1 250px; max-width: 280px; box-sizing: border-box; }
.tools .el-button { flex: 0 0 auto; }
.totals { display: flex; flex-wrap: wrap; gap: 12px 48px; margin: 4px 0; }
dt { color: var(--ink-2); }
dd { margin: 2px 0 0; font-size: 26px; font-weight: 620; font-variant-numeric: tabular-nums; }
.head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 14px; }
h2 { margin: 0; font-size: 17px; font-weight: 620; }
.scroll { overflow-x: auto; }
table { width: 100%; border-collapse: collapse; }
th, td { padding: 10px 14px 10px 0; border-top: 1px solid var(--line); text-align: start; white-space: nowrap; font-variant-numeric: tabular-nums; }
thead th { border-top: 0; color: var(--ink-2); font-weight: 550; }
td:nth-child(2) { width: 38%; min-width: 130px; }
td button, .what button { padding: 0; border: 0; background: none; color: var(--ink); font: inherit; text-align: start; cursor: pointer; }
td button:hover { color: var(--action); text-decoration: underline; text-underline-offset: 4px; }
.bar { display: flex; align-items: center; gap: 10px; }
.bar i { flex: none; width: calc(var(--w) * (100% - 50px)); min-width: 4px; height: 12px; border-radius: 0 4px 4px 0; background: var(--action); }
[dir=rtl] .bar i { border-radius: 4px 0 0 4px; }
ul { margin: 12px 0 0; padding: 0; list-style: none; }
li { display: grid; grid-template-columns: 180px minmax(180px, 1fr) minmax(0, 1.6fr); gap: 6px 24px; padding: 14px 0; border-top: 1px solid var(--line); }
li strong { display: block; font-weight: 600; }
li small { display: block; margin-top: 2px; color: var(--ink-2); font-size: 13px; }
.what button { width: 100%; padding: 8px 12px; border-radius: 9px; line-height: 1.55; white-space: pre-line; overflow-wrap: anywhere; }
.what p { margin: 0; padding: 8px 12px; max-width: none; line-height: 1.55; white-space: pre-line; overflow-wrap: anywhere; }
.what button:hover { background: var(--action-soft); }
.what .none { color: var(--ink-2); }
.what form .el-button { margin: 8px 0 0; margin-inline-end: 8px; }
.el-pagination { margin-top: 16px; }
@media (max-width: 820px) {
  .tools > *, .tools :deep(.el-date-editor) { max-width: none; flex-basis: 100%; }
  li { grid-template-columns: minmax(0, 1fr); }
  .what button { padding-inline: 0; }
}
</style>
