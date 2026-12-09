import { reactive } from 'vue'
import { api } from './api'
import type { ObjectSummary, PermissionSet, UserPublic } from './types'

interface SessionState {
  user: UserPublic | null
  permissions: PermissionSet | null
  objects: ObjectSummary[]
  loaded: boolean
}

export const session = reactive<SessionState>({
  user: null,
  permissions: null,
  objects: [],
  loaded: false,
})

export async function loadSession() {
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
