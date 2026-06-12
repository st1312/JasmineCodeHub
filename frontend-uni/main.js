import { createSSRApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import { setupAuthInterceptor } from '@/utils/auth'

export function createApp() {
  const app = createSSRApp(App)
  const pinia = createPinia()
  app.use(pinia)

  // 设置路由拦截
  setupAuthInterceptor()

  return {
    app,
    pinia
  }
}
