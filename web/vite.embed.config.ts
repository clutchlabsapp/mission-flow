import { defineConfig } from 'vite'
import { fileURLToPath } from 'node:url'
import vue from '@vitejs/plugin-vue'
import * as es from './src/i18n/es.ts'
import * as fr from './src/i18n/fr.ts'
import * as zh from './src/i18n/zh.ts'
import { server } from './src/i18n/server.ts'
// @ts-expect-error — plain JS, as in vite.config.ts.
import { precompress } from './precompress-plugin.mjs'

// The script other sites load to embed a form: one file with Vue in it,
// and the stylesheet for the MissionFlow look beside it. It runs after the
// app's build, into dist/embed, so the server hands both out at
// /embed/form.js and /embed/form.css.
const here = (path: string) => fileURLToPath(new URL(path, import.meta.url))

/** The other languages' words, as files beside the script. */
const words = {
  name: 'mission-flow-embed-words',
  async generateBundle(this: { emitFile: (file: { type: 'asset'; fileName: string; source: string }) => void }) {
    for (const [name, list] of Object.entries({ es: es.words, fr: fr.words, zh: zh.words, server })) {
      this.emitFile({ type: 'asset', fileName: `words/${name}.json`, source: JSON.stringify(list) })
    }
  },
}

export default defineConfig({
  plugins: [vue(), words, precompress()],
  resolve: { alias: [{ find: /^\.\/i18n\/catalogs\.ts$/, replacement: here('src/embed/catalogs.ts') }] },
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
