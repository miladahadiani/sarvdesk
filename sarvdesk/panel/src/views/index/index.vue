<template>
  <div>
    <section class="hero">
      <div class="crown">
        <tree :live="online > 0"/>
        <dl>
          <div style="top: 17%"><dt>{{ T('OnlineNow') }}</dt><dd>{{ show(online) }}</dd></div>
          <div style="top: 47%"><dt>{{ T('NavComputers') }}</dt><dd>{{ show(computers) }}</dd></div>
          <div v-if="isAdmin" style="top: 73%"><dt>{{ L('Users') }}</dt><dd>{{ show(people) }}</dd></div>
        </dl>
      </div>
      <div class="recent">
        <header>
          <h2>{{ T(isAdmin ? 'RecentConnections' : 'MyPeer') }}</h2>
          <router-link :to="{ name: isAdmin ? 'AuditConn' : 'MyPeer' }">{{ T('ShowAll') }}</router-link>
        </header>
        <ul v-if="rows.length">
          <li v-for="r in rows" :key="r.key">
            <span class="who" :class="{ faint: r.faint }">{{ r.title }}</span>
            <span class="to">{{ r.detail }}</span>
            <time>{{ r.time }}</time>
          </li>
        </ul>
        <p v-else-if="loaded">{{ T('NoConnectionsYet') }}</p>
      </div>
    </section>

    <section v-if="isAdmin" class="setup">
      <div>
        <h2>{{ T('ServerDetails') }}</h2>
        <p>{{ T('ServerDetailsNote') }}</p>
      </div>
      <dl>
        <div v-for="d in details" :key="d.label">
          <dt>{{ T(d.label) }}</dt>
          <dd>{{ d.value || '-' }}</dd>
          <el-button v-if="d.value" size="small" @click="handleClipboard(d.value, $event)">{{ T('Copy') }}</el-button>
        </div>
      </dl>
    </section>
  </div>
</template>

<script setup>
  import { computed, onActivated, onMounted, onUnmounted, ref } from 'vue'
  import Tree from '@/components/brand/tree.vue'
  import { useAppStore } from '@/store/app'
  import { useUserStore } from '@/store/user'
  import { list as allPeers } from '@/api/peer'
  import { list as myPeers } from '@/api/my/peer'
  import { list as connections } from '@/api/audit'
  import { list as users } from '@/api/user'
  import { handleClipboard } from '@/utils/clipboard'
  import { timeAgo } from '@/utils/time'
  import { L, T } from '@/utils/i18n'

  const userStore = useUserStore()
  const isAdmin = computed(() => userStore.route_names.includes('*'))
  const online = ref(null)
  const computers = ref(null)
  const people = ref(null)
  const rows = ref([])
  const loaded = ref(false)
  const show = n => n === null ? '-' : n

  const load = async () => {
    const peers = isAdmin.value ? allPeers : myPeers
    const get = p => p.then(r => r.data).catch(_ => null)
    const [all, live, team, conns] = await Promise.all([
      get(peers({ page: 1, page_size: 50 })),
      get(peers({ page: 1, page_size: 1, time_ago: -60 })),
      isAdmin.value ? get(users({ page: 1, page_size: 1 })) : null,
      isAdmin.value ? get(connections({ page: 1, page_size: 6 })) : null,
    ])
    computers.value = all?.total ?? null
    online.value = live?.total ?? null
    people.value = team?.total ?? null
    const known = Object.fromEntries((all?.list || []).map(p => [p.id, p.alias || p.hostname]))
    rows.value = isAdmin.value
      ? (conns?.list || []).slice(0, 6).map(c => ({
        key: c.id,
        title: c.from_name || c.from_peer || T('NotCompleted'),
        faint: !c.from_peer,
        detail: known[c.peer_id] || c.peer_id,
        time: timeAgo(new Date(c.created_at.replace(' ', 'T')).getTime()),
      }))
      : (all?.list || []).slice(0, 6).map(p => ({
        key: p.row_id, title: p.alias || p.hostname || p.id, detail: p.id,
        time: p.last_online_time ? timeAgo(p.last_online_time * 1000) : '-',
      }))
    loaded.value = true
  }

  const conf = computed(() => useAppStore().setting.rustdeskConfig)
  const details = computed(() => [
    { label: 'IdServer', value: conf.value.id_server },
    { label: 'RelayServer', value: conf.value.relay_server },
    { label: 'ApiServer', value: conf.value.api_server },
    { label: 'Key', value: conf.value.key },
  ])

  let timer
  onMounted(() => { load(); timer = setInterval(load, 30000) })
  onActivated(load)
  onUnmounted(() => clearInterval(timer))
