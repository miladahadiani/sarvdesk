import { createApp } from 'vue'
import 'element-plus/dist/index.css'
import App from './App.vue'
import ElementPlus from 'element-plus'
import { router } from '@/router'
import 'normalize.css/normalize.css'
import { pinia } from '@/store'
import { useAppStore } from '@/store/app'
import '@/permission'
import 'element-plus/theme-chalk/dark/css-vars.css'
import '@fontsource-variable/instrument-sans'
import '@fontsource-variable/vazirmatn'
import '@/styles/style.scss'
import * as ElementIcons from '@element-plus/icons'

const app = createApp(App)
app.use(pinia)
app.use(ElementPlus, { locale: useAppStore(pinia).setting.locale.value })
app.use(router)
for (let icon in ElementIcons){
  app.component("ElIcon" +icon ,ElementIcons[icon])
}
app.mount('#app')
