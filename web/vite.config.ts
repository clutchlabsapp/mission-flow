import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
// @ts-expect-error — a plain-JS plugin, so the build can import the specs too.
import { vegaSpecs } from './vega-specs-plugin.mjs'
// @ts-expect-error — plain JS, for the same reason.
import { precompress } from './precompress-plugin.mjs'

export default defineConfig({
  plugins: [vue(), vegaSpecs(), precompress()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: false,
      },
      // The server's release number, which the navigation shows.
      '/health': 'http://localhost:8080',
    },
  },
})
