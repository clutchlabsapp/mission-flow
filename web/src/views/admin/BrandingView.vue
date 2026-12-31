<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { api, refusal, languageHeaders } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { svgToPng } from '../../svgIcon'
import { applyBranding, branding, iconUrl, logoUrl, previewTheme } from '../../theme'
import type { Branding, Palette, ThemeMode } from '../../types'
import { t } from '../../i18n'
import SaveBar from '../../components/SaveBar.vue'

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
  { name: t('branding.evergreen'), light: { accent: '#1b7f6b', sidebar: '#08312a' }, dark: { accent: '#3dbb9e', sidebar: '#101c1a' } },
  { name: t('branding.harbour'), light: { accent: '#1f6feb', sidebar: '#0f2440' }, dark: { accent: '#5b9bff', sidebar: '#121a27' } },
  { name: t('branding.plum'), light: { accent: '#7d3c98', sidebar: '#2c1533' }, dark: { accent: '#c07fdc', sidebar: '#1d1222' } },
  { name: t('branding.clay'), light: { accent: '#b4531f', sidebar: '#3a2015' }, dark: { accent: '#e8874a', sidebar: '#241612' } },
  { name: t('branding.slate'), light: { accent: '#41576b', sidebar: '#1f2a36' }, dark: { accent: '#8fb0cc', sidebar: '#171d25' } },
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
    const res = await fetch('/api/admin/branding/logo', { method: 'POST', credentials: 'include', headers: languageHeaders(), body })
    const payload = await res.json()
    if (!res.ok) throw refusal(payload, res.statusText)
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
      <h1>{{ t('nav.admin.branding') }}</h1>
      <div class="sub">{{ t('branding.theNameLogoAnd') }}</div>
    </div>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="revert">{{ t('branding.revert') }}</button>
      <button class="btn btn-primary" :disabled="busy" @click="save">{{ t('common.save') }}</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="saved" class="alert alert-primary">{{ t('branding.savedEveryoneSeesThis') }}</div>

  <div class="card"><div class="card-body">
    <h2 class="section-title">{{ t('branding.nameAndLogo') }}</h2>
    <div class="grid cols-2">
      <div class="field">
        <label for="branding-app-name">
          {{ t('branding.appName') }}
          <HelpTip
            :text="t('branding.shownInTheBrowser')"
            :label="t('branding.helpForAppName')"
          />
        </label>
        <input id="branding-app-name" class="form-control" v-model="draft.appName" maxlength="60" />
      </div>
      <div class="field">
        <label for="branding-default-theme">
          {{ t('branding.defaultTheme') }}
          <HelpTip
            :text="t('branding.whatSomeoneSeesBefore')"
            :label="t('branding.helpForDefaultTheme')"
          />
        </label>
        <select id="branding-default-theme" class="form-select" v-model="draft.defaultMode" @change="preview">
          <option value="system">{{ t('branding.matchTheDevice') }}</option>
          <option value="light">{{ t('branding.light') }}</option>
          <option value="dark">{{ t('branding.dark') }}</option>
        </select>
      </div>
    </div>

    <div class="field">
      <label>
        {{ t('branding.logo') }}
        <HelpTip
          :text="t('branding.pngJpegGifWebp')"
          :label="t('branding.helpForLogo')"
        />
      </label>
      <div class="logo-preview">
        <img :src="logoUrl('sidebar')" :alt="t('branding.currentLogo')" :class="{ 'default-logo': !branding.hasLogo }" />
        <span v-if="!branding.hasLogo" class="name">{{ draft.appName }}</span>
      </div>
      <div class="tab-preview muted"><img :src="iconUrl()" alt="" /> {{ t('branding.asTheBrowserTabs') }}</div>
      <div class="btn-row">
        <input class="form-control" ref="logoInput" type="file" accept="image/*" :aria-label="t('branding.uploadALogo')" style="max-width: 260px" @change="uploadLogo" />
        <button v-if="branding.hasLogo" class="btn btn-outline-danger" @click="removeLogo">{{ t('branding.removeLogo') }}</button>
      </div>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <h2 class="section-title">{{ t('branding.colours') }}</h2>
    <div class="field">
      <div id="branding-presets" class="label">{{ t('branding.startFromAPreset') }}</div>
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
        <h3 class="section-title">{{ t('branding.lightTheme') }}</h3>
        <div class="field">
          <label>
            {{ t('branding.accent') }}
            <HelpTip
              :text="t('branding.buttonsLinksAndHighlights')"
              :label="t('branding.helpForAccent')"
            />
          </label>
          <div class="swatch-row">
            <input class="form-control form-control-color" v-model="draft.light.accent" type="color" :aria-label="t('branding.accentLightThemePick')" @input="preview" />
            <input class="form-control" v-model="draft.light.accent" type="text" :aria-label="t('branding.accentLightThemeColour')" @change="preview" />
          </div>
        </div>
        <div class="field">
          <label>{{ t('branding.navigationBar') }}</label>
          <div class="swatch-row">
            <input class="form-control form-control-color" v-model="draft.light.sidebar" type="color" :aria-label="t('branding.navigationBarLightTheme')" @input="preview" />
            <input class="form-control" v-model="draft.light.sidebar" type="text" :aria-label="t('branding.navigationBarLightThemeColour')" @change="preview" />
          </div>
        </div>
      </div>

      <div>
        <h3 class="section-title">{{ t('branding.darkTheme') }}</h3>
        <div class="field">
          <label>
            {{ t('branding.accent') }}
            <HelpTip
              :text="t('branding.darkScreensNeedA')"
              :label="t('branding.helpForDarkAccent')"
            />
          </label>
          <div class="swatch-row">
            <input class="form-control form-control-color" v-model="draft.dark.accent" type="color" :aria-label="t('branding.accentDarkThemePick')" @input="preview" />
            <input class="form-control" v-model="draft.dark.accent" type="text" :aria-label="t('branding.accentDarkThemeColour')" @change="preview" />
          </div>
        </div>
        <div class="field">
          <label>{{ t('branding.navigationBar') }}</label>
          <div class="swatch-row">
            <input class="form-control form-control-color" v-model="draft.dark.sidebar" type="color" :aria-label="t('branding.navigationBarDarkTheme')" @input="preview" />
            <input class="form-control" v-model="draft.dark.sidebar" type="text" :aria-label="t('branding.navigationBarDarkThemeColour')" @change="preview" />
          </div>
        </div>
      </div>
    </div>

    <p class="muted" style="font-size: 13px">
      {{ t('branding.changesPreviewLiveUse') }}
    </p>
  </div></div>
  <SaveBar :disabled="busy" :done="saved ? t('branding.savedEveryoneSeesThis') : ''" @save="save" />
</template>
