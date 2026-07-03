import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import App from './App.vue'
import router from './router'
import i18n from './i18n'
import './styles/variables.css'

// Restore theme from localStorage
const savedTheme = localStorage.getItem('theme')
if (savedTheme === 'light-cyan') {
  document.body.classList.add('theme-light-cyan')
}

// Restore language from localStorage
const savedLocale = localStorage.getItem('locale')
if (savedLocale === 'en' || savedLocale === 'zh') {
  // Will be picked up by i18n init
}

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(ElementPlus)
app.use(i18n)
app.mount('#app')
