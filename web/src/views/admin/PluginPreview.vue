<script setup lang="ts">
import T from '../../components/T.vue'
import { t } from '../../i18n'
import PluginProblems from './PluginProblems.vue'
import { changeText, describe, moments, rewrites, type Preview } from './plugins'

// What installing a release would add, or updating to it would change, for
// an administrator to approve.
defineProps<{ preview: Preview; busy: boolean }>()
const emit = defineEmits<{ install: []; cancel: []; solved: [notice: string] }>()

const short = (commit: string) => commit.slice(0, 7)
const label = (url: string) => url.replace(/^https:\/\//, '')
</script>

<template>
<div>
  <h2 class="h5">{{ preview.manifest.name }} <span class="muted">{{ preview.manifest.version }}</span></h2>
  <p v-if="preview.manifest.description">{{ preview.manifest.description }}</p>
  <div class="muted small">
    <span v-if="preview.manifest.author">{{ t('plugins.by', { author: preview.manifest.author }) }} </span>
    <a v-if="preview.manifest.homepage" :href="preview.manifest.homepage" target="_blank" rel="noopener">{{ t('plugins.homepage') }}</a>
    <template v-if="preview.manifest.homepage">{{ ' · ' }}</template>
    <T k="plugins.atCommit" :args="{ repository: label(preview.repository), tag: preview.tag }"><template #code><code>{{ short(preview.commit) }}</code></template></T>
  </div>

  <div class="alert alert-warning small">
    {{ t('plugins.installPluginsOnlyFrom', { downloadMB: preview.limits.downloadMB }) }}
  </div>

  <div v-if="preview.problems.length" class="alert alert-warning">
    <p>{{ preview.update ? t('pluginUpdate.cantBeInstalledUntil', { tag: preview.tag }) : t('pluginUpdate.cantComeBackUntil') }}</p>
    <PluginProblems :problems="preview.problems" @solved="emit('solved', $event)" />
  </div>
  <template v-if="preview.update">
    <div class="section-title">{{ t('pluginUpdate.whatChanges', { from: preview.from!, tag: preview.tag }) }}</div>
    <ul v-if="preview.changes.length" class="plain-list">
      <li v-for="(c, n) in preview.changes" :key="n">{{ changeText(c, preview.limits) }}</li>
    </ul>
    <p v-else>{{ t('pluginUpdate.nothingInYourSetup') }}</p>
    <p>{{ t('pluginUpdate.yourRecordsKeysAnd') }} <template v-if="rewrites(preview.changes)">{{ t('pluginUpdate.itCouldLockThe') }}</template></p>
  </template>
  <template v-else-if="preview.objects.length">
    <div class="section-title">{{ t('plugins.itAddsObjects', { count: preview.objects.length }) }}</div>
    <table class="table align-middle">
      <thead><tr><th>{{ t('plugins.object') }}</th><th>{{ t('plugins.apiName') }}</th><th>{{ t('plugins.fields') }}</th><th>{{ t('plugins.actions') }}</th></tr></thead>
      <tbody>
        <tr v-for="o in preview.objects" :key="o.apiName">
          <td>{{ o.label }}</td>
          <td><code>{{ o.apiName }}</code></td>
          <td>{{ o.fieldCount }}</td>
          <td class="muted small">{{ o.restored ? t('plugins.comesBackWithIts') : t('plugins.new') }}</td>
        </tr>
      </tbody>
    </table>
  </template>
  <template v-if="preview.manifest.logic && !preview.update">
    <div class="section-title">{{ t('plugins.itRunsCode') }}</div>
    <ul class="plain-list">
      <li v-for="m in moments(preview.manifest)" :key="m">{{ m }}</li>
    </ul>
    <p class="muted small">
      {{ t('plugins.theCodeRunsIn') }}
    </p>
  </template>
  <div v-if="preview.manifest.permissions?.length && !preview.update">
    <div class="section-title">{{ t('plugins.itAsksTo') }}</div>
    <ul class="plain-list">
      <li v-for="p in preview.manifest.permissions" :key="p">{{ describe(p, preview.limits) }} <code class="muted small">{{ p }}</code></li>
    </ul>
  </div>
  <details v-if="preview.sources && Object.keys(preview.sources).length" class="sources">
    <summary>{{ t('plugins.readItsCodeFiles', { count: Object.keys(preview.sources).length }) }}</summary>
    <div v-for="(text, name) in preview.sources" :key="name">
      <div class="file-name"><code>{{ name }}</code></div>
      <pre class="code">{{ text }}</pre>
    </div>
  </details>
  <div class="btn-row">
    <button class="btn btn-primary" :disabled="busy || preview.problems.length > 0" @click="emit('install')">
      {{ preview.update ? t('pluginUpdate.updateTo', { tag: preview.tag }) : preview.reinstall ? t('plugins.installAgain') : t('plugins.install') }}
    </button>
    <button class="btn btn-outline-secondary" @click="emit('cancel')">{{ t('plugins.cancel') }}</button>
  </div>
</div>
</template>

<style scoped>
.plain-list { margin: 0 0 12px; padding-left: 20px; }
.sources { margin: 12px 0; }
.sources summary { cursor: pointer; font-weight: 600; }
.file-name { margin-top: 10px; }
pre.code { max-height: 320px; overflow: auto; background: var(--bs-tertiary-bg); border: 1px solid var(--bs-border-color);
  border-radius: 6px; padding: 10px; font-size: 12.5px; white-space: pre; margin: 4px 0 0; }
.table { margin-bottom: 16px; }
</style>
