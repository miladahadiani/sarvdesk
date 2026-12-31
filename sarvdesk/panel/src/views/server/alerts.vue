<template>
  <div class="stack">
    <p class="lead">{{ L('Get an email when something needs a person, such as a sign-in from a new address, a blocked address, a new admin or a failed backup.') }}</p>
    <el-card v-if="form">
      <el-form label-position="top" @submit.prevent>
        <div class="pair">
          <el-form-item :label="L('Mail server (SMTP)')">
            <el-input v-model="form.host" placeholder="smtp.example.com" autocomplete="off" name="smtp-host"/>
          </el-form-item>
          <el-form-item :label="L('Encryption')">
            <el-select v-model="form.security" @change="v => form.port = PORTS[v]">
              <el-option :label="L('STARTTLS (usual)')" value="starttls"/>
              <el-option label="TLS" value="tls"/>
              <el-option :label="L('None, without a password')" value="none"/>
            </el-select>
          </el-form-item>
          <el-form-item :label="L('Port')">
            <el-input v-model.number="form.port" inputmode="numeric"/>
          </el-form-item>
        </div>
        <div class="pair even">
          <el-form-item :label="L('Username')">
            <el-input v-model="form.username" autocomplete="off" name="smtp-user"/>
          </el-form-item>
          <el-form-item :label="L('Password or app password')">
            <el-input v-model="form.password" type="password" autocomplete="new-password" :placeholder="saved ? L('Saved. Leave empty to keep it.') : ''"/>
          </el-form-item>
          <el-form-item :label="L('Send from')">
            <el-input v-model="form.from" placeholder="alerts@example.com"/>
          </el-form-item>
          <el-form-item :label="L('Send alerts to')">
            <el-input v-model="form.to" placeholder="you@example.com, colleague@example.com"/>
          </el-form-item>
        </div>
        <el-form-item>
          <el-switch v-model="form.enabled" :active-text="L('Send alerts')"/>
        </el-form-item>
        <el-button type="primary" :loading="busy === 'save'" :disabled="!!busy" @click="save">{{ L('Save') }}</el-button>
        <el-button :loading="busy === 'test'" :disabled="!!busy" @click="test">{{ L('Send a test') }}</el-button>
      </el-form>
    </el-card>
    <p class="foot">{{ L('Repeated alerts about the same thing are sent once every 15 minutes.') }} <router-link :to="{ name: 'Help', query: { topic: 'alerts' } }">{{ L('Help with mail settings') }}</router-link></p>
  </div>
</template>

<script setup>
  import { ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { alerts, saveAlerts, testAlerts } from '@/api/server'
  import { L } from '@/utils/i18n'

  const PORTS = { starttls: 587, tls: 465, none: 25 }
  const form = ref(null)
  const saved = ref(false)
  const busy = ref('')

  const load = async () => {
    const d = (await alerts().catch(_ => null))?.data
    if (!d) return
    saved.value = d.has_password
    form.value = { ...d, password: '', security: d.security || 'starttls', port: d.port || 587 }
  }
  load()

  const run = async (name, call, message) => {
    busy.value = name
    const res = await call({ ...form.value, port: Number(form.value.port) || 0 }).catch(_ => null)
    busy.value = ''
    if (res) ElMessage.success(message)
    return res
  }
  const save = async () => { if (await run('save', saveAlerts, L('Saved'))) load() }
  const test = () => run('test', testAlerts, L('Test sent to {0}', [form.value.to]))
</script>

<style scoped lang="scss" src="./page.scss"></style>
