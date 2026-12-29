<template>
  <div v-if="state" class="stack">
    <el-card>
      <h2>{{ L('Link for customers') }}</h2>
      <p>{{ L('This page always offers the newest Support app, in English and Persian. The link never changes, so you can put it on your website or in a message.') }}</p>
      <code class="command">{{ link }}</code>
      <el-button type="primary" @click="handleClipboard(link, $event)">{{ L('Copy the link') }}</el-button>
      <el-button tag="a" :href="link" target="_blank" rel="noopener">{{ L('Open it') }}</el-button>
    </el-card>

    <el-card>
      <h2>{{ L('Current apps') }}</h2>
      <p>{{ L('Only the Support app is public. The others can be downloaded here after signing in.') }}</p>
      <p v-if="!state.list.length">{{ L('Nothing has been uploaded yet.') }}</p>
      <ul v-else class="files">
        <li v-for="a in state.list" :key="a.edition">
          <span>{{ L('{0}, version {1}', [NAMES[a.edition], a.version]) }}</span>
          <span class="size">{{ L('{0} MB, uploaded {1}, downloads: {2}', [Math.round(a.size / 1e6), day(a.at), a.downloads]) }}</span>
          <span>
            <el-button size="small" @click="saveFile(`/apps/file?edition=${a.edition}`)">{{ L('Download') }}</el-button>
            <el-button v-if="state.can_change" size="small" @click="remove(a)">{{ L('Remove') }}</el-button>
          </span>
        </li>
      </ul>
    </el-card>

    <el-card v-if="state.can_change">
      <h2>{{ L('Upload a new version') }}</h2>
      <p>{{ L('Choose the .exe file, or the .zip file from GitHub with the app in it. It replaces the current version right away. Computers that already have the app keep their version until someone downloads it again.') }}</p>
      <el-form label-position="top" @submit.prevent>
        <input :key="round" class="file" type="file" accept=".exe,.zip" :aria-label="L('App file')" @change="pick">
        <div class="pair even">
          <el-form-item :label="L('App')">
            <el-select v-model="form.edition">
              <el-option v-for="(n, k) in NAMES" :key="k" :label="n" :value="k"/>
            </el-select>
          </el-form-item>
          <el-form-item :label="L('Version')">
            <el-input v-model="form.version" placeholder="1.5.5"/>
          </el-form-item>
        </div>
        <el-button type="primary" :disabled="!form.file || !form.version || busy" :loading="busy" @click="upload">{{ busy ? L('Uploading {0}%', [percent]) : L('Upload') }}</el-button>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
  import { ref } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { apps, removeApp, uploadApp } from '@/api/server'
  import { askCode } from '@/utils/askCode'
  import { handleClipboard } from '@/utils/clipboard'
  import { saveFile } from '@/utils/saveFile'
  import { L, showDate } from '@/utils/i18n'

  const NAMES = { support: 'Sarvdesk Support', unattended: 'Sarvdesk Unattended', technician: 'Sarvdesk Technician' }
  const link = `${location.origin}/download`
  const state = ref(null)
  const empty = () => ({ edition: 'support', version: '', file: null })
  const form = ref(empty())
  const busy = ref(false)
  const percent = ref(0)
  const round = ref(0)

  const load = async () => { state.value = (await apps().catch(_ => null))?.data }
  load()

  const day = s => showDate(s)
  const pick = e => {
    const file = e.target.files[0]
    form.value.file = file
    if (!file) return
    form.value.version = file.name.match(/\d+(\.\d+)+/)?.[0] || form.value.version
    form.value.edition = /technician/i.test(file.name) ? 'technician' : /unattended/i.test(file.name) ? 'unattended' : 'support'
  }
  const upload = async () => {
    const { edition, version, file } = form.value
    const code = await askCode(L('Publish {0}', [`${NAMES[edition]} ${version}`]), L('Everyone who downloads the app from now on runs this file: {0}. Enter the 6-digit code from your authenticator app to continue.', [file.name]))
    if (!code) return
    busy.value = true
    percent.value = 0
    const res = await uploadApp({ ...form.value, code }, e => { percent.value = Math.round((e.progress || 0) * 100) }).catch(_ => null)
    busy.value = false
    if (!res) return
    ElMessage.success(L('{0} is published', [`${NAMES[edition]} ${version}`]))
    form.value = empty()
    round.value++
    load()
  }
  const remove = async a => {
    const yes = await ElMessageBox.confirm(L('{0} can no longer be downloaded. Installed apps keep working.', [NAMES[a.edition]]), L('Remove this app?'), { confirmButtonText: L('Remove'), cancelButtonText: L('Cancel') }).catch(_ => null)
    if (yes && await removeApp(a.edition).catch(_ => null)) load()
  }
</script>

<style scoped lang="scss" src="./page.scss"></style>
