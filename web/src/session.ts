import { reactive } from 'vue'
import { api } from './api'
import { forgetRecents } from './navigator/recent'
import type { ScreenLink } from './pluginScreens'
import type { ObjectSummary, PermissionSet, UserPublic } from './types'

interface SessionState {
  user: UserPublic | null
  permissions: PermissionSet | null
  objects: ObjectSummary[]
  /** Screens that installed plugins add to the navigation. */
  screens: ScreenLink[]
  loaded: boolean
  /** The server's release, such as 0.1.0. */
  version: string
}

export const session = reactive<SessionState>({
  user: null,
  permissions: null,
  objects: [],
  screens: [],
  loaded: false,
  version: '',
})

/** Reads the server's release number, which the navigation shows. */
async function loadVersion() {
  try {
    const health = await fetch('/health').then((r) => r.json())
    session.version = typeof health.version === 'string' ? health.version : ''
  } catch {
    session.version = ''
  }
}

export async function loadSession() {
  try {
    const me = await api.get<{ user: UserPublic; permissions: PermissionSet }>('/auth/me')
    session.user = me.user
    loadVersion()
    session.permissions = me.permissions
    await refreshObjects()
  } catch {
    session.user = null
    session.permissions = null
    session.objects = []
    session.screens = []
  } finally {
    session.loaded = true
  }
}

/** Reloads the objects and plugin screens in the navigation, after they
 *  are added or taken away. */
export async function refreshObjects() {
  const [objects, screens] = await Promise.all([
    api.get<ObjectSummary[]>('/metadata/objects'),
    api.get<ScreenLink[]>('/plugin-screens').catch(() => [] as ScreenLink[]),
  ])
  session.objects = objects
  session.screens = screens
}

export async function login(email: string, password: string) {
  session.user = await api.post<UserPublic>('/auth/login', { email, password })
  loadVersion()
  await refreshObjects()
  const me = await api.get<{ permissions: PermissionSet }>('/auth/me')
  session.permissions = me.permissions
}

export async function logout() {
  await api.post('/auth/logout')
  // What was opened lately stays with the person, not the computer.
  try {
    forgetRecents(window.localStorage)
  } catch {
    // Storage blocked: nothing was kept.
  }
  session.user = null
  session.permissions = null
  session.objects = []
  session.screens = []
  session.version = ''
}
