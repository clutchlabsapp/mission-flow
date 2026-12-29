import { createApp, watchEffect } from 'vue'
import App from './App.vue'
import { router } from './router'
import { desktop, handleLinks, loadDesktop } from './desktop'
import { branding, loadBranding } from './theme'
import { watchScrollRegions } from './scrollRegions'
import { composeTitle, nameForPath, pageName } from './pageTitle'
import { applyLanguage, offer } from './i18n'
import 'bootstrap/dist/css/bootstrap.min.css'
import './theme.css'
import './styles.css'

// The look and the language are settled before the first paint, so nothing
// flashes. Which languages there are comes with the look.
const look = loadBranding().then(() => {
  offer(branding.languages)
  return applyLanguage()
})
Promise.all([look, loadDesktop()]).then(() => {
  if (desktop.on) handleLinks(router)
  // Each page starts with its Setup name, or none; a record page then names
  // its record once it has loaded.
  router.afterEach((to) => { pageName.value = nameForPath(to.path) })
  watchEffect(() => { document.title = composeTitle(pageName.value, branding.appName) })
  createApp(App).use(router).mount('#app')
  watchScrollRegions()
})
