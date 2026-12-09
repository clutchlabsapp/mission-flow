import { reactive } from 'vue'
import { api } from './api'
import type { ObjectSummary, PermissionSet, UserPublic } from './types'

interface SessionState {
  user: UserPublic | null
  permissions: PermissionSet | null
  objects: ObjectSummary[]
  loaded: boolean
  /** The server's release, such as 0.1.0. */
  version: string
}

export const session = reactive<SessionState>({
  user: null,
  permissions: null,
  objects: [],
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
  loadVersion()
  try {
    const me = await api.get<{ user: UserPublic; permissions: PermissionSet }>('/auth/me')
    session.user = me.user
    session.permissions = me.permissions
    session.objects = await api.get<ObjectSummary[]>('/metadata/objects')
  } catch {
    session.user = null
    session.permissions = null
    session.objects = []
  } finally {
    session.loaded = true
  }
}

/** Reloads the objects in the navigation, after objects are added or taken away. */
export async function refreshObjects() {
  session.objects = await api.get<ObjectSummary[]>('/metadata/objects')
}

export async function login(email: string, password: string) {
  session.user = await api.post<UserPublic>('/auth/login', { email, password })
  session.objects = await api.get<ObjectSummary[]>('/metadata/objects')
  const me = await api.get<{ permissions: PermissionSet }>('/auth/me')
  session.permissions = me.permissions
}

export async function logout() {
  await api.post('/auth/logout')
  session.user = null
  session.permissions = null
  session.objects = []
}
