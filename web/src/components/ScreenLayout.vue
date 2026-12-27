<script setup lang="ts">
// A plugin screen's kanban, calendar or grid, drawn by the views' own
// components. A card moved or rows saved go to the plugin's handler, and the
// screen is drawn again from what it returns.
import { computed, inject } from 'vue'
import ViewCalendar from './ViewCalendar.vue'
import ViewGrid from './ViewGrid.vue'
import ViewKanban from './ViewKanban.vue'
import { findNamed, screenKey, type ScreenNode } from '../pluginScreens'
import { asView } from '../screenLayouts'
import type { Outcome, Values } from '../grid'
import type { RecordDTO } from '../types'

const props = defineProps<{ node: ScreenNode }>()
const screen = inject(screenKey)!
const view = computed(() => asView(props.node))
const linked = computed(() => !!props.node.object)

async function mover(record: RecordDTO, _field: string, to: string | null): Promise<RecordDTO | null> {
  await screen.act(props.node.onMove!, props.node.name, { id: record.id, to })
  return null
}

async function saver(rows: Map<string, Values>): Promise<Map<string, Outcome>> {
  const next = await screen.act(props.node.onSave!, props.node.name, [...rows].map(([id, values]) => ({ id, values })))
  const drawn = findNamed(next.view, 'grid', props.node.name!)
  const outcomes = new Map<string, Outcome>()
  for (const id of rows.keys()) {
    const refused = drawn?.errors?.[id]
    const row = drawn?.rows?.find((r) => String(r.id) === id)
    outcomes.set(id, refused ? { ok: false, message: refused, fields: {} } : { ok: true, data: row ?? {} })
  }
  return outcomes
}

const fetchAll = async () => view.value.result
</script>

<template>
  <div class="card screen-layout"><div class="card-body">
    <ViewKanban v-if="node.type === 'kanban'" :result="view.result" :schema="view.schema" :link-records="linked" :editable="!!node.onMove" :mover="mover" />
    <ViewCalendar v-else-if="node.type === 'calendar'" :result="view.result" :schema="view.schema" :link-records="linked" :fetch="fetchAll" />
    <ViewGrid v-else :result="view.result" :schema="view.schema" :link-records="linked" :editable="!!node.onSave" :saver="saver" />
  </div></div>
</template>
