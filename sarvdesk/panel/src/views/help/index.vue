<template>
  <div class="help">
    <nav :aria-label="T('Help')">
      <button v-for="t in topics" :key="t.id" type="button" @click="go(t.id)">{{ t.title }}</button>
    </nav>
    <article>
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
            <el-button @click="handleClipboard(b.code, $event)">{{ L('Copy the rules') }}</el-button>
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
    </article>
  </div>
</template>

<script setup>
  import { computed } from 'vue'
  import { useAppStore } from '@/store/app'
  import { handleClipboard } from '@/utils/clipboard'
  import { L, T } from '@/utils/i18n'
  import { helpTopics, firewallRules } from '@/views/help/content'

  const conf = computed(() => useAppStore().setting.rustdeskConfig)
  const server = computed(() => (conf.value.id_server || '').replace(/:\d+$/, '') || L('your server'))
  const panel = computed(() => (conf.value.api_server || '').match(/^https?:\/\/[^:/]+(?::(\d+))?/))
  const apiPort = computed(() => panel.value?.[1] || (conf.value.api_server?.startsWith('https') ? '443' : '80'))
  const fill = text => text.replace('{server}', server.value).replace('{port}', apiPort.value)
  const translate = v => typeof v === 'string'
    ? fill(L(v))
    : Array.isArray(v) ? v.map(translate)
      : Object.fromEntries(Object.entries(v).map(([k, x]) => [k, k === 'id' ? x : k === 'code' ? fill(x) : translate(x)]))
  const topics = computed(() => translate(helpTopics))
  const rulesText = computed(() => translate(firewallRules).map(r => r.join(' | ')).join('\n'))
  const go = id => document.getElementById(`help-${id}`).scrollIntoView({ behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' })
</script>

<style scoped lang="scss">
.help { display: grid; grid-template-columns: 210px minmax(0, 760px); gap: 48px; }
nav { position: sticky; top: 92px; align-self: start; display: grid; gap: 2px; margin-left: -12px; }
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
section { padding-bottom: 44px; scroll-margin-top: 92px; }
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
@media (max-width: 1000px) { .help { grid-template-columns: minmax(0, 1fr); gap: 24px; } nav { position: static; } }
</style>
