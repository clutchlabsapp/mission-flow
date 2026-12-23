import { onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, type RouteLocationNormalized } from 'vue-router'
import { t } from './i18n.ts'

const message = () => t('common.leaveWithoutSaving')

/**
 * Asks before leaving a form with unsaved changes — by a link, the back
 * button, or closing the tab. Call `markSaved()` once the current state is
 * stored (and after loading), so it becomes the new baseline. Pass what was
 * stored when the form may have moved on while it was being saved.
 */
export function useUnsavedGuard(state: () => unknown) {
  const baseline = ref('')
  const dirty = ref(false)

  function snapshot(of = state()) {
    return JSON.stringify(of ?? null)
  }

  function markSaved(stored = state()) {
    baseline.value = snapshot(stored)
    dirty.value = snapshot() !== baseline.value
  }

  watch(() => snapshot(), (now) => { dirty.value = now !== baseline.value })

  function confirmLeave() {
    return !dirty.value || window.confirm(message())
  }

  /** Asks only when the page itself changes. A link that stays on the same
   *  page, changing only ?query or #section, keeps everything on it, so
   *  asking whether to leave without saving would be untrue: the edits
   *  would still be there, and the next save would store them. */
  function confirmUpdate(to: RouteLocationNormalized, from: RouteLocationNormalized) {
    return to.path === from.path || confirmLeave()
  }

  function onBeforeUnload(event: BeforeUnloadEvent) {
    if (!dirty.value) return
    event.preventDefault()
    event.returnValue = ''
  }

  onBeforeRouteLeave(confirmLeave)
  // The same component reused for another record (/o/x/1/edit → /o/x/2/edit).
  onBeforeRouteUpdate(confirmUpdate)
  onMounted(() => window.addEventListener('beforeunload', onBeforeUnload))
  onBeforeUnmount(() => window.removeEventListener('beforeunload', onBeforeUnload))

  return { dirty: dirty as Readonly<Ref<boolean>>, markSaved, confirmLeave }
}
