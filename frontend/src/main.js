import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import i18n, { initLocale } from './i18n'
import './assets/styles.css'
import './assets/soloGameTheme.css'
import { installAdminTheme } from './composables/useAdminTheme'

installAdminTheme(router)

async function bootstrap() {
  await initLocale()

  const app = createApp(App)

  app.use(router)
  app.use(i18n)

  app.mount('#app')
}

bootstrap()
