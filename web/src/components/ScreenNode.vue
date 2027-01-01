<script setup lang="ts">
// One piece of a plugin's screen, drawn with the app's own components. A
// plugin describes its screen as data; nothing it sends is treated as HTML.
import { inject } from 'vue'
import ScreenLayout from './ScreenLayout.vue'
import { screenKey, type ScreenNode } from '../pluginScreens'
import { t } from '../i18n'

defineOptions({ name: 'ScreenNode' })
defineProps<{ node: ScreenNode }>()

const screen = inject(screenKey)!

const alertTones: Record<string, string> = { info: 'info', success: 'success', warning: 'warning', danger: 'danger', muted: 'secondary' }
const textTones: Record<string, string> = { muted: 'text-body-secondary', info: 'text-info-emphasis', success: 'text-success-emphasis', warning: 'text-warning-emphasis', danger: 'text-danger' }
const buttonTones: Record<string, string> = { primary: 'btn-primary', danger: 'btn-outline-danger', success: 'btn-outline-success' }

function cell(value: unknown): string {
  if (value === null || value === undefined) return ''
  if (typeof value === 'object') return JSON.stringify(value)
  return String(value)
}

function inputValue(e: Event, type: string | undefined): unknown {
  const el = e.target as HTMLInputElement
  if (type === 'checkbox') return el.checked
  if (type === 'number') return el.value === '' ? null : Number(el.value)
  return el.value
}

/** Whether a change goes to the server at once, or once typing pauses. */
const typed = (type: string | undefined) => !type || type === 'text' || type === 'email' || type === 'number' || type === 'textarea'
</script>

<template>
  <component :is="`h${Math.min(Math.max(node.level || 2, 1), 3) + 1}`" v-if="node.type === 'heading'" class="screen-heading">{{ node.text }}</component>

  <p v-else-if="node.type === 'text'" :class="textTones[node.tone ?? '']">{{ node.text }}</p>

  <div v-else-if="node.type === 'alert'" :class="['alert', `alert-${alertTones[node.tone ?? ''] ?? 'info'}`]">
    <strong v-if="node.title">{{ node.title }}</strong>
    <p class="mb-0">{{ node.text }}</p>
  </div>

  <div v-else-if="node.type === 'stats'" class="screen-stats">
    <div v-for="(s, i) in node.items" :key="i" class="card tile">
      <div class="card-body">
        <div class="muted">{{ s.label }}</div>
        <div class="tile-metric">{{ cell(s.value) }}</div>
      </div>
    </div>
  </div>

  <div v-else-if="node.type === 'table'" class="card table-wrap">
    <table class="table">
      <thead>
        <tr><th v-for="c in node.columns" :key="c.key">{{ c.label }}</th></tr>
      </thead>
      <tbody>
        <tr v-for="(row, i) in node.rows" :key="cell(row.id) || i">
          <td v-for="c in node.columns" :key="c.key">
            <router-link v-if="c.link && node.object && row.id" :to="`/o/${node.object}/${cell(row.id)}`">{{ cell(row[c.key]) }}</router-link>
            <template v-else>{{ cell(row[c.key]) }}</template>
          </td>
        </tr>
      </tbody>
    </table>
    <div v-if="!node.rows?.length" class="empty">{{ node.empty || t('screenNode.nothingToShow') }}</div>
  </div>

  <ScreenLayout v-else-if="node.type === 'kanban' || node.type === 'calendar' || node.type === 'grid'" :node="node" />

  <div v-else-if="node.type === 'select'" class="field screen-control">
    <label class="form-label" :for="`screen-${node.name}`">{{ node.label }}</label>
    <select
      :id="`screen-${node.name}`" class="form-select" :disabled="node.disabled || !node.name"
      :value="screen.values[node.name ?? '']"
      @change="screen.changed(node, ($event.target as HTMLSelectElement).value, true)"
    >
      <option v-for="o in node.options" :key="o.value" :value="o.value">{{ o.label }}</option>
    </select>
  </div>

  <div v-else-if="node.type === 'input' && node.inputType === 'checkbox'" class="form-check screen-control">
    <input
      :id="`screen-${node.name}`" class="form-check-input" type="checkbox" :disabled="node.disabled || !node.name"
      :checked="screen.values[node.name ?? ''] === true"
      @change="screen.changed(node, inputValue($event, 'checkbox'), true)"
    />
    <label class="form-check-label" :for="`screen-${node.name}`">{{ node.label }}</label>
  </div>

  <div v-else-if="node.type === 'input'" class="field screen-control">
    <label class="form-label" :for="`screen-${node.name}`">{{ node.label }}</label>
    <textarea
      v-if="node.inputType === 'textarea'" :id="`screen-${node.name}`" class="form-control" rows="3"
      :disabled="node.disabled || !node.name" :value="cell(screen.values[node.name ?? ''])"
      @input="screen.changed(node, inputValue($event, 'textarea'), false)"
      @change="screen.flush()"
    />
    <input
      v-else :id="`screen-${node.name}`" class="form-control" :type="node.inputType || 'text'"
      :disabled="node.disabled || !node.name" :value="cell(screen.values[node.name ?? ''])"
      @input="screen.changed(node, inputValue($event, node.inputType), !typed(node.inputType))"
      @change="screen.flush()"
    />
  </div>

  <button
    v-else-if="node.type === 'button'" type="button"
    :class="['btn', buttonTones[node.tone ?? ''] ?? 'btn-outline-secondary']"
    :disabled="node.disabled || !node.onClick"
    @click="screen.clicked(node)"
  >{{ node.label || node.text }}</button>

  <p v-else-if="node.type === 'link'">
    <router-link v-if="node.object && node.id" :to="`/o/${node.object}/${node.id}`">{{ node.text }}</router-link>
    <router-link v-else-if="node.object" :to="`/o/${node.object}`">{{ node.text }}</router-link>
    <template v-else>{{ node.text }}</template>
  </p>

  <div v-else-if="node.type === 'row'" class="screen-row">
    <ScreenNode v-for="(child, i) in node.children" :key="child.name || i" :node="child" />
  </div>

  <div v-else-if="node.type === 'card'" class="card">
    <div class="card-body">
      <h5 v-if="node.title" class="card-title">{{ node.title }}</h5>
      <ScreenNode v-for="(child, i) in node.children" :key="child.name || i" :node="child" />
    </div>
  </div>
</template>
