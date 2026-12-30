<template>
  <div class="login-container">
    <div class="login-tree"><tree/></div>
    <div v-if="pending" class="login-card">
      <two-factor :key="pending.challenge" :pending="pending" :platform="platform" @done="finish" @restart="restart"/>
    </div>
    <div v-else class="login-card">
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
    <site-footer class="login-footer"/>
  </div>
</template>

<script setup>
  import { reactive, onMounted, ref } from 'vue'
  import { useUserStore } from '@/store/user'
  import { ElMessage } from 'element-plus'
  import { T } from '@/utils/i18n'
  import SiteFooter from '@/components/siteFooter.vue'
  import Tree from '@/components/brand/tree.vue'
  import TwoFactor from '@/views/login/twoFactor.vue'
  import { useRoute, useRouter } from 'vue-router'
  import { loginOptions, captcha } from '@/api/login'
  import { getCode, removeCode } from '@/utils/auth'

  const oauthInfo = ref({})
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
  const loadLoginOptions = async () => {
    try {
      const res = await loginOptions().catch(_ => false)
      if (!res || !res.data) return console.error('No valid response received')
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
.login-container {
  display: grid;
  grid-template-columns: 5fr 7fr;
  grid-template-rows: 1fr auto;
  min-height: 100vh;
  background: var(--surface);
}

/* Beside the form only, so that the green side keeps its full height. */
.login-footer { grid-column: 2; margin-left: clamp(24px, 9vw, 140px); padding: 24px 24px 28px 0; }

.login-tree {
  grid-row: 1 / -1;
  display: grid;
  place-items: center;
  overflow: hidden;
  background: var(--cypress);

  .tree { height: min(62vh, 560px); }
}

.login-card {
  align-self: center;
  width: min(340px, calc(100vw - 48px));
  margin-left: clamp(24px, 9vw, 140px);
}

h1 { margin: 0 0 32px; font-size: 32px; font-weight: 620; letter-spacing: -.03em; line-height: 1.15; }

.login-input {
  width: 100%;
  --el-input-height: 44px;
  .captcha { cursor: pointer; width: 150px; }
}

.captcha-input :deep(.el-input-group__append) { padding: 0; overflow: hidden; }

.login-button { width: 100%; height: 44px; margin: 8px 0 0 !important; font-size: 15px; }

.divider { margin: 24px 0 12px; color: var(--ink-2); }

.oidc-options { display: grid; gap: 10px; }
.oidc-btn { width: 100%; height: 44px; }
.oidc-icon { width: 20px; height: 20px; margin-right: 10px; }

@media (max-width: 760px) {
  .login-container { grid-template-columns: 1fr; grid-template-rows: 34vh 1fr auto; }
  .login-tree { grid-row: 1; }
  .login-footer { grid-column: 1; margin: 0; padding: 0 24px 24px; justify-content: center; }
  .login-tree .tree { height: 24vh; }
  .login-card { align-self: start; margin: 40px auto; }
}
</style>
