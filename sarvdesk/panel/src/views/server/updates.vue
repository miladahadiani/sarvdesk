<template>
  <div v-if="loaded" class="stack">
    <el-card v-if="!u">
      <h2>{{ L('Not set up yet') }}</h2>
      <p style="margin: 0">{{ L('Ubuntu updates are not set up on this server. Run install-server.sh again.') }}</p>
    </el-card>
    <template v-else>
      <el-card>
        <h2>{{ title }}</h2>
        <p>{{ L('Last checked: {0}', [u.checked ? showDate(u.checked, true) : L('never')]) }}</p>
        <p v-if="busy" class="note" role="status"><el-icon class="is-loading"><el-icon-loading/></el-icon>{{ L(DOING[task?.phase === 'running' ? task.action : 'wait']) }}</p>
        <p v-else-if="task?.phase === 'failed'" class="problem">{{ L('The last task did not finish. See the log below.') }}</p>
        <p v-else-if="held" class="problem">{{ L('Ubuntu held these back, because installing them would remove something else or because it gives them to a few servers at a time. Try again tomorrow, or ask whoever looks after the server.') }}</p>
        <el-button v-if="u.waiting.length" type="primary" :disabled="busy" @click="update">{{ L('Update now') }}</el-button>
        <el-button :disabled="busy" @click="ask({ action: 'check' })">{{ L('Look for updates') }}</el-button>
        <ul v-if="u.waiting.length" class="files list">
          <li v-for="p in shown" :key="p.name">
            <span><bdi>{{ p.name }}</bdi> <el-tag v-if="p.security" type="warning" size="small">{{ L('Security') }}</el-tag></span>
            <bdi class="size">{{ p.from }} → {{ p.to }}</bdi>
          </li>
        </ul>
        <el-button v-if="u.waiting.length > shown.length" @click="all = true">{{ L('Show all {0}', [u.waiting.length]) }}</el-button>
      </el-card>

      <el-card>
        <h2>{{ L(u.restart_needed ? 'The server needs a restart' : 'Restart') }}</h2>
        <p>{{ L(u.restart_needed && u.auto ? 'It restarts by itself at {0}. You can also do it now.' : 'A restart ends all remote sessions. The panel comes back after about two minutes.', [u.restart_at]) }}</p>
        <el-button :type="u.restart_needed ? 'primary' : ''" :disabled="busy" @click="restart">{{ L('Restart the server') }}</el-button>
      </el-card>

      <el-card>
        <h2>{{ L('Automatic updates') }}</h2>
        <p>{{ L('Ubuntu installs updates every day by itself. The server restarts only when an update needs it, at this hour.') }}</p>
        <el-form label-position="top" @submit.prevent>
          <el-form-item>
            <el-switch v-model="form.auto" :active-text="L('Install updates automatically')"/>
          </el-form-item>
          <el-form-item v-if="form.auto" :label="L('Restart at')">
            <el-select v-model="form.restart_at" style="max-width: 200px">
              <el-option v-for="h in hours" :key="h" :label="h" :value="h"/>
            </el-select>
          </el-form-item>
          <p v-if="!form.auto" class="problem">{{ L('Security problems stay open until you update by hand.') }}</p>
          <el-button type="primary" :disabled="busy || !changed" @click="save">{{ L('Save') }}</el-button>
        </el-form>
      </el-card>

      <el-card v-if="u.log">
        <h2>{{ L('Log of the last task') }}</h2>
        <pre dir="ltr" tabindex="0">{{ u.log }}</pre>
      </el-card>
    </template>
  </div>
</template>

<script setup>
  import { computed, onUnmounted, ref } from 'vue'
  import { askUbuntu, ubuntuUpdates } from '@/api/server'
  import { askCode } from '@/utils/askCode'
  import { L, showDate } from '@/utils/i18n'

  const DOING = {
    wait: 'Waiting for the server',
    check: 'Looking for updates',
    update: 'Installing updates. This can take several minutes.',
    restart: 'Restarting. This page comes back by itself.',
    settings: 'Saving the settings',
  }
  const FEW = 8
  const u = ref(null)
  const loaded = ref(false)
  const all = ref(false)
  const asked = ref(false)
  const form = ref({})

  const task = computed(() => u.value?.task)
  const busy = computed(() => asked.value || u.value.queued || task.value?.phase === 'running')
  const shown = computed(() => all.value ? u.value.waiting : u.value.waiting.slice(0, FEW))
  const changed = computed(() => form.value.auto !== u.value.auto || form.value.restart_at !== u.value.restart_at)
  const hours = computed(() => [...new Set([...Array.from({ length: 24 }, (_, h) => `${String(h).padStart(2, '0')}:00`), u.value.restart_at])].sort())
  const held = computed(() => task.value?.action === 'update' && task.value.phase === 'done' && u.value.waiting.length)
  const title = computed(() => {
    const security = u.value.waiting.filter(p => p.security).length
    if (u.value.waiting.length === 1) return L(security ? '1 security update is waiting' : '1 update is waiting')
    return u.value.waiting.length ? L('{0} updates are waiting, {1} for security', [u.value.waiting.length, security]) : L('Ubuntu is up to date')
  })

  let timer
  const load = async () => {
    clearTimeout(timer)
    const res = await ubuntuUpdates().catch(_ => null)
    if (res) {
      const first = !loaded.value
      const wasBusy = u.value && busy.value
      u.value = res.data
      loaded.value = true
      if (u.value && (first || wasBusy && !busy.value)) form.value = { auto: u.value.auto, restart_at: u.value.restart_at }
    }
    timer = setTimeout(load, u.value && busy.value ? 4000 : 30000)
  }
  load()
  onUnmounted(() => clearTimeout(timer))

  const ask = async data => {
    asked.value = true
    await askUbuntu(data).catch(_ => null)
    asked.value = false
    load()
  }
  const withCode = async (title, note, data) => {
    const code = await askCode(title, note)
    if (code) ask({ ...data, code })
  }
  const CODE = 'Enter the 6-digit code from your authenticator app to continue.'
  const update = () => withCode(L('Update now'), `${L('Remote sessions may stop for a minute.')} ${L(CODE)}`, { action: 'update' })
  const restart = () => withCode(L('Restart the server'), `${L('All remote sessions end.')} ${L(CODE)}`, { action: 'restart' })
  const save = () => withCode(L('Automatic updates'), L(CODE), { action: 'settings', ...form.value })
</script>

<style scoped lang="scss" src="./page.scss"></style>
<style scoped lang="scss">
.list { margin: 18px 0 14px; }
.el-card p.note { display: flex; align-items: center; gap: 8px; color: var(--action); font-weight: 550; }
pre { max-height: 320px; margin: 0; padding: 12px 14px; overflow: auto; border-radius: 9px; background: var(--action-soft); font-size: 12px; line-height: 1.5; }
</style>
