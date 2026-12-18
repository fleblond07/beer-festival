import { createApp, createSSRApp } from 'vue'
import './style.css'
import App from './App.vue'
import { makeRouter } from './router'
import { initialData, type InitialData } from './initialData'

const seed = document.getElementById('initial-data')
let data: InitialData = JSON.parse(seed?.textContent || '{}')
const router = makeRouter()
const app = seed && !data.missing ? createSSRApp(App) : createApp(App)
app.provide(initialData, () => data).use(router)
router.isReady().then(() => {
  app.mount('#app')
  seed?.remove()
  data = {}
})
