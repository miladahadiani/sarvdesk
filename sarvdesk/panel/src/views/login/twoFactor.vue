<template>
  <form v-if="!codes" @submit.prevent="submit">
    <template v-if="setup">
      <h1>{{ T('TwoFactorSetupTitle') }}</h1>
      <p>{{ T('TwoFactorSetupNote') }}</p>
      <img v-if="qr" class="qr" :src="qr" :alt="T('TwoFactorQr')" width="184" height="184"/>
      <details>
        <summary>{{ T('TwoFactorNoCamera') }}</summary>
        <code>{{ pending.secret.match(/.{1,4}/g).join(' ') }}</code>
      </details>
    </template>
    <template v-else>
      <h1>{{ T('TwoFactorTitle') }}</h1>
      <p>{{ T(recovery ? 'TwoFactorRecoveryNote' : 'TwoFactorNote') }}</p>
    </template>
    <label for="code">{{ T(recovery ? 'RecoveryCode' : 'SixDigitCode') }}</label>
    <el-input id="code" ref="input" v-model="code" size="large" :maxlength="recovery ? 24 : 6"
              :inputmode="recovery ? 'text' : 'numeric'" autocomplete="one-time-code"/>
    <el-button type="primary" native-type="submit" :loading="busy" :disabled="!ready" class="go">{{ T('Login') }}</el-button>
    <div class="other">
      <el-button v-if="!setup" link type="primary" @click="swap">{{ T(recovery ? 'UseAppCode' : 'UseRecoveryCode') }}</el-button>
      <el-button link @click="emit('restart')">{{ T('StartAgain') }}</el-button>
    </div>
  </form>
  <div v-else>
    <h1>{{ T('RecoveryTitle') }}</h1>
    <recovery-codes :codes="codes"/>
    <el-checkbox v-model="saved" class="saved">{{ T('RecoverySaved') }}</el-checkbox>
    <el-button type="primary" class="go" :disabled="!saved" @click="emit('done', user)">{{ T('Continue') }}</el-button>
  </div>
</template>

<script setup>
  import { computed, nextTick, onMounted, ref } from 'vue'
  import QRCode from 'qrcode'
  import RecoveryCodes from '@/components/recoveryCodes.vue'
  import { finishSignIn } from '@/api/two_factor'
  import { T } from '@/utils/i18n'

  const props = defineProps({ pending: { type: Object, required: true }, platform: String })
  const emit = defineEmits(['done', 'restart'])
  const setup = props.pending.two_factor === 'setup'
  const qr = ref('')
  const code = ref('')
  const recovery = ref(false)
  const busy = ref(false)
  const codes = ref(null)
  const saved = ref(false)
  const input = ref()
  let user

  const clean = computed(() => code.value.replace(/\s/g, ''))
  const ready = computed(() => recovery.value ? clean.value.length >= 16 : /^\d{6}$/.test(clean.value))

  const focus = () => nextTick(() => input.value?.focus())
  const swap = () => { recovery.value = !recovery.value; code.value = ''; focus() }

  const submit = async () => {
    if (busy.value || !ready.value) return
    busy.value = true
    const res = await finishSignIn({ challenge: props.pending.challenge, code: clean.value, platform: props.platform }).catch(e => e)
    busy.value = false
    if (res.code !== 0) {
      code.value = ''
      if (res.code === 121) emit('restart')
      else focus()
      return
    }
    user = res.data
    if (user.recovery_codes) codes.value = user.recovery_codes
    else emit('done', user)
  }

  onMounted(async () => {
    focus()
    if (setup) qr.value = await QRCode.toDataURL(props.pending.url, { margin: 2, width: 368, color: { dark: '#10211e' } })
  })
</script>

<style scoped lang="scss">
h1 { margin: 0 0 12px; font-size: 32px; font-weight: 620; letter-spacing: -.03em; line-height: 1.15; }
p { margin: 0 0 24px; color: var(--ink-2); line-height: 1.5; }
.qr { display: block; margin-bottom: 14px; border-radius: 12px; border: 1px solid var(--line); background: #fff; }
details { margin-bottom: 24px; color: var(--ink-2); }
summary { cursor: pointer; }
code { display: block; margin-top: 8px; font: inherit; color: var(--ink); overflow-wrap: anywhere; }
label { display: block; margin-bottom: 8px; }
.go { width: 100%; height: 44px; margin: 20px 0 0 !important; font-size: 15px; }
.other { display: flex; justify-content: space-between; margin-top: 16px; }
.saved { margin-top: 20px; }
</style>
