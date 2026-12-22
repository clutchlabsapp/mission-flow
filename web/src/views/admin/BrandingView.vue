<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { svgToPng } from '../../svgIcon'
import { applyBranding, branding, iconUrl, logoUrl, previewTheme } from '../../theme'
import type { Branding, Palette, ThemeMode } from '../../types'

const draft = reactive<{ appName: string; defaultMode: ThemeMode; light: Palette; dark: Palette }>({
  appName: branding.appName,
  defaultMode: branding.defaultMode,
  light: { ...branding.light },
  dark: { ...branding.dark },
})

const error = ref('')
const saved = ref(false)
const busy = ref(false)
const logoInput = ref<HTMLInputElement | null>(null)
/// What was stored when the screen opened, so leaving without saving undoes
/// the live preview.
const original = JSON.parse(JSON.stringify({ light: branding.light, dark: branding.dark }))

/** A few starting points, so nobody has to invent a palette from nothing. */
const presets: { name: string; light: Palette; dark: Palette }[] = [
  { name: 'Evergreen', light: { accent: '#1b7f6b', sidebar: '#08312a' }, dark: { accent: '#3dbb9e', sidebar: '#101c1a' } },
  { name: 'Harbour', light: { accent: '#1f6feb', sidebar: '#0f2440' }, dark: { accent: '#5b9bff', sidebar: '#121a27' } },
  { name: 'Plum', light: { accent: '#7d3c98', sidebar: '#2c1533' }, dark: { accent: '#c07fdc', sidebar: '#1d1222' } },
  { name: 'Clay', light: { accent: '#b4531f', sidebar: '#3a2015' }, dark: { accent: '#e8874a', sidebar: '#241612' } },
  { name: 'Slate', light: { accent: '#41576b', sidebar: '#1f2a36' }, dark: { accent: '#8fb0cc', sidebar: '#171d25' } },
]

function preview() {
  saved.value = false
  previewTheme({ ...draft.light }, { ...draft.dark })
}

function usePreset(preset: { light: Palette; dark: Palette }) {
  Object.assign(draft.light, preset.light)
  Object.assign(draft.dark, preset.dark)
  preview()
}

