import type { InjectionKey } from 'vue'

/** A screen a plugin adds, as the navigation lists it. */
export interface ScreenLink {
  plugin: string
  pluginName: string
  screen: string
  title: string
}

/** One piece of a plugin's screen. Which fields count depends on its type. */
export interface ScreenNode {
  type: 'heading' | 'text' | 'alert' | 'stats' | 'table' | 'kanban' | 'calendar' | 'grid' | 'select' | 'input' | 'button' | 'link' | 'row' | 'card'
  text?: string
  title?: string
  level?: number
  tone?: string
  name?: string
  label?: string
  value?: unknown
  inputType?: string
  options?: { value: string; label: string }[]
  onChange?: string
  onClick?: string
  disabled?: boolean
  items?: { label: string; value: unknown }[]
  columns?: ScreenColumn[]
  rows?: Record<string, unknown>[]
  empty?: string
  object?: string
  id?: string
  children?: ScreenNode[]
  /** A kanban's lane key, or a calendar's start; and a calendar's end. */
  field?: string
  end?: string
  lanes?: { value: string; label: string }[]
  onMove?: string
  onSave?: string
  /** A grid's rows the last save refused, by id. */
  errors?: Record<string, string>
}

/** A column of a table, a kanban card or a grid. */
export interface ScreenColumn {
  key: string
  label: string
  link?: boolean
  edit?: boolean
  inputType?: string
  options?: { value: string; label: string }[]
}

/** A screen as the server drew it. The state is the plugin's, signed by the
 *  token; it goes back exactly as it came with the next change. */
export interface ScreenView {
  plugin: string
  screen: string
  title: string
  state: string
  token: string
  view: ScreenNode[]
}

/** What the screen's pieces use to read and report their controls. */
export interface ScreenControls {
  values: Record<string, unknown>
  /** A control changed. With now false, it waits for typing to pause. */
  changed(node: ScreenNode, value: unknown, now: boolean): void
  /** Sends a change still waiting for typing to pause. */
  flush(): void
  clicked(node: ScreenNode): void
  /** Calls a handler with a value of its own, such as a card moved, and
   *  resolves with the screen drawn again, or fails with why not. */
  act(handler: string, name: string | undefined, value: unknown): Promise<ScreenView>
}

export const screenKey: InjectionKey<ScreenControls> = Symbol('screen')

/** How long typing pauses before the change goes to the server. */
export const typingPause = 300

/** Each named input on a screen, with the value the plugin gave it. */
export function namedInputs(nodes: ScreenNode[], into: Map<string, ScreenNode> = new Map()) {
  for (const n of nodes) {
    if ((n.type === 'input' || n.type === 'select') && n.name) into.set(n.name, n)
    if (n.children) namedInputs(n.children, into)
  }
  return into
}

/** An input's value as the plugin gave it, or its empty value. */
export function startValue(n: ScreenNode): unknown {
  if (n.value !== undefined && n.value !== null) return n.value
  return n.inputType === 'checkbox' ? false : n.inputType === 'number' ? null : ''
}

/** The piece of a drawn screen of a type with a name, such as a grid. */
export function findNamed(nodes: ScreenNode[], type: ScreenNode['type'], name: string): ScreenNode | undefined {
  for (const n of nodes) {
    if (n.type === type && n.name === name) return n
    const inner = n.children && findNamed(n.children, type, name)
    if (inner) return inner
  }
  return undefined
}
