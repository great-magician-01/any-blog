import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import { useAuthStore } from './stores/auth'
import './styles/main.css'
import './styles/components.css'
import './styles/layout.css'
import './styles/pages.css'

const pinia = createPinia()
const app = createApp(App)
app.use(pinia).use(router)

const auth = useAuthStore(pinia)
window.addEventListener('auth:unauthorized', () => {
  auth.user = null
  const current = router.currentRoute.value
  if (current.name !== 'login' && window.location.pathname !== '/login' && !current.meta.public) {
    router.replace({ name: 'login', query: { redirect: current.fullPath } })
  }
})

app.mount('#app')
