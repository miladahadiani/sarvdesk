<template>
  <div class="login-container">
    <header>
      <span>{{ T('Brand') }}</span>
      <nav :aria-label="T('ChangeLang')">
        <button v-for="(v, k) in appStore.setting.langs" :key="k" type="button" :lang="k" :aria-current="k === appStore.setting.lang" @click="appStore.changeLang(k)">{{ v.name }}</button>
      </nav>
    </header>
    <main>
      <div class="scene" aria-hidden="true">
        <i/><i/><i/>
        <tree :level="level"/>
      </div>
      <div class="login-card">
        <div class="bar">{{ L('Admin panel') }}<span v-if="ready">{{ L('Server is ready') }}</span></div>
        <div v-if="pending" class="inside">
          <two-factor :key="pending.challenge" :pending="pending" :platform="platform" @done="finish" @restart="restart"/>
        </div>
        <div v-else class="inside">
          <h1>{{ T('SignInTitle') }}</h1>

      <el-form v-if="!disablePwd" label-position="top" class="login-form">
        <el-form-item :label="T('Username')">
          <el-input v-model="form.username" type="username" class="login-input"></el-input>
        </el-form-item>

        <el-form-item :label="T('Password')">
          <el-input v-model="form.password" type="password" @keyup.enter.native="login" show-password
                    class="login-input"></el-input>
        </el-form-item>
        <el-form-item :label="T('Captcha')" v-if="captchaCode">
          <el-input v-model="form.captcha" @keyup.enter.native="login"  class="login-input captcha-input">
            <template #append>
              <img :src="captchaCode.b64" @click="loadCaptcha" class="captcha" alt="captcha"/>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item>
          <el-button @click="login" type="primary" class="login-button">{{ T('Login') }}</el-button>
          <el-button v-if="allowRegister" @click="register" class="login-button">{{ T('Register') }}</el-button>
        </el-form-item>
      </el-form>

      <div class="divider" v-if="options.length > 0 && !disablePwd">
        <span>{{ T('or login in with') }}</span>
      </div>

      <div class="oidc-options">
        <div v-for="(option, index) in options" :key="index" class="oidc-option">
          <el-button @click="handleOIDCLogin(option.name)" class="oidc-btn">
            <img :src="getProviderImage(option.name)" alt="provider" class="oidc-icon"/>
            <span>{{ T(option.name) }}</span>
          </el-button>
        </div>
      </div>
        </div>
      </div>
    </main>
    <site-footer class="login-footer"/>
  </div>
</template>

<script setup>
  import { computed, reactive, onMounted, ref } from 'vue'
  import { useAppStore } from '@/store/app'
  import { useUserStore } from '@/store/user'
  import { ElMessage } from 'element-plus'
  import { L, T } from '@/utils/i18n'
  import SiteFooter from '@/components/siteFooter.vue'
  import Tree from '@/components/brand/tree.vue'
  import TwoFactor from '@/views/login/twoFactor.vue'
  import { useRoute, useRouter } from 'vue-router'
  import { loginOptions, captcha } from '@/api/login'
  import { getCode, removeCode } from '@/utils/auth'

  const oauthInfo = ref({})
  const appStore = useAppStore()
  const userStore = useUserStore()
  const route = useRoute()
  const router = useRouter()
  const options = reactive([]) // 存储 OIDC 登录选项

  let platform = window.navigator.platform
  if (navigator.platform.indexOf('Mac') === 0) {
    platform = 'mac'
  } else if (navigator.platform.indexOf('Win') === 0) {
    platform = 'windows'
  } else if (navigator.platform.indexOf('Linux armv') === 0) {
    platform = 'android'
  } else if (navigator.platform.indexOf('Linux') === 0) {
    platform = 'linux'
  }
  const userAgent = navigator.userAgent
  let browser = 'Unknown Browser'
  if (/chrome|crios/i.test(userAgent)) browser = 'Chrome'
  else if (/firefox|fxios/i.test(userAgent)) browser = 'Firefox'
  else if (/safari/i.test(userAgent) && !/chrome/i.test(userAgent)) browser = 'Safari'
  else if (/edg/i.test(userAgent)) browser = 'Edge'

  const form = reactive({
    username: '',
    password: '',
    platform: platform,
    captcha: '',
    captcha_id: ''
  })

  const captchaCode = ref('')
  const redirect = route.query?.redirect
  const login = async () => {
    const res = await userStore.login(form).catch(e => e)
    if (!res.code) {
      if (res.two_factor) {
        pending.value = res
        return
      }
      finish()
      return
    }
    if (res.code === 110) {
      // need captcha
      loadCaptcha()
    }
  }

  const pending = ref(null)
  const level = computed(() => pending.value ? 3 : (form.username ? 1 : 0) + (form.password ? 1 : 0))
  const finish = (user) => {
    if (user) userStore.finishLogin(user)
    ElMessage.success(T('LoginSuccess'))
    router.push({ path: redirect || '/', replace: true })
  }
  const restart = () => {
    pending.value = null
    form.password = ''
  }

  const loadCaptcha = async () => {
    const captchaRes = await captcha().catch(_ => false)
    console.log(captchaRes)
    captchaCode.value = captchaRes.data.captcha
    form.captcha_id = captchaRes.data.captcha.id
  }

  const handleOIDCLogin = (provider) => {
    userStore.oidc(provider, platform, browser)
  }

  import googleImage from '@/assets/google.png'
  import githubImage from '@/assets/github.png'
  import oidcImage from '@/assets/oidc.png'
  import webauthImage from '@/assets/webauth.png'
  import defaultImage from '@/assets/oidc.png'

  const providerImageMap = {
    google: googleImage,
    github: githubImage,
    oidc: oidcImage,
    // WebAuth: webauthImage,
    default: defaultImage,
  }

  const getProviderImage = (provider) => {
    return providerImageMap[provider.toLowerCase()] || providerImageMap.default
  }

  const allowRegister = ref(false)
  const disablePwd = ref(false)
  const ready = ref(false) // the server answered
  const loadLoginOptions = async () => {
    try {
      const res = await loginOptions().catch(_ => false)
      if (!res || !res.data) return console.error('No valid response received')
      ready.value = true
      res.data.ops.map(option => (options.push({ name: option }))) // 创建新的对象数组
      if (res.data.auto_oidc) {
        // 如果有自动OIDC登录选项，直接调用第一个
        handleOIDCLogin(res.data.ops[0])
      }
      disablePwd.value = res.data.disable_pwd
      allowRegister.value = res.data.register
      if (res.data.need_captcha) {
        loadCaptcha()
      }
    } catch (error) {
      console.error('Error loading login options:', error.message)
    }
  }

  onMounted(async () => {
    const code = getCode()
    if (code) {
      // 如果code存在，进行query获取user info
      const res = await userStore.query(code)
      if (res) {
        // 删除code，确保跳转之前对code进行清楚
        removeCode()
        ElMessage.success(T('LoginSuccess'))
        router.push({ path: redirect || '/', replace: true })
      }
    } else {
      // 如果code不存在, 现实登陆页面
      loadLoginOptions() // 组件挂载后调用登录选项加载函数
    }
  })

  const register = () => {
    router.push('/register')
  }
