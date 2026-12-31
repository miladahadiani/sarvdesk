<template>
  <div v-if="s" class="stack">
    <p class="lead">{{ L('Decide which customer computers can be reached. Technicians can always work from anywhere, but they still have to sign in.') }}</p>

    <el-card>
      <div class="rule">
        <div>
          <h2 id="list">{{ L('Only from my list of networks') }}</h2>
          <p>{{ L('A customer computer can only be reached while it is connected from an internet (WAN) address below.') }}</p>
        </div>
        <el-switch :model-value="s.list_on" :loading="busy" aria-labelledby="list" @change="v => rules(v, s.known_only)"/>
      </div>
      <div v-if="s.list_on" class="state" :class="{ open }" role="status">
        <template v-if="open">
          <strong>{{ L('Every network is allowed until {0}.', [showDate(s.open_until, true)]) }}</strong>
          <el-button @click="openFor(0)">{{ L('Use the list again now') }}</el-button>
        </template>
        <template v-else>
          <strong>{{ L('The list is on.') }}</strong>
          <span>{{ L('Allow every network for') }}</span>
          <el-button v-for="[h, name] in HOURS" :key="h" @click="openFor(h)">{{ name }}</el-button>
        </template>
      </div>
      <form class="add" @submit.prevent="save">
        <el-input v-model="form.name" maxlength="100" :placeholder="L('Customer or office')" :aria-label="L('Customer or office')"/>
        <el-input v-model="form.range" dir="ltr" placeholder="203.0.113.7" :aria-label="L('WAN address')"/>
        <el-button native-type="submit" :type="form.range.trim() ? 'primary' : ''" :disabled="!form.range.trim()">{{ L(form.id ? 'Save' : 'Add') }}</el-button>
        <el-button v-if="form.id" @click="clear">{{ L('Cancel') }}</el-button>
      </form>
      <p v-if="inside" class="problem">{{ L('This is an address inside an office. Enter the internet (WAN) address of the network instead.') }}</p>
      <p v-if="!s.addresses.length" class="none">{{ L('No addresses yet. A range such as 203.0.113.0/24 works too.') }}</p>
      <ul v-else class="files">
        <li v-for="a in s.addresses" :key="a.id">
          <span><bdi>{{ a.name || L('No name given') }}</bdi></span>
          <bdi class="size" dir="ltr">{{ a.range }}</bdi>
          <span class="acts">
            <el-button size="small" @click="Object.assign(form, { id: a.id, name: a.name, range: a.range })">{{ L('Change') }}</el-button>
            <el-button size="small" @click="drop(a)">{{ L('Delete') }}</el-button>
          </span>
        </li>
      </ul>
    </el-card>

    <el-card>
      <div class="rule">
        <div>
          <h2 id="known">{{ L('Only approved computers') }}</h2>
          <p>{{ L('Nobody can connect to a new computer, not even an admin, until you approve it here, put it in a group, or add it to an admin\'s address book.') }}</p>
        </div>
        <el-switch :model-value="s.known_only" :loading="busy" aria-labelledby="known" @change="v => rules(s.list_on, v)"/>
      </div>
    </el-card>

    <el-card>
      <h2>{{ L('Computers to check') }}</h2>
      <p>{{ L('Computers of the last 30 days that are blocked, not approved, or outside your list of networks.') }}</p>
      <p v-if="!check.length" class="none">{{ L('There is nothing to check.') }}</p>
      <ul v-else class="files">
        <li v-for="c in check" :key="c.id">
          <span class="pc">
            <strong><bdi>{{ c.hostname || c.id }}</bdi></strong>
            <small><bdi dir="ltr">{{ c.id }}</bdi><template v-if="c.ip">, <bdi dir="ltr">{{ c.ip }}</bdi></template></small>
            <span class="tags">
              <el-tag v-if="c.blocked" type="danger" size="small">{{ L('Blocked') }}</el-tag>
              <el-tag v-else-if="!c.known" type="warning" size="small">{{ L('Not approved') }}</el-tag>
              <el-tag v-if="!c.blocked && !c.listed" type="info" size="small">{{ L('Network not in the list') }}</el-tag>
            </span>
          </span>
          <span class="acts">
            <el-button v-if="c.blocked" size="small" @click="decide(c, '')">{{ L('Unblock') }}</el-button>
            <template v-else>
              <el-button v-if="!c.known" size="small" type="primary" @click="decide(c, 'allowed')">{{ L('Approve') }}</el-button>
              <el-button v-if="!c.listed && c.ip" size="small" @click="allow(c)">{{ L('Allow its network') }}</el-button>
              <el-button size="small" @click="decide(c, 'blocked')">{{ L('Block') }}</el-button>
            </template>
          </span>
        </li>
      </ul>
      <el-button v-if="attention.length > check.length" class="more" @click="all = true">{{ L('Show all') }}</el-button>
    </el-card>
    <p class="foot">{{ L('A change also ends open sessions that are no longer allowed, within about 15 seconds.') }} <router-link :to="{ name: 'Help', query: { topic: 'customer-access' } }">{{ L('Help') }}</router-link></p>
  </div>