</script>

<style scoped lang="scss">
h2 { margin: 0; font-size: 16px; font-weight: 600; }

.hero {
  display: grid;
  grid-template-columns: minmax(320px, 5fr) 7fr;
  border-radius: 20px;
  overflow: hidden;
  border: 1px solid var(--line);
  background: var(--surface);
}

.crown {
  --tree-on: #22b088;
  position: relative;
  box-sizing: border-box;
  height: 440px;
  padding: 48px 0 48px 48px;
  background: var(--cypress);
  color: #fff;

  dl { position: absolute; inset-block: 48px; inset-inline: 250px 36px; margin: 0; }
  dl > div {
    position: absolute;
    inset-inline: 0;
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    transform: translateY(-50%);
    padding-bottom: 6px;
    border-bottom: 1px solid rgba(255, 255, 255, .2);
  }
  dt { color: #cfe2db; }
  dd { margin: 0; font-size: 38px; font-weight: 560; line-height: 1; letter-spacing: -.03em; font-variant-numeric: tabular-nums; }
}

.recent {
  padding: 28px 32px;

  header { display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 10px; }
  a { color: var(--action); text-decoration: none; font-weight: 550; }
  a:hover { text-decoration: underline; }
  ul { margin: 0; padding: 0; list-style: none; }
  li {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) 110px;
    gap: 16px;
    padding: 15px 0;
    border-bottom: 1px solid var(--line);
  }
  li:last-child { border-bottom: 0; }
  span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .who { font-weight: 550; }
  .faint { font-weight: 400; color: var(--ink-2); }
  .to, time, p { color: var(--ink-2); }
  time { text-align: end; }
}

.setup {
  display: grid;
  grid-template-columns: minmax(320px, 5fr) 7fr;
  margin-top: 40px;

  p { max-width: 34ch; margin: 8px 0 0; color: var(--ink-2); line-height: 1.5; }
  dl { margin: 0; padding: 0 32px; }
  dl > div { display: grid; grid-template-columns: 110px 1fr auto; gap: 16px; align-items: center; min-height: 46px; border-bottom: 1px solid var(--line); }
  dl > div:last-child { border-bottom: 0; }
  dt { color: var(--ink-2); }
  dd { margin: 0; overflow-wrap: anywhere; }
}

@media (max-width: 1080px) {
  .hero, .setup { grid-template-columns: minmax(0, 1fr); }
  .setup { gap: 16px; }
  .setup dl { padding: 0; }
}
@media (max-width: 560px) {
  .crown { height: 290px; padding: 32px 0 32px 24px; }
  .crown dl { inset-block: 32px; inset-inline: 156px 20px; }
  .crown dt { white-space: nowrap; }
  .crown dd { font-size: 28px; }
  .recent { padding: 24px 20px; }
  .recent li { grid-template-columns: minmax(0, 1fr) auto; gap: 2px 12px; }
  .recent .to { grid-row: 2; }
  .setup dl > div { grid-template-columns: 1fr auto; padding: 8px 0; gap: 2px 12px; }
  .setup dt { grid-column: 1 / -1; }
}
</style>
