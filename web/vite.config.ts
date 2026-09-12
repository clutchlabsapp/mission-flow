import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
// @ts-expect-error — a plain-JS plugin, so the build can import the specs too.
import { vegaSpecs } from './vega-specs-plugin.mjs'

export default defineConfig({
  plugins: [vue(), vegaSpecs()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: false,
      },
    },
  },
})