</template>

<script setup>
  import { computed, onUnmounted, reactive, ref } from 'vue'
  import { ElMessageBox } from 'element-plus'
  import { access, decideComputers, deleteAccessAddress, openAccess, saveAccessAddress, saveAccessRules } from '@/api/server'
  import { L, showDate } from '@/utils/i18n'

  const HOURS = [[1, L('1 hour')], [4, L('4 hours')], [24, L('1 day')], [168, L('1 week')]]
  const s = ref(null)
  const busy = ref(false)
  const now = ref(Date.now() / 1000)
  const form = reactive({ id: 0, name: '', range: '' })
  const all = ref(false)

  const load = async () => {
    const d = (await access().catch(_ => null))?.data
    if (d) s.value = d
    now.value = Date.now() / 1000
  }
  load()
  const timer = setInterval(load, 20000)
  onUnmounted(() => clearInterval(timer))

  const open = computed(() => s.value.open_until > now.value)
  const attention = computed(() => s.value.computers.filter(c => c.blocked || !c.known || s.value.addresses.length && !c.listed))
  const check = computed(() => all.value ? attention.value : attention.value.slice(0, 20))
  const inside = computed(() => /^\s*(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.|127\.|169\.254\.)/.test(form.range))

  const ask = (text, title, yes) => ElMessageBox.confirm(text, title, { confirmButtonText: yes, cancelButtonText: L('Cancel') }).catch(_ => null)
  const run = async call => {
    busy.value = true
    const ok = await call.catch(_ => null)
    await load()
    busy.value = false
    return ok
  }
  const rules = async (list, known) => {
    const out = s.value.computers.filter(c => !c.blocked && (list && !s.value.list_on && !c.listed || known && !s.value.known_only && !c.known)).length
    if (out && !await ask(L('{0} computers of the last 30 days cannot be reached after this. They are listed under Computers to check.', [out]), L('Turn this on?'), L('Turn on'))) return
    run(saveAccessRules(list, known))
  }
  const openFor = hours => run(openAccess(hours))
  const clear = () => Object.assign(form, { id: 0, name: '', range: '' })
  const save = async () => { if (form.range.trim() && await run(saveAccessAddress({ ...form }))) clear() }
  const drop = async a => {
    if (await ask(L('Computers in this network cannot be reached any more while the list is on.'), L('Delete {0}?', [a.name || a.range]), L('Delete'))) run(deleteAccessAddress(a.id))
  }
  const allow = c => Object.assign(form, { id: 0, name: c.hostname, range: c.ip }) && document.getElementById('list').scrollIntoView({ block: 'center' })
  const decide = async (c, state) => {
    if (state === 'blocked' && !await ask(L('Nobody can connect to it until you unblock it. An open session ends.'), L('Block {0}?', [c.hostname || c.id]), L('Block'))) return
    run(decideComputers([c.id], state))
  }
</script>

<style scoped lang="scss" src="./page.scss"></style>
<style scoped lang="scss">
.rule { display: flex; align-items: flex-start; justify-content: space-between; gap: 24px; }
.rule p { margin-bottom: 0; }
.state { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 10px; margin-top: 18px; padding: 12px 14px; border-radius: 9px; background: var(--action-soft); }
.state.open { background: var(--alert-soft); }
.state strong { flex: 1 1 100%; font-weight: 600; }
.state.open strong { flex: 1 1 200px; }
.state .el-button { margin: 0; }
.add { display: grid; grid-template-columns: 1.3fr 1fr auto auto; gap: 10px; margin: 20px 0 14px; }
.add .el-button { margin: 0; }
.el-card p.none { margin: 0; }
.acts { display: flex; flex-wrap: wrap; gap: 6px; }
.acts .el-button { margin: 0; }
.pc { display: grid; gap: 3px; overflow-wrap: anywhere; }
.pc small { color: var(--ink-2); font-size: 13px; }
.tags { display: flex; flex-wrap: wrap; gap: 6px; }
.files .tags .el-tag { flex: none; }
.tags:empty { display: none; }
.more { margin-top: 12px; }
@media (max-width: 620px) { .add { grid-template-columns: minmax(0, 1fr); } }
</style>
