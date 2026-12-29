<template>
  <div v-if="list" class="stack">
    <p class="lead">{{ L('Everything the server warned you about, newest first. The last 500 alerts stay here.') }}</p>
    <el-card>
      <el-input v-model="words" clearable :placeholder="L('Search the alerts')" :aria-label="L('Search the alerts')"/>
      <p v-if="!found.length" class="none">{{ L(list.length ? 'No alert has these words.' : 'No alerts yet.') }}</p>
      <ul v-else>
        <li v-for="a in shown" :key="a.id" :class="{ fresh: a.id > before }">
          <strong>{{ P(a.subject) }}</strong>
          <time>{{ showDate(a.at, true) }}</time>
          <p>{{ P(a.text) }}</p>
        </li>
      </ul>
      <el-pagination v-if="found.length > SIZE" v-model:current-page="page" layout="prev, pager, next" :pager-count="5" :page-size="SIZE" :total="found.length"/>
    </el-card>
    <p class="foot"><router-link :to="{ name: 'EmailAlerts' }">{{ L('Get these alerts by email') }}</router-link></p>
  </div>
</template>

<script setup>
  import { computed, ref, watch } from 'vue'
  import { recentAlerts } from '@/api/server'
  import { L, P, showDate } from '@/utils/i18n'
  import { markAlertsSeen, waiting } from '@/utils/waiting'

  const SIZE = 25
  const list = ref(null)
  const words = ref('')
  const page = ref(1)
  const before = Number(localStorage.getItem('alert_seen')) || 0

  const load = async () => {
    list.value = (await recentAlerts(true).catch(_ => null))?.data || list.value || []
    if (waiting.alert) markAlertsSeen()
  }
  load()
  watch(() => waiting.alert, load)
  watch(words, () => { page.value = 1 })

  const found = computed(() => {
    const w = words.value.trim().toLowerCase()
    return w ? list.value.filter(a => `${P(a.subject)} ${P(a.text)}`.toLowerCase().includes(w)) : list.value
  })
  const shown = computed(() => found.value.slice((page.value - 1) * SIZE, page.value * SIZE))
</script>

<style scoped lang="scss" src="./page.scss"></style>
<style scoped lang="scss">
ul { margin: 16px 0 0; padding: 0; list-style: none; }
li { display: grid; grid-template-columns: 1fr auto; gap: 2px 16px; padding: 14px 0; border-top: 1px solid var(--line); }
li.fresh strong { color: var(--action); }
strong { font-weight: 600; }
strong::first-letter { text-transform: uppercase; }
time { color: var(--ink-2); font-size: 13px; }
.el-card li p { grid-column: 1 / -1; margin: 0; overflow-wrap: anywhere; }
.el-card p.none { margin: 16px 0 0; }
.el-pagination { margin-top: 12px; justify-content: center; }
@media (max-width: 560px) { li { grid-template-columns: 1fr; } }
</style>
