<script setup lang="ts">
// A plugin's screen. The server runs the plugin and sends back what to draw.
// Controls keep their own values here, so typing never waits on the server;
// a change goes to the server in the background, once typing pauses, and
// the answer redraws only what changed.
import { onBeforeUnmount, provide, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api, type ApiError } from '../api'
import ScreenNodeView from '../components/ScreenNode.vue'
import { namedInputs, screenKey, startValue, typingPause, type ScreenNode, type ScreenView } from '../pluginScreens'
import { t } from '../i18n'

const route = useRoute()
const screen = ref<ScreenView | null>(null)
const error = ref('')
const busy = ref(false)
const values = reactive<Record<string, unknown>>({})

/** How many times each input has changed here, to tell whether the person
 *  kept typing while the server was answering. */
const edits: Record<string, number> = {}

interface Pending {
  handler: string
  name?: string
  /** A value of the handler's own, rather than the named control's. */
  given?: { value: unknown }
  done?: { resolve: (view: ScreenView) => void; reject: (e: Error) => void }
}
const queue: Pending[] = []
let waiting: { node: ScreenNode; timer: number } | null = null
let generation = 0

const path = () => `/plugin-screens/${encodeURIComponent(String(route.params.plugin))}/${encodeURIComponent(String(route.params.screen))}`

/** Takes in a drawn screen. An input the person changed while it was being
 *  drawn keeps what they typed; the rest take the plugin's values. */
function show(next: ScreenView, sentEdits: Record<string, number>) {
  for (const [name, node] of namedInputs(next.view)) {
    if ((edits[name] ?? 0) === (sentEdits[name] ?? 0)) values[name] = startValue(node)
  }
  screen.value = next
}

async function load() {
  const mine = ++generation
  queue.length = 0
  if (waiting) clearTimeout(waiting.timer)
  waiting = null
  screen.value = null
  error.value = ''
  for (const k of Object.keys(values)) delete values[k]
  try {
    const next = await api.post<ScreenView>(path())
    if (mine === generation) show(next, { ...edits })
  } catch (e) {
    if (mine === generation) error.value = (e as Error).message
  }
}

/** Sends changes one at a time, each with the state the last answer gave. */
async function drain() {
  if (busy.value) return
  busy.value = true
  const mine = generation
  try {
    while (queue.length && screen.value && mine === generation) {
      const event = queue.shift()!
      const sentEdits = { ...edits }
      try {
        const value = event.given ? event.given.value : event.name ? values[event.name] : undefined
        const next = await api.post<ScreenView>(path(), {
          state: screen.value.state,
          token: screen.value.token,
          event: { handler: event.handler, name: event.name, value, values: { ...values } },
        })
        if (mine !== generation) return
        error.value = ''
        show(next, sentEdits)
        event.done?.resolve(next)
      } catch (e) {
        event.done?.reject(e as Error)
        for (const dropped of queue) dropped.done?.reject(e as Error)
        if (mine !== generation) return
        queue.length = 0
        if ((e as ApiError).status === 409) {
          await load()
          error.value = t('pluginScreen.thisScreenWasOut')
          return
        }
        error.value = (e as Error).message
      }
    }
  } finally {
    if (mine === generation) busy.value = false
  }
}

function send(handler: string, name?: string) {
  queue.push({ handler, name })
  drain()
}

function flush() {
  if (!waiting) return
  const { node, timer } = waiting
  clearTimeout(timer)
  waiting = null
  send(node.onChange!, node.name)
}

provide(screenKey, {
  values,
  changed(node, value, now) {
    if (!node.name) return
    values[node.name] = value
    edits[node.name] = (edits[node.name] ?? 0) + 1
    if (!node.onChange) return
    if (waiting && waiting.node.name !== node.name) flush()
    if (now) {
      if (waiting) clearTimeout(waiting.timer)
      waiting = null
      send(node.onChange, node.name)
      return
    }
    if (waiting) clearTimeout(waiting.timer)
    waiting = { node, timer: window.setTimeout(flush, typingPause) }
  },
  flush,
  clicked(node) {
    if (!node.onClick) return
    flush()
    send(node.onClick)
  },
  act(handler, name, value) {
    flush()
    return new Promise<ScreenView>((resolve, reject) => {
      queue.push({ handler, name, given: { value }, done: { resolve, reject } })
      drain()
    })
  },
})

watch(() => [route.params.plugin, route.params.screen], load, { immediate: true })
onBeforeUnmount(() => {
  generation++
  if (waiting) clearTimeout(waiting.timer)
})
</script>

<template>
  <div class="page-header">
    <h1>{{ screen?.title ?? t('common.loading') }}</h1>
    <span class="spacer" />
    <span class="muted small" aria-live="polite">{{ busy ? t('pluginScreen.updating') : '' }}</span>
  </div>
  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <div v-if="screen" class="plugin-screen">
    <ScreenNodeView v-for="(node, i) in screen.view" :key="node.name || i" :node="node" />
  </div>
</template>
