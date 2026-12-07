import { onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router'

const message = 'You have unsaved changes. Leave without saving?'

/**
 * Asks before leaving a form with unsaved changes — by a link, the back
 * button, or closing the tab. Call `markSaved()` once the current state is
 * stored (and after loading), so it becomes the new baseline.
 */
export function useUnsavedGuard(state: () => unknown) {
  const baseline = ref('')
  const dirty = ref(false)

  function snapshot() {
    return JSON.stringify(state() ?? null)
  }

  function markSaved() {
    baseline.value = snapshot()
    dirty.value = false
  }

  watch(() => snapshot(), (now) => { dirty.value = now !== baseline.value })

  function confirmLeave() {
    return !dirty.value || window.confirm(message)
  }

  function onBeforeUnload(event: BeforeUnloadEvent) {
    if (!dirty.value) return
    event.preventDefault()
    event.returnValue = ''
  }

  onBeforeRouteLeave(confirmLeave)
  // The same component reused for another record (/o/x/1/edit → /o/x/2/edit).
  onBeforeRouteUpdate(confirmLeave)
  onMounted(() => window.addEventListener('beforeunload', onBeforeUnload))
  onBeforeUnmount(() => window.removeEventListener('beforeunload', onBeforeUnload))

  return { dirty: dirty as Readonly<Ref<boolean>>, markSaved }
}
