import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import { desktop, handleLinks, loadDesktop } from './desktop'
import { loadBranding } from './theme'
import { watchScrollRegions } from './scrollRegions'
import { applyLanguage, sync } from './i18n'
import 'bootstrap/dist/css/bootstrap.min.css'
import './theme.css'
import './styles.css'

// The page says which language it speaks before anything else loads, so a
// screen reader never reads the first words in the wrong accent.
applyLanguage()

// The look is settled before the first paint, so nothing flashes. The
// language is settled at the same time: it needs the server's answer for
// what this install offers, and the person's own choice with it.
Promise.all([loadBranding(), loadDesktop(), sync()]).then(() => {
  if (desktop.on) handleLinks(router)
  createApp(App).use(router).mount('#app')
  watchScrollRegions()
})
