<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import HelpTip from '../components/HelpTip.vue'
import { session } from '../session'
import type { FormSummary, SavedView } from '../types'
import { t } from '../i18n'

const views = ref<SavedView[]>([])
/** The forms views of entries read, for their headings. */
const forms = ref<FormSummary[]>([])
const error = ref('')

async function load() {
  views.value = await api.get<SavedView[]>('/views')
  if (views.value.some((v) => v.definition.form) && !forms.value.length) forms.value = await api.get<FormSummary[]>('/entry-forms')
}

/// Grouped by object, or by form for views of its entries, which is how
/// people look for one.
const byObject = computed(() => {
  const groups = new Map<string, SavedView[]>()
  for (const view of views.value) {
    const key = view.definition.form ? `form:${view.definition.form.id}` : view.objectApiName
    const list = groups.get(key) ?? []
    list.push(view)
    groups.set(key, list)
  }
  return [...groups.entries()].map(([key, list]) => ({
    apiName: key,
    label: key.startsWith('form:')
      ? t('viewList.entries', { name: forms.value.find((f) => `form:${f.id}` === key)?.name ?? t('viewList.aForm') })
      : session.objects.find((o) => o.apiName === key)?.labelPlural ?? key,
    views: list,
  }))
})

function describe(view: SavedView): string {
  const parts: string[] = []
  if (view.definition.form?.rows) parts.push(t('viewList.aLinePerRow'))
  if (view.definition.summarizeBy.length) parts.push(t('viewList.summarized'))
  else if (view.definition.aggregates.length) parts.push(t('viewList.withTotals'))
  if (view.definition.filters.length) parts.push(t('viewList.filterS', { count: view.definition.filters.length }))
  parts.push(view.visibility === 'private' ? t('viewList.private') : view.visibility === 'shared' ? t('viewList.shared') : t('viewList.someProfiles'))
  return parts.join(' · ')
}

async function remove(view: SavedView) {
  if (!confirm(t('viewList.deleteTheView', { name: view.name }))) return
  error.value = ''
  try {
    await api.del(`/views/${view.id}`)
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('viewList.views') }}</h1>
      <div class="sub">
        {{ t('viewList.savedQuestionsAboutOne') }}
        <HelpTip
          :text="t('viewList.aViewIsThe')"
          :label="t('viewList.helpForViews')"
        />
      </div>
    </div>
    <router-link class="btn btn-primary" to="/views/new">{{ t('viewList.newView') }}</router-link>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-for="group in byObject" :key="group.apiName" class="card"><div class="card-body">
    <div class="section-title">{{ group.label }}</div>
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr><th>{{ t('viewList.name') }}</th><th>{{ t('viewList.whatItIs') }}</th><th>{{ t('viewList.actions') }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="view in group.views" :key="view.id">
            <td>
              <router-link :to="`/views/${view.id}`">{{ view.name }}</router-link>
              <span v-if="view.isDefault" class="badge rounded-pill bg-body-secondary text-body-secondary" style="margin-left: 6px">{{ t('viewList.default') }}</span>
              <div v-if="view.description" class="muted">{{ view.description }}</div>
            </td>
            <td :data-label="t('viewList.whatItIs')" class="muted">{{ describe(view) }}</td>
            <td class="right">
              <div class="btn-row" style="justify-content: flex-end">
                <router-link v-if="view.canEdit" class="btn btn-outline-secondary" :to="`/views/${view.id}/edit`">{{ t('viewList.edit') }}</router-link>
                <button v-if="view.canEdit" class="btn btn-outline-danger" @click="remove(view)">{{ t('viewList.delete') }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>

  <div v-if="!views.length" class="empty">{{ t('viewList.noViewsYet') }}</div>
</template>
