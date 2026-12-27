<script setup lang="ts">
import { computed } from 'vue'
import ViewCalendar from './ViewCalendar.vue'
import ViewGrid from './ViewGrid.vue'
import ViewKanban from './ViewKanban.vue'
import ViewTable from './ViewTable.vue'
import type { ColumnSort, ObjectDetail, ViewResult } from '../types'

/// A view's records, drawn the way the view says: a table, a kanban board,
/// a calendar or an editable grid. A dashboard tile or a home page block keeps to tables.
const props = withDefaults(defineProps<{
  result: ViewResult
  schema: ObjectDetail | null
  linkRecords?: boolean
  sortable?: boolean
  sort?: ColumnSort | null
  /** Off in the builder's preview, where nothing is changed. */
  editable?: boolean
  /** Runs the view with more of the address's query, such as the days a
   *  calendar shows. */
  fetch?: (extra: URLSearchParams) => Promise<ViewResult>
}>(), { linkRecords: true, sortable: false, sort: null, editable: true, fetch: undefined })

const emit = defineEmits<{ sort: [field: string] }>()

const layout = computed(() => props.result.definition.layout ?? 'table')
</script>

<template>
  <ViewCalendar v-if="layout === 'calendar' && fetch" :result="result" :schema="schema" :link-records="linkRecords" :fetch="fetch" />
  <ViewGrid v-else-if="layout === 'grid'" :result="result" :schema="schema" :link-records="linkRecords" :editable="editable" />
  <ViewKanban v-else-if="layout === 'kanban'" :result="result" :schema="schema" :link-records="linkRecords" :editable="editable" />
  <ViewTable v-else :result="result" :schema="schema" :link-records="linkRecords" :sortable="sortable" :sort="sort" @sort="emit('sort', $event)" />
</template>
