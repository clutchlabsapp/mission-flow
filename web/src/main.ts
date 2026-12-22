import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import { desktop, handleLinks, loadDesktop } from './desktop'
import { loadBranding } from './theme'
import { watchScrollRegions } from './scrollRegions'
import 'bootstrap/dist/css/bootstrap.min.css'
import './theme.css'
import './styles.css'

// The look is settled before the first paint, so nothing flashes.
Promise.all([loadBranding(), loadDesktop()]).then(() => {
  if (desktop.on) handleLinks(router)
  createApp(App).use(router).mount('#app')
  watchScrollRegions()
})
