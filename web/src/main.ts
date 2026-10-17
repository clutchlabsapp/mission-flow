import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import { loadBranding } from './theme'
import 'bootstrap/dist/css/bootstrap.min.css'
import './theme.css'
import './styles.css'

// The look is settled before the first paint, so nothing flashes.
loadBranding().then(() => {
  createApp(App).use(router).mount('#app')
})
