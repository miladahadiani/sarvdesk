<template>
  <div class="help">
    <aside :class="{ open: menu }">
      <button type="button" class="toggle" :aria-expanded="menu" @click="menu = !menu">{{ L('Topics') }}</button>
      <nav :aria-label="T('Help')">
        <div v-for="g in groups" :key="g.title">
          <h3>{{ g.title }}</h3>
          <button v-for="t in g.topics" :key="t.id" type="button" @click="open(t.id)">{{ t.title }}</button>
        </div>
      </nav>
    </aside>
    <article>
      <div class="find" role="search">
        <el-input ref="box" v-model="q" size="large" clearable :prefix-icon="Search" :placeholder="L('Search the help, for example: change password')" :aria-label="L('Search the help')" @keydown.esc="q = ''"/>
      </div>
      <p v-if="!q.trim()" class="often">{{ L('People often look for') }} <button v-for="w in often" :key="w" type="button" @click="q = w">{{ w }}</button></p>
      <div v-if="q.trim()" class="results" aria-live="polite">
        <p class="count">{{ results.length ? L('Results: {0}', [results.length]) : L('Nothing matches. Try one or two simple words, such as backup or password.') }}</p>
        <section v-for="r in results" :key="r.id" class="result">
          <h2><button type="button" @click="open(r.id)"><template v-for="(m, i) in mark(r.title)" :key="i"><mark v-if="m.hit">{{ m.part }}</mark><template v-else>{{ m.part }}</template></template></button></h2>
          <div v-for="(f, n) in r.found" :key="n" class="piece">
            <strong v-if="f.head"><template v-for="(m, i) in mark(f.head)" :key="i"><mark v-if="m.hit">{{ m.part }}</mark><template v-else>{{ m.part }}</template></template></strong>
            <p dir="auto"><template v-for="(m, i) in mark(f.text)" :key="i"><mark v-if="m.hit">{{ m.part }}</mark><template v-else>{{ m.part }}</template></template></p>
          </div>
          <button type="button" class="more" @click="open(r.id)">{{ L('Open this topic') }}</button>
        </section>
      </div>
      <div v-show="!q.trim()">
      <section v-for="t in topics" :id="`help-${t.id}`" :key="t.id">
        <h2>{{ t.title }}</h2>
        <template v-for="(b, i) in t.body" :key="i">
          <p v-if="b.p">{{ b.p }}</p>
          <ol v-else-if="b.steps"><li v-for="s in b.steps" :key="s">{{ s }}</li></ol>
          <dl v-else-if="b.qa">
            <template v-for="[q, a] in b.qa" :key="q"><dt>{{ q }}</dt><dd>{{ a }}</dd></template>
          </dl>
          <div v-else-if="b.code" class="code">
            <pre dir="ltr" tabindex="0">{{ b.code }}</pre>
            <el-button @click="handleClipboard(b.code, $event)">{{ b.copy }}</el-button>
          </div>
          <div v-else-if="b.rows" class="scroll">
            <table>
              <thead><tr><th v-for="h in b.head" :key="h">{{ h }}</th></tr></thead>
              <tbody><tr v-for="r in b.rows" :key="r.join()"><td v-for="(c, n) in r" :key="n" dir="auto">{{ c }}</td></tr></tbody>
            </table>
          </div>
        </template>
        <el-button v-if="t.id === 'firewall'" @click="handleClipboard(rulesText, $event)">{{ L('Copy the rules for the customer') }}</el-button>
      </section>
      </div>
    </article>
  </div>
</template>

