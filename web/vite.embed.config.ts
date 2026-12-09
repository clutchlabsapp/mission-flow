import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
// @ts-expect-error — plain JS, as in vite.config.ts.
import { precompress } from './precompress-plugin.mjs'

// The script other sites load to embed a form: one file with Vue in it,
// and the stylesheet for the Mission Flow look beside it. It runs after the
// app's build, into dist/embed, so the server hands both out at
// /embed/form.js and /embed/form.css.
export default defineConfig({
  plugins: [vue(), precompress()],
  define: { 'process.env.NODE_ENV': JSON.stringify('production') },
  publicDir: false,
  build: {
    outDir: 'dist/embed',
    emptyOutDir: true,
    lib: {
      entry: 'src/embed/embed.ts',
      name: 'MissionFlowEmbed',
      formats: ['iife'],
      fileName: () => 'form.js',
      cssFileName: 'form',
    },
  },
})