</script>

<style scoped lang="scss">
/* The same night green, signal and lamps as the download page. */
.login-container {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  overflow-x: clip;
  background: #0d2b26;
  color: #eaf6f1;
}

header, main, .login-footer { width: 100%; max-width: 1240px; box-sizing: border-box; margin-inline: auto; padding-inline: 32px; }

header {
  position: relative;
  z-index: 2;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 24px;
  padding-block: 26px 0;

  > span { font-size: 22px; font-weight: 700; }
  nav { display: flex; gap: 4px; margin-inline-end: -12px; }
  button { min-height: 40px; padding: 4px 12px; border: 0; border-radius: 10px; background: none; color: #a9e6cf; font: inherit; font-size: 15px; cursor: pointer; }
  button:hover { background: #12382f; color: #fff; }
  button[aria-current=true] { color: #fff; font-weight: 600; }
}
header button:focus-visible { outline: 3px solid #ffd27a; outline-offset: 1px; }

main { flex: 1; display: flex; align-items: center; justify-content: center; padding-block: 28px; }

.scene {
  position: relative;
  flex: none;
  width: 310px;
  height: min(640px, calc(100vh - 190px));
  min-height: 440px;
  margin-inline-end: -46px;
  direction: ltr;

  .tree { position: relative; margin-inline: auto; --tree-off: #0d2b26; --tree-on: #2fb58d; }

  i { position: absolute; left: 50%; top: 17%; border: 1.5px solid #a9e6cf; border-radius: 50%; translate: -50% -50%; animation: ring 7s cubic-bezier(.2, .6, .3, 1) infinite; }
  i:nth-child(1) { width: 520px; height: 520px; opacity: .34; }
  i:nth-child(2) { width: 880px; height: 880px; opacity: .2; animation-delay: .35s; }
  i:nth-child(3) { width: 1280px; height: 1280px; opacity: .12; animation-delay: .7s; }
}
@keyframes ring { 0%, 50% { scale: .86; } 100% { scale: 1.06; } }

.login-card {
  position: relative;
  z-index: 1;
  width: min(430px, 100%);
  overflow: hidden;
  border-radius: 20px;
  background: var(--surface);
  color: var(--ink);
  box-shadow: 0 30px 70px rgba(2, 15, 12, .6);
}
.bar { display: flex; justify-content: space-between; gap: 16px; padding: 12px 34px; background: var(--action-soft); font-weight: 600; }
.bar span { color: var(--action); font-weight: 500; }
.bar span::before { content: ""; display: inline-block; width: 9px; height: 9px; margin-inline-end: 8px; border-radius: 50%; background: #1f9d79; }
.inside { padding: 32px 34px 34px; }

h1 { margin: 0 0 26px; font-size: 29px; font-weight: 700; letter-spacing: -.02em; line-height: 1.3; }
:lang(fa) h1 { letter-spacing: 0; }

.login-input {
  width: 100%;
  --el-input-height: 46px;
  .captcha { cursor: pointer; width: 150px; }
}

.captcha-input :deep(.el-input-group__append) { padding: 0; overflow: hidden; }

.login-form :deep(.el-form-item:last-child) { margin-bottom: 0; }
.login-button, .inside :deep(.go) { width: 100%; height: 50px; border-radius: 14px; font-size: 16px; font-weight: 600; }
.login-button { margin: 8px 0 0 !important; }

.divider { margin: 24px 0 12px; color: var(--ink-2); }

.oidc-options { display: grid; gap: 10px; }
.oidc-btn { width: 100%; height: 44px; }
.oidc-icon { width: 20px; height: 20px; margin-inline-end: 10px; }

.login-footer { --ink-2: #a8c9be; position: relative; z-index: 1; padding-block: 0 26px; }

@media (max-width: 820px) {
  header, main, .login-footer { padding-inline: 20px; }
  main { flex-direction: column; justify-content: flex-start; padding-block: 12px 32px; }
  .scene { width: 100%; height: 230px; min-height: 0; margin: 0 0 -56px; }
  .bar { padding-inline: 24px; }
  .inside { padding: 26px 24px 28px; }
}
@media (prefers-reduced-motion: reduce) { .scene i { animation: none; } }
</style>
