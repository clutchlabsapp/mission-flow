<script setup lang="ts">
// One piece of a home page: a view's first rows, a dashboard's tiles, a form
// to fill in, or a new record to add.
import { computed, ref, watch } from 'vue'
import { api } from '../api'
import DashboardTiles from './DashboardTiles.vue'
import PublicForm from './PublicForm.vue'
import RecordForm from './RecordForm.vue'
import ViewTable from './ViewTable.vue'
import { formDetail, type HomeBlock, type ObjectDetail, type RecordDTO, type ViewResult } from '../types'
import T from './T.vue'
import { t } from '../i18n'

const props = defineProps<{ block: HomeBlock }>()

// A view: its first page, cut to the rows the block shows.
const result = ref<ViewResult | null>(null)
const schema = ref<ObjectDetail | null>(null)
const error = ref('')

async function loadView() {
  error.value = ''
  try {
    const run = await api.get<ViewResult>(`/views/${props.block.ref}/run?page=1`)
    if (run.fields) schema.value = formDetail(run.fields, t('viewRun.entries'))
    else if (props.block.object) schema.value = await api.get<ObjectDetail>(`/metadata/objects/${props.block.object}`)
    result.value = run
  } catch (e) {
    error.value = (e as Error).message
  }
}
const shown = computed(() => {
  if (!result.value) return null
  const rows = props.block.rows ?? 10
  return { ...result.value, page: { ...result.value.page, records: result.value.page.records.slice(0, rows) } }
})
const more = computed(() => (result.value ? result.value.page.total - (shown.value?.page.records.length ?? 0) : 0))

watch(() => props.block, () => { if (props.block.type === 'view') loadView() }, { immediate: true })

// A new record: after a save, say so with a link, and start a blank one.
const form = ref<InstanceType<typeof RecordForm> | null>(null)
const savedRecord = ref<RecordDTO | null>(null)
function saved(record: RecordDTO) {
  savedRecord.value = record
  form.value?.reset()
}
const savedName = computed(() => {
  const r = savedRecord.value
  const field = form.value?.detail?.schema.nameField
  return (r && field && typeof r.data[field] === 'string' && r.data[field]) || t('homeBlockCard.theNewRecord')
})
</script>

<template>
  <section class="home-block">
    <template v-if="block.type === 'view'">
      <div class="home-block-head">
        <h2>{{ block.name }}</h2>
        <router-link :to="`/views/${block.ref}`">{{ t('homeBlockCard.open') }}</router-link>
      </div>
      <div v-if="error" class="alert alert-danger">{{ error }}</div>
      <div v-else class="card"><div class="card-body">
        <ViewTable v-if="shown" :result="shown" :schema="schema" />
        <div v-else class="muted">{{ t('homeBlockCard.loading') }}</div>
        <div v-if="more > 0 && result?.definition.showRows" class="home-more">
          <router-link :to="`/views/${block.ref}`">{{ t('homeBlockCard.more', { more }) }}</router-link>
        </div>
      </div></div>
    </template>

    <template v-else-if="block.type === 'dashboard'">
      <div class="home-block-head">
        <h2>{{ block.name }}</h2>
        <router-link :to="`/dashboards/${block.ref}`">{{ t('homeBlockCard.open') }}</router-link>
      </div>
      <DashboardTiles :id="block.ref" />
    </template>

    <!-- A form carries its own title. -->
    <PublicForm v-else-if="block.type === 'form' && block.slug" :slug="block.slug" :prefill="{}" />

    <template v-else-if="block.type === 'newRecord' && block.object">
      <div class="home-block-head"><h2>{{ block.name }}</h2></div>
      <div class="card"><div class="card-body">
        <div v-if="savedRecord" class="alert alert-success" role="status">
          <T k="homeBlockCard.saved"><template #link><router-link :to="`/o/${block.object}/${savedRecord.id}`">{{ savedName }}</router-link></template></T>
        </div>
        <RecordForm ref="form" :object="block.object" @saved="saved" v-slot="{ busy }">
          <button class="btn btn-primary" type="submit" :disabled="busy">{{ busy ? t('homeBlockCard.saving') : t('homeBlockCard.save') }}</button>
        </RecordForm>
      </div></div>
    </template>
  </section>
</template>
