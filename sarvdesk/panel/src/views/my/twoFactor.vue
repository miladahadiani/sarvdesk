<template>
  <el-card v-if="state" class="card">
    <h2>{{ T('TwoFactorSection') }}</h2>
    <p v-if="!state.enabled">{{ T('TwoFactorOff') }}</p>
    <template v-else>
      <p>{{ T('TwoFactorOn', { param: state.recovery_left }) }}</p>
      <el-button @click="renew">{{ T('NewRecoveryCodes') }}</el-button>
      <el-button @click="move">{{ T('NewPhone') }}</el-button>
    </template>
    <el-dialog :model-value="!!codes" :title="T('RecoveryTitle')" width="440" :close-on-click-modal="false" @close="codes = null">
      <recovery-codes v-if="codes" :codes="codes"/>
    </el-dialog>
  </el-card>
</template>

<script setup>
  import { ref } from 'vue'
  import RecoveryCodes from '@/components/recoveryCodes.vue'
  import { newRecoveryCodes, resetMine, status } from '@/api/two_factor'
  import { askCode } from '@/utils/askCode'
  import { useUserStore } from '@/store/user'
  import { T } from '@/utils/i18n'

  const state = ref(null)
  const codes = ref(null)
  const load = async () => { state.value = (await status().catch(_ => null))?.data }
  load()

  const renew = async () => {
    const code = await askCode(T('NewRecoveryCodes'), T('NewRecoveryCodesNote'))
    const res = code && await newRecoveryCodes(code).catch(_ => null)
    if (res) {
      codes.value = res.data.recovery_codes
      load()
    }
  }
  const move = async () => {
    const code = await askCode(T('NewPhone'), T('NewPhoneNote'))
    if (code && await resetMine(code).catch(_ => null)) {
      useUserStore().logout()
      window.location.reload()
    }
  }
</script>

<style scoped>
.card { margin-top: 20px; }
h2 { margin: 0; font-size: 16px; font-weight: 600; }
.el-button { margin: 0 8px 8px 0 !important; }
p { max-width: 60ch; margin: 8px 0 18px; color: var(--ink-2); line-height: 1.5; }
</style>
