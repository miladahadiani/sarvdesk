<template>
  <div v-if="state" class="page">
    <p class="lead">A backup holds everything needed to move or rebuild the server: accounts, two-factor sign-in, address books, tags, computers, groups, history, settings and the server key. Uploaded apps are not in it. It is encrypted, and only your backup key opens it.</p>

    <el-card>
      <h2>Backup key</h2>
      <template v-if="state.has_key">
        <p>Your key from {{ day(state.key_made_at) }} is in use. The panel never shows it again, so if it is lost, make a new one and back up again.</p>
        <el-button @click="makeKey">Make a new key</el-button>
      </template>
      <template v-else>
        <p>Start here. You need the key to restore a backup, so store it away from this server.</p>
        <el-button type="primary" @click="makeKey">Make a backup key</el-button>
      </template>
    </el-card>

    <el-card>
      <h2>Schedule and email</h2>
      <p v-if="!state.has_key">Make a backup key above, then choose here when to back up and whether to email the file.</p>
      <el-form label-position="top" :disabled="!state.has_key" @submit.prevent>
        <div class="pair even">
          <el-form-item label="Make a backup">
            <el-select v-model="form.schedule">
              <el-option label="Only when I ask" value="off"/>
              <el-option label="Every day" value="daily"/>
              <el-option label="Every Sunday" value="weekly"/>
            </el-select>
          </el-form-item>
          <el-form-item v-if="form.schedule !== 'off'" label="Time">
            <el-select v-model="form.hour">
              <el-option v-for="h in 24" :key="h" :label="`${String(h - 1).padStart(2, '0')}:00`" :value="h - 1"/>
            </el-select>
          </el-form-item>
        </div>
        <el-form-item>
          <el-switch v-model="form.email" :disabled="!state.mail_on && !form.email" active-text="Email the backup"/>
        </el-form-item>
        <p v-if="!state.mail_on">The file goes to the addresses under Email alerts. First turn on <router-link to="/emailAlerts">email alerts</router-link>.</p>
        <el-button type="primary" :disabled="!!busy" :loading="busy === 'save'" @click="save">Save</el-button>
      </el-form>
    </el-card>

    <el-card v-if="state.has_key">
      <h2>Backups on this server</h2>
      <p v-if="state.last_error" class="problem">{{ day(state.last_try) }}: {{ state.last_error }}</p>
      <p>{{ state.list.length ? 'The newest 14 are kept. Keep copies somewhere else too.' : 'There are none yet.' }}</p>
      <el-button :disabled="!!busy" :loading="busy === 'run'" @click="run">{{ form.email ? 'Back up now and email it' : 'Back up now' }}</el-button>
      <ul v-if="state.list.length" class="files" style="margin-top: 18px">
        <li v-for="b in state.list" :key="b.name">
          <span>{{ day(b.at) }}</span>
          <span class="size">{{ size(b.size) }}</span>
          <el-button size="small" @click="download(b.name)">Download</el-button>
        </li>
      </ul>
    </el-card>

    <el-card>
      <h2>Restore from another server</h2>
      <p>Use this on the new server. Uploading checks the file and changes nothing yet. <router-link to="/help">See all the steps</router-link></p>
      <template v-if="uploaded">
        <p>The backup is complete and the key fits. To replace the data on this server with it, run this on the server:</p>
        <code class="command">{{ COMMAND }}</code>
        <el-button @click="handleClipboard(COMMAND, $event)">Copy</el-button>
      </template>
      <el-form v-else label-position="top" @submit.prevent>
        <input class="file" type="file" accept=".sarvdesk" aria-label="Backup file" @change="file = $event.target.files[0]">
        <el-form-item label="Backup key">
          <el-input v-model="key" autocomplete="off"/>
        </el-form-item>
        <el-button :disabled="!file || !key.trim() || !!busy" :loading="busy === 'upload'" @click="upload">Upload and check</el-button>
      </el-form>
    </el-card>

    <el-dialog :model-value="!!newKey" title="Save your backup key" width="480" :close-on-click-modal="false" :close-on-press-escape="false" :show-close="false">
      <p class="lead" style="margin-bottom: 16px">This is the only time it is shown. Put it in a password manager or on paper, not in the mailbox that gets the backups.</p>
      <code class="key">{{ newKey }}</code>
      <el-button @click="handleClipboard(newKey, $event)">Copy</el-button>
      <el-button type="primary" @click="newKey = ''">I saved it</el-button>
    </el-dialog>
  </div>
</template>

<script setup>
  import { ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { backups, newBackupKey, runBackup, saveBackups, uploadBackup } from '@/api/server'
  import { askCode } from '@/utils/askCode'
  import { handleClipboard } from '@/utils/clipboard'
  import { saveFile } from '@/utils/saveFile'

  const COMMAND = 'cd /docker/sarvdesk && bash install-server.sh restore'
  const state = ref(null)
  const form = ref({})
  const busy = ref('')
  const newKey = ref('')
  const file = ref(null)
  const key = ref('')
  const uploaded = ref(false)

  const load = async keepForm => {
    const d = (await backups().catch(_ => null))?.data
    if (!d) return
    state.value = d
    if (!keepForm) form.value = { schedule: d.schedule, hour: d.hour, email: d.email }
  }
  load()

  const day = s => new Date(s * 1000).toLocaleString('en-CA', { dateStyle: 'medium', timeStyle: 'short' })
  const size = n => n < 1048576 ? `${Math.ceil(n / 1024)} KB` : `${(n / 1048576).toFixed(1)} MB`
  const during = async (name, call) => {
    busy.value = name
    const res = await call().catch(_ => null)
    busy.value = ''
    return res
  }

  const makeKey = async () => {
    const code = await askCode('Backup key', state.value.has_key
      ? 'Backups made so far still need the old key, so keep that one too. Enter the 6-digit code from your authenticator app to continue.'
      : 'Enter the 6-digit code from your authenticator app to continue.')
    const res = code && await newBackupKey(code).catch(_ => null)
    if (res) {
      newKey.value = res.data.key
      load(true)
    }
  }
  const save = async () => {
    if (await during('save', () => saveBackups(form.value))) {
      ElMessage.success('Saved')
      load()
    }
  }
  const run = async () => {
    const res = await during('run', () => runBackup(form.value.email))
    if (res) ElMessage.success(form.value.email ? 'Backup made and emailed' : 'Backup made')
    load(true)
  }
  const download = name => saveFile(`/backup/download?name=${encodeURIComponent(name)}`)
  const upload = async () => { uploaded.value = !!await during('upload', () => uploadBackup(file.value, key.value)) }
</script>

<style scoped lang="scss" src="./page.scss"></style>
