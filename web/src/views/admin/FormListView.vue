<script setup lang="ts">
import { base } from '../../base'
import { onMounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import type { FormSummary } from '../../types'
import { t } from '../../i18n'
import { copyText } from '../../copyText'

const forms = ref<FormSummary[]>([])
const error = ref('')
const copied = ref('')

const link = (form: FormSummary) => `${window.location.origin}/f/${form.slug}`

async function load() {
  forms.value = await api.get<FormSummary[]>('/admin/forms')
}

async function copy(form: FormSummary) {
  if (await copyText(link(form))) copied.value = form.id
  else window.prompt(t('formList.copyTheLink'), link(form))
}

async function remove(form: FormSummary) {
  const lost = form.entries ? ` ${t('formList.itsEntriesGoWith', { count: form.entries })}` : ''
  if (!confirm(t('formList.deleteTheForm', { name: form.name, lost }))) return
  error.value = ''
  try {
    await api.del(`/admin/forms/${form.id}`)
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
      <h1>{{ t('nav.admin.forms') }}</h1>
      <div class="sub">
        {{ t('formList.pagesAnyoneWithThe') }}
        <HelpTip
          :text="t('formList.nobodyNeedsToSign')"
          :label="t('formList.helpForForms')"
        />
      </div>
    </div>
    <router-link class="btn btn-primary" to="/admin/forms/new">{{ t('common.newFormTitle') }}</router-link>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div v-if="forms.length" class="card"><div class="card-body">
    <div class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr><th>{{ t('common.name') }}</th><th>{{ t('common.entries') }}</th><th>{{ t('common.link') }}</th><th>{{ t('common.status') }}</th><th>{{ t('common.actions') }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="form in forms" :key="form.id">
            <td><router-link :to="`/admin/forms/${form.id}`">{{ form.name }}</router-link></td>
            <td :data-label="t('common.entries')"><router-link :to="`/entries/${form.id}`">{{ form.entries }}</router-link></td>
            <td :data-label="t('common.link')"><a :href="`${base}f/${form.slug}`" target="_blank" rel="noopener">/f/{{ form.slug }}</a></td>
            <td :data-label="t('common.status')">
              <span class="badge rounded-pill" :class="form.isActive ? 'text-bg-success' : 'bg-body-secondary text-body-secondary'">
                {{ form.isActive ? t('common.isOpen') : t('common.closed') }}
              </span>
            </td>
            <td class="right">
              <div class="btn-row" style="justify-content: flex-end">
                <button class="btn btn-outline-secondary" @click="copy(form)">{{ copied === form.id ? t('common.copied') : t('formList.copyLink') }}</button>
                <router-link class="btn btn-outline-secondary" :to="`/admin/forms/${form.id}`">{{ t('common.edit') }}</router-link>
                <button class="btn btn-outline-danger" @click="remove(form)">{{ t('common.delete') }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div></div>
  <div v-else class="empty">{{ t('formList.noFormsYet') }}</div>
</template>