<script setup>
  import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import { Search } from '@element-plus/icons-vue'
  import { useAppStore } from '@/store/app'
  import { useUserStore } from '@/store/user'
  import { handleClipboard } from '@/utils/clipboard'
  import { L, T } from '@/utils/i18n'
  import { helpTopics, firewallRules, forTechnicians } from '@/views/help/content'
  import { buildIndex, marked, search, searchWords } from '@/views/help/search'

  const conf = computed(() => useAppStore().setting.rustdeskConfig)
  const panel = computed(() => (conf.value.api_server || '').match(/^https?:\/\/([^:/]+)(?::(\d+))?/))
  const server = computed(() => (conf.value.id_server || '').replace(/:\d+$/, '') || panel.value?.[1] || L('your server'))
  const apiPort = computed(() => panel.value?.[2] || (conf.value.api_server?.startsWith('https') ? '443' : '80'))
  const fill = text => text.replaceAll('{server}', server.value).replaceAll('{port}', apiPort.value)
  const translate = v => typeof v === 'string'
    ? fill(L(v))
    : Array.isArray(v) ? v.map(translate)
      : Object.fromEntries(Object.entries(v).map(([k, x]) => [k, k === 'id' || k === 'words' ? x : k === 'code' ? fill(x) : translate(x)]))
  // Pages and work that only admins have are left out for technicians.
  const isAdmin = computed(() => useUserStore().route_names.includes('*'))
  const shown = computed(() => isAdmin.value ? helpTopics : helpTopics.filter(t => forTechnicians.includes(t.id)))
  const all = computed(() => translate(shown.value))
  const rulesText = computed(() => translate(firewallRules).map(r => r.join(' | ')).join('\n'))
  // The order in the menu is also the order on the page.
  const groups = computed(() => [
    [L('Start here'), ['pages', 'overview', 'map', 'start', 'support']],
    [L('Computers'), ['computers-menu', 'all-computers', 'customer-access', 'books']],
    [L('Helping customers'), ['requests', 'unattended', 'deploy', 'signing', 'apps']],
    [L('Your team'), ['team-pages', 'people', 'access', 'first-day', 'leaving', 'my-pages', 'account', 'two-factor', 'report', 'activity-pages', 'history']],
    [L('The customer\'s network'), ['firewall', 'mikrotik']],
    [L('Your server'), ['server', 'security', 'strangers', 'alerts', 'status', 'updates', 'backup', 'move', 'server-tools', 'care', 'problems']],
  ].map(([title, ids]) => ({ title, topics: ids.map(id => all.value.find(t => t.id === id)).filter(Boolean) })).filter(g => g.topics.length))
  const topics = computed(() => groups.value.flatMap(g => g.topics))

  const menu = ref(false)
  const box = ref(null)
  const q = ref('')
  const often = computed(() => !isAdmin.value ? [L('Ticket'), L('Change password'), L('Lost phone'), L('Excel report')] : [L('New customer'), L('Active Directory'), L('Change password'), L('White list'), L('Excel report'), L('Security'), L('Lost phone')])
  const index = computed(() => buildIndex(all.value, shown.value))
  const results = computed(() => search(index.value, q.value))
  const words = computed(() => searchWords(q.value))
  const mark = text => marked(text, words.value)
  const open = async id => {
    q.value = ''
    menu.value = false
    await nextTick()
    document.getElementById(`help-${id}`)?.scrollIntoView({ behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' })
  }

  const route = useRoute()
  const follow = () => route.name === 'Help' && route.query.topic && open(route.query.topic)
  watch(() => route.query.topic, follow)
  const slash = e => {
    if (e.key !== '/' || e.ctrlKey || e.metaKey || e.target.closest('input, textarea, [contenteditable]')) return
    e.preventDefault()
    box.value.focus()
  }
  onMounted(() => { follow(); addEventListener('keydown', slash) })
  onUnmounted(() => removeEventListener('keydown', slash))
</script>

<style scoped lang="scss">
.help { display: grid; grid-template-columns: 230px minmax(0, 760px); gap: 48px; }
aside { position: sticky; top: 92px; align-self: start; max-height: calc(100vh - 110px); overflow-y: auto; scrollbar-width: thin; margin-inline-start: -12px; }
nav, nav div { display: grid; gap: 2px; }
nav { gap: 18px; }
h3 { margin: 0; padding: 0 12px 4px; color: var(--ink-2); font-size: 12.5px; font-weight: 550; }
.toggle { display: none; }
.find { position: sticky; top: 72px; z-index: 5; margin: -14px 0 8px; padding: 14px 0 10px; background: var(--page); }
.often { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin: 18px 0 28px; color: var(--ink-2); }
.often button, .more { padding: 4px 12px; margin: 0; border: 1px solid var(--line); border-radius: 99px; background: var(--surface); color: var(--ink); font: inherit; font-size: 13.5px; cursor: pointer; }
.often button:hover, .more:hover { border-color: var(--action); color: var(--action); }
.find :deep(.el-input__prefix) { margin-inline-end: 8px; }
.count { color: var(--ink-2); }
.result { margin-bottom: 16px; padding: 20px 22px; border: 1px solid var(--line); border-radius: 14px; background: var(--surface); }
.result h2 { font-size: 18px; }
.result h2 button { padding: 0; border: 0; background: none; color: inherit; font: inherit; letter-spacing: inherit; text-align: start; cursor: pointer; }
.result h2 button:hover { color: var(--action); }
.piece { margin-bottom: 12px; }
.piece strong { font-weight: 600; }
.piece p { margin: 2px 0 0; color: var(--ink-2); }
.more { margin: 2px 0 0; }
mark { border-radius: 3px; background: var(--action-soft); color: var(--action); font-weight: 600; }
nav button {
  padding: 8px 12px;
  border: 0;
  border-radius: 9px;
  background: none;
  color: var(--ink);
  font: inherit;
  text-align: start;
  cursor: pointer;

  &:hover { background: var(--action-soft); color: var(--action); }
}
section { padding-bottom: 44px; scroll-margin-top: 152px; }
h2 { margin: 0 0 12px; font-size: 20px; font-weight: 620; letter-spacing: -.01em; }
p, li, dd { max-width: 68ch; line-height: 1.6; }
p { margin: 0 0 14px; }
ol { margin: 0 0 16px; padding-left: 20px; }
li { padding: 3px 0 3px 4px; }
dl { margin: 0; }
dt { margin-top: 18px; font-weight: 600; }
dd { margin: 4px 0 0; color: var(--ink-2); }
.code { margin-bottom: 20px; }
pre { margin: 0 0 12px; padding: 14px 16px; overflow-x: auto; border: 1px solid var(--line); border-radius: 14px; background: var(--surface); font-size: 12.5px; line-height: 1.6; }
.scroll { overflow-x: auto; margin-bottom: 16px; border: 1px solid var(--line); border-radius: 14px; background: var(--surface); }
table { width: 100%; border-collapse: collapse; }
th, td { padding: 11px 14px; border-bottom: 1px solid var(--line); text-align: start; vertical-align: top; line-height: 1.5; }
tr:last-child td { border-bottom: 0; }
th { color: var(--ink-2); font-weight: 550; }
@media (max-width: 1000px) { .help { grid-template-columns: minmax(0, 1fr); gap: 24px; }  aside { position: static; max-height: none; margin: 0; order: 0; }
  .toggle { display: block; width: 100%; padding: 12px 16px; border: 1px solid var(--line); border-radius: 12px; background: var(--surface); color: var(--ink); font: inherit; font-weight: 600; text-align: start; cursor: pointer; }
  nav { display: none; padding-top: 12px; } .open nav { display: grid; } .find { position: static; } section { scroll-margin-top: 92px; } }
</style>
