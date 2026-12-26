<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import RecordForm from '../components/RecordForm.vue'
import type { ObjectDetail, RecordDTO } from '../types'
import { t } from '../i18n'
import SaveBar from '../components/SaveBar.vue'

const route = useRoute()
const router = useRouter()
const form = ref<InstanceType<typeof RecordForm> | null>(null)
const detail = ref<ObjectDetail | null>(null)
const object = computed(() => route.params.object as string)
const recordId = computed(() => (route.params.id as string | undefined) || undefined)
// ?person=<id> arrives from a related list's New button.
const defaults = computed(() => Object.fromEntries(Object.entries(route.query).filter(([, v]) => typeof v === 'string' && v)))

function saved(record: RecordDTO) {
  router.push(`/o/${object.value}/${record.id}`)
}
</script>

<template>
  <div v-if="detail" class="page-header">
    <h1>{{ recordId ? t('recordEdit.edit', { label: detail.schema.label }) : t('common.newOf', { label: detail.schema.label }) }}</h1>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="router.back()">{{ t('common.cancel') }}</button>
      <button class="btn btn-primary" :disabled="form?.busy" @click="form?.save()">{{ form?.busy ? t('common.saving') : t('common.save') }}</button>
    </div>
  </div>
  <div class="card"><div class="card-body">
    <RecordForm
      ref="form" page :object="object" :record-id="recordId" :defaults="defaults"
      @loaded="detail = $event" @saved="saved"
    />
  </div></div>
  <SaveBar v-if="detail" :busy="form?.busy" @save="form?.save()" />
</template>