async function save() {
  error.value = ''
  busy.value = true
  try {
    const next = await api.put<Branding>('/admin/branding', {
      appName: draft.appName,
      defaultMode: draft.defaultMode,
      light: draft.light,
      dark: draft.dark,
    })
    applyBranding(next)
    Object.assign(original, { light: next.light, dark: next.dark })
    saved.value = true
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

function revert() {
  Object.assign(draft, {
    appName: branding.appName,
    defaultMode: branding.defaultMode,
    light: { ...original.light },
    dark: { ...original.dark },
  })
  previewTheme(original.light, original.dark)
  saved.value = false
}

async function uploadLogo(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  error.value = ''
  busy.value = true
  try {
    const body = new FormData()
    body.append('file', file)
    if (file.type === 'image/svg+xml' || /\.svg$/i.test(file.name)) body.append('icon', await svgToPng(file), 'icon.png')
    const res = await fetch('/api/admin/branding/logo', { method: 'POST', credentials: 'include', body })
    const payload = await res.json()
    if (!res.ok) throw new Error(payload?.reason ?? res.statusText)
    applyBranding(payload as Branding)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
    if (logoInput.value) logoInput.value.value = ''
  }
}

async function removeLogo() {
  error.value = ''
  try {
    applyBranding(await api.del<Branding>('/admin/branding/logo'))
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(preview)
// Colours previewed but never saved should not follow the admin around.
onBeforeUnmount(() => previewTheme(original.light, original.dark))
</script>

<template>
  <div class="page-header">
    <div>
      <h1>Branding</h1>
      <div class="sub">The name, logo and colours everyone sees.</div>
    </div>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="revert">Revert</button>
      <button class="btn btn-primary" :disabled="busy" @click="save">Save</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="saved" class="alert alert-primary">Saved. Everyone sees this the next time they load the app.</div>

  <div class="card"><div class="card-body">
    <h2 class="section-title">Name and logo</h2>
    <div class="grid cols-2">
      <div class="field">
        <label for="branding-app-name">
          App name
          <HelpTip
            text="Shown in the browser tab, on the sign-in screen, and in the navigation when there is no logo."
            label="Help for App name"
          />
        </label>
        <input id="branding-app-name" class="form-control" v-model="draft.appName" maxlength="60" />
      </div>
      <div class="field">
        <label for="branding-default-theme">
          Default theme
          <HelpTip
            text="What someone sees before they choose for themselves. **Match the device** follows each person's own light or dark setting."
            label="Help for Default theme"
          />
        </label>
        <select id="branding-default-theme" class="form-select" v-model="draft.defaultMode" @change="preview">
          <option value="system">Match the device</option>
          <option value="light">Light</option>
          <option value="dark">Dark</option>
        </select>
      </div>
    </div>

    <div class="field">
      <label>
        Logo
        <HelpTip
          text="PNG, JPEG, GIF, WebP or SVG, up to 512 KB. It sits on the navigation bar, so a wide image with a transparent background works best. The browser tab shows it too, fitted into a small square. Without one, both show the MissionFlow logo. Stored in the database, so it travels with your backups."
          label="Help for Logo"
        />
      </label>
      <div class="logo-preview">
        <img :src="logoUrl('sidebar')" alt="Current logo" :class="{ 'default-logo': !branding.hasLogo }" />
        <span v-if="!branding.hasLogo" class="name">{{ draft.appName }}</span>
      </div>
      <div class="tab-preview muted"><img :src="iconUrl()" alt="" /> As the browser tab's icon</div>
      <div class="btn-row">
        <input class="form-control" ref="logoInput" type="file" accept="image/*" aria-label="Upload a logo" style="max-width: 260px" @change="uploadLogo" />
        <button v-if="branding.hasLogo" class="btn btn-outline-danger" @click="removeLogo">Remove logo</button>
      </div>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <h2 class="section-title">Colours</h2>
    <div class="field">
      <div id="branding-presets" class="label">Start from a preset</div>
      <div class="preset-row" role="group" aria-labelledby="branding-presets">
        <button v-for="preset in presets" :key="preset.name" class="btn btn-outline-secondary preset" @click="usePreset(preset)">
          <span class="dot" :style="{ background: preset.light.sidebar }"></span>
          <span class="dot" :style="{ background: preset.light.accent }"></span>
          {{ preset.name }}
        </button>
      </div>
    </div>

    <div class="grid cols-2">
      <div>
        <h3 class="section-title">Light theme</h3>
        <div class="field">
          <label>
            Accent
            <HelpTip
              text="Buttons, links and highlights. Text on top of it is set to black or white automatically, whichever you can read."
              label="Help for Accent"
            />
          </label>
          <div class="swatch-row">
            <input class="form-control form-control-color" v-model="draft.light.accent" type="color" aria-label="Accent, light theme: pick a colour" @input="preview" />
            <input class="form-control" v-model="draft.light.accent" type="text" aria-label="Accent, light theme: colour code" @change="preview" />
          </div>
        </div>
        <div class="field">
          <label>Navigation bar</label>
          <div class="swatch-row">
            <input class="form-control form-control-color" v-model="draft.light.sidebar" type="color" aria-label="Navigation bar, light theme: pick a colour" @input="preview" />
            <input class="form-control" v-model="draft.light.sidebar" type="text" aria-label="Navigation bar, light theme: colour code" @change="preview" />
          </div>
        </div>
      </div>

      <div>
        <h3 class="section-title">Dark theme</h3>
        <div class="field">
          <label>
            Accent
            <HelpTip
              text="Dark screens need a lighter accent than light ones, or it disappears into the background."
              label="Help for dark accent"
            />
          </label>
          <div class="swatch-row">
            <input class="form-control form-control-color" v-model="draft.dark.accent" type="color" aria-label="Accent, dark theme: pick a colour" @input="preview" />
            <input class="form-control" v-model="draft.dark.accent" type="text" aria-label="Accent, dark theme: colour code" @change="preview" />
          </div>
        </div>
        <div class="field">
          <label>Navigation bar</label>
          <div class="swatch-row">
            <input class="form-control form-control-color" v-model="draft.dark.sidebar" type="color" aria-label="Navigation bar, dark theme: pick a colour" @input="preview" />
            <input class="form-control" v-model="draft.dark.sidebar" type="text" aria-label="Navigation bar, dark theme: colour code" @change="preview" />
          </div>
        </div>
      </div>
    </div>

    <p class="muted" style="font-size: 13px">
      Changes preview live. Use the sun or moon in the top bar to see the other theme, and Save when you are happy.
    </p>
  </div></div>
</template>
