import { reactive } from 'vue'
import { holdsAny, type AdminType } from './adminTypes'
import { api } from './api'
import type { NavGroupOut, NavItem, NavLink } from './nav'
import { forgetRecents } from './navigator/recent'
import { forgetWords, language, setLanguage } from './i18n'
import type { ScreenLink } from './pluginScreens'
import type { MfaChallenge, MfaStatus, ObjectSummary, PermissionSet, UserPublic } from './types'

interface SessionState {
  user: UserPublic | null
  permissions: PermissionSet | null
  objects: ObjectSummary[]
  /** Screens that installed plugins add to the navigation. */
  screens: ScreenLink[]
  loaded: boolean
  /** The server's release, such as 2026.12.21. */
  version: string
  /** The sidebar's groups, for this person's profile, and their pins. */
  nav: NavGroupOut[]
  pins: NavLink[]
  /** The person's two-step sign-in. */
  mfa: MfaStatus | null
  /** The largest file a record takes. */
  fileLimitMB: number
}

export const session = reactive<SessionState>({
  user: null,
  permissions: null,
  objects: [],
  screens: [],
  loaded: false,
  version: '',
  nav: [],
  pins: [],
  mfa: null,
  fileLimitMB: 10,
})

/** Whether the signed-in person holds any of these admin permission types.
 *  Administrators hold them all. */
export const can = (...types: AdminType[]) => holdsAny(session.permissions?.adminTypes ?? [], types)

interface Me { user: UserPublic; permissions: PermissionSet; mfa: MfaStatus; fileLimitMB: number }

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
    const me = await api.get<Me>('/auth/me')
    session.user = me.user
    loadVersion()
    session.permissions = me.permissions
    session.mfa = me.mfa
    session.fileLimitMB = me.fileLimitMB
    await follow(me.user)
    await refreshObjects()
  } catch {
    session.user = null
    session.permissions = null
    session.objects = []
    session.screens = []
    session.nav = []
    session.pins = []
    session.mfa = null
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
    refreshNav(),
  ])
  session.objects = objects
  session.screens = screens
}

/** Reloads the sidebar: after a profile's sidebar changes, or what is in it
 *  is added, renamed or taken away. A failure leaves the old one. */
export async function refreshNav() {
  try {
    const nav = await api.get<{ groups: NavGroupOut[]; pins: NavLink[] }>('/nav')
    session.nav = nav.groups
    session.pins = nav.pins
  } catch {
    // Keep what is showing.
  }
}

/** Saves the person's pins, in this order, and shows them as the server
 *  resolved them. */
export async function savePins(pins: NavItem[]) {
  session.pins = await api.put<NavLink[]>('/nav/pins', { pins })
}

/** The password step of signing in. With two-step sign-in it answers with
 *  what to do next, and the person is not signed in until that is done. */
export async function login(email: string, password: string): Promise<MfaChallenge | null> {
  const answer = await api.post<UserPublic | MfaChallenge>('/auth/login', { email, password })
  if ('mfa' in answer) return answer
  await signedIn(answer)
  return null
}

/** The code step of signing in: a code from the app, or a recovery code. */
export async function verifyCode(ticket: string, code: string) {
  await signedIn(await api.post<UserPublic>('/auth/mfa/verify', { ticket, code }))
}

/** Reads the app in the language the person chose, here as on any other
 *  computer they sign in on. */
async function follow(user: UserPublic) {
  if ((user.language || null) !== language.chosen) await setLanguage(user.language || null)
}

/** Loads what a newly signed-in person sees. */
export async function signedIn(user: UserPublic) {
  session.user = user
  loadVersion()
  // Their language first: the objects and the menu are answered in it.
  await refreshMe()
  await refreshObjects()
}

/** Rereads the person's permissions, two-step sign-in and the language they
 *  chose. The choice is kept in step with this browser's copy, so the next
 *  load before signing in already speaks it. */
export async function refreshMe() {
  const me = await api.get<Me>('/auth/me')
  session.user = me.user
  session.permissions = me.permissions
  session.mfa = me.mfa
  session.fileLimitMB = me.fileLimitMB
  await follow(me.user)
}

export async function logout() {
  await api.post('/auth/logout')
  forgetWords()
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
  session.nav = []
  session.pins = []
  session.version = ''
  session.mfa = null
}
