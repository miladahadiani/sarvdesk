import { defineStore, acceptHMRUpdate } from 'pinia'
import logo from '@/assets/logo.png'
import en from 'element-plus/es/locale/lang/en'
import fr from 'element-plus/es/locale/lang/fr'
import fa from 'element-plus/es/locale/lang/fa'
import { admin, app, server } from '@/api/config'

const langs = {
  'en': { name: 'English', value: en, region: 'en-CA' },
  'fr': { name: 'Français (Canada)', value: fr, region: 'fr-CA' },
  'fa': { name: 'فارسی', value: fa, region: 'fa', rtl: true },
}
// Browsers report regions such as en-CA; match those to the language they belong to.
const matchLang = code => Object.keys(langs).find(k => k === code)
  || Object.keys(langs).find(k => k === (code || '').split('-')[0]) || 'en'
const defaultLang = matchLang(localStorage.getItem('lang') || navigator.language)
document.documentElement.lang = langs[defaultLang].region
document.documentElement.dir = langs[defaultLang].rtl ? 'rtl' : 'ltr'
export const useAppStore = defineStore({
  id: 'App',
  state: () => ({
    setting: {
      title: 'Sarvdesk Admin',
      hello: '',
      sideIsCollapse: false,
      menuOpen: false,
      logo,
      langs: langs,
      lang: defaultLang,
      locale: langs[defaultLang],
      appConfig: {
        web_client: 1,
      },
      rustdeskConfig: {
        'id_server': '',
        'key': '',
        'relay_server': '',
        'api_server': '',
      },
    },
  }),

  actions: {
    sideCollapse () {
      if (matchMedia('(max-width: 820px)').matches) {
        this.setting.menuOpen = !this.setting.menuOpen
      } else {
        this.setting.sideIsCollapse = !this.setting.sideIsCollapse
      }
    },
    changeLang (lang) {
      localStorage.setItem('lang', lang)
      // Dates, tables and the direction of the page are all set up again.
      location.reload()
    },
    loadConfig () {
      this.getAppConfig()
      this.getAdminConfig()
      this.loadRustdeskConfig()
    },
    getAppConfig () {
      console.log('getAppConfig')
      return app().then(res => {
        this.setting.appConfig = res.data
      })
    },
    getAdminConfig () {
      console.log('getAdminConfig')
      return admin().then(res => {
        this.replaceAdminTitle(res.data.title)
        this.setting.hello = res.data.hello
      })
    },
    replaceAdminTitle (newTitle) {
      document.title = document.title.replace(`- ${this.setting.title}`, `- ${newTitle}`)
      this.setting.title = newTitle
    },
    async loadRustdeskConfig () {
      console.log('loadRustdeskConfig')
      const res = await server().catch(_ => false)
      if (res) {
        this.setting.rustdeskConfig = res.data
        const prefix = 'wc-'
        localStorage.setItem(`${prefix}custom-rendezvous-server`, res.data.id_server)
        localStorage.setItem(`${prefix}key`, res.data.key)
        localStorage.setItem(`${prefix}api-server`, res.data.api_server)
      }

    },
  },
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useAppStore, import.meta.hot))
}
