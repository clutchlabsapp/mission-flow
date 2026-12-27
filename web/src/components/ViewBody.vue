<script setup lang="ts">
import { computed } from 'vue'
import ViewKanban from './ViewKanban.vue'
import ViewTable from './ViewTable.vue'
import type { ColumnSort, ObjectDetail, ViewResult } from '../types'

/// A view's records, drawn the way the view says: a table, or a kanban
/// board. A dashboard tile or a home page block keeps to tables.
const props = withDefaults(defineProps<{
  result: ViewResult
  schema: ObjectDetail | null
  linkRecords?: boolean
  sortable?: boolean
  sort?: ColumnSort | null
  /** Off in the builder's preview, where nothing is changed. */
  editable?: boolean
}>(), { linkRecords: true, sortable: false, sort: null, editable: true })

const emit = defineEmits<{ sort: [field: string] }>()

const layout = computed(() => props.result.definition.layout ?? 'table')
</script>

<template>
  <ViewKanban v-if="layout === 'kanban'" :result="result" :schema="schema" :link-records="linkRecords" :editable="editable" />
  <ViewTable v-else :result="result" :schema="schema" :link-records="linkRecords" :sortable="sortable" :sort="sort" @sort="emit('sort', $event)" />
</template>
