import { ref } from 'vue'
import { api } from './api'

export interface SetupObject { apiName: string; label: string; labelPlural: string; isActive: boolean }

/** Every object, for the Setup pages that choose among them. The session's
 *  own list leaves out objects the person's profile can't read, and setting
 *  up an object doesn't take reading its records. */
export function useSetupObjects() {
  const objects = ref<SetupObject[]>([])
  const loaded = api.get<SetupObject[]>('/admin/objects')
    .then((list) => {
      objects.value = list.filter((o) => o.isActive).sort((a, b) => a.labelPlural.localeCompare(b.labelPlural))
    })
  // A failure shows as an empty list; the page's own requests say why.
  loaded.catch(() => undefined)
  return { objects, loaded }
}
