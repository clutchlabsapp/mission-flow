<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import T from '../../components/T.vue'
import { t } from '../../i18n'
import PluginDeletable from './PluginDeletable.vue'
import PluginProblems from './PluginProblems.vue'
import { changeText, DELETE_PERMISSION, describe, moments, rewrites, type Preview } from './plugins'

// What installing a release would add, or updating to it would change, for
// an administrator to approve.
const props = defineProps<{ preview: Preview; busy: boolean }>()
const emit = defineEmits<{ install: [deleteIn: string[]]; cancel: []; solved: [notice: string] }>()

// The objects it may delete records in: none until someone selects them.
const deleteIn = ref<string[]>([])
watch(() => props.preview, () => { deleteIn.value = [] })

// The rest of what it asks for; deleting has a warning of its own.
const permissions = computed(() => (props.preview.manifest.permissions ?? []).filter((p) => p !== DELETE_PERMISSION))

const action = computed(() => {
  const deletes = deleteIn.value.length > 0
  if (props.preview.update) return deletes ? t('pluginDelete.updateAndAllow') : t('common.updateTo', { version: props.preview.tag })
  if (deletes) return t('pluginDelete.installAndAllow')
  return props.preview.reinstall ? t('plugins.installAgain') : t('plugins.install')
})

const short = (commit: string) => commit.slice(0, 7)
const label = (url: string) => url.replace(/^https:\/\//, '')
</script>

<template>
<div>
  <h2 class="h5">{{ preview.manifest.name }} <span class="muted">{{ preview.manifest.version }}</span></h2>
  <p v-if="preview.manifest.description">{{ preview.manifest.description }}</p>
  <div class="muted small">
    <span v-if="preview.manifest.author">{{ t('common.byAuthor', { author: preview.manifest.author }) }} </span>
    <a v-if="preview.manifest.homepage" :href="preview.manifest.homepage" target="_blank" rel="noopener">{{ t('plugins.homepage') }}</a>
    <template v-if="preview.manifest.homepage">{{ ' · ' }}</template>
    <T k="plugins.atCommit" :args="{ repository: label(preview.repository), tag: preview.tag }"><template #code><code>{{ short(preview.commit) }}</code></template></T>
  </div>

  <div class="alert alert-warning small">
    {{ t('plugins.installPluginsOnlyFrom', { downloadMB: preview.limits.downloadMB }) }}
  </div>

  <div v-if="preview.noDesktop" class="alert alert-secondary">
    <strong>{{ t('pluginDesktop.notSupported') }}</strong>
    <ul class="plain-list mt-2 mb-2">
      <li v-for="need in preview.noDesktop" :key="need">{{ t(`pluginDesktop.needs.${need}`) }}</li>
    </ul>
    {{ t('pluginDesktop.runAServer') }}
  </div>

  <div v-if="preview.problems.length && !preview.noDesktop" class="alert alert-warning">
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
    <div class="table-wrap">
      <table class="table align-middle">
        <thead><tr><th>{{ t('common.object') }}</th><th>{{ t('common.apiName') }}</th><th>{{ t('common.fields') }}</th><th>{{ t('common.actions') }}</th></tr></thead>
        <tbody>
          <tr v-for="o in preview.objects" :key="o.apiName">
            <td>{{ o.label }}</td>
            <td><code>{{ o.apiName }}</code></td>
            <td>{{ o.fieldCount }}</td>
            <td class="muted small">{{ o.restored ? t('plugins.comesBackWithIts') : t('plugins.new') }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </template>
  <template v-if="(preview.manifest.logic || preview.manifest.signIn) && !preview.update">
    <div class="section-title">{{ preview.manifest.logic ? t('plugins.itRunsCode') : t('plugins.whatItDoes') }}</div>
    <ul class="plain-list">
      <li v-for="m in moments(preview.manifest)" :key="m">{{ m }}</li>
    </ul>
    <p v-if="preview.manifest.logic" class="muted small">
      {{ t('plugins.theCodeRunsIn') }}
    </p>
  </template>
  <div v-if="permissions.length && !preview.update">
    <div class="section-title">{{ t('plugins.itAsksTo') }}</div>
    <ul class="plain-list">
      <li v-for="p in permissions" :key="p">{{ describe(p, preview.limits) }} <code class="muted small">{{ p }}</code></li>
    </ul>
  </div>
  <details v-if="preview.sources && Object.keys(preview.sources).length" class="sources">
    <summary>{{ t('plugins.readItsCodeFiles', { count: Object.keys(preview.sources).length }) }}</summary>
    <div v-for="(text, name) in preview.sources" :key="name">
      <div class="file-name"><code>{{ name }}</code></div>
      <pre class="code">{{ text }}</pre>
    </div>
  </details>
  <PluginDeletable v-if="preview.deletable && !preview.noDesktop" v-model="deleteIn" :objects="preview.deletable" :disabled="busy" />
  <div class="btn-row">
    <span v-if="preview.noDesktop" class="unsupported">{{ t('pluginDesktop.notSupported') }}</span>
    <button v-else class="btn" :class="deleteIn.length ? 'btn-danger' : 'btn-primary'" :disabled="busy || preview.problems.length > 0" @click="emit('install', deleteIn)">
      {{ action }}
    </button>
    <button class="btn btn-outline-secondary" @click="emit('cancel')">{{ t('common.cancel') }}</button>
  </div>
</div>
</template>

<style scoped>
.unsupported { align-self: center; font-weight: 600; }
.plain-list { margin: 0 0 12px; padding-left: 20px; }
.sources { margin: 12px 0; }
.sources summary { cursor: pointer; font-weight: 600; }
.file-name { margin-top: 10px; }
pre.code { max-height: 320px; overflow: auto; background: var(--bs-tertiary-bg); border: 1px solid var(--bs-border-color);
  border-radius: 6px; padding: 10px; font-size: 12.5px; white-space: pre; margin: 4px 0 0; }
.table { margin-bottom: 16px; }
</style>
