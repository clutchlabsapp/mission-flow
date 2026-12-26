// What a tracker shows: which tasks it picks, and which of their details
// leave MissionFlow. Everything the page and the preview show comes from
// contents(), so nothing else about a task can reach either.
import { records } from "mission-flow"

export const TRACKER = "publictracker__tracker"

const DEFAULT_STATUSES = "Open: Planned\nIn Progress: Under way\nWaiting: On hold\nDone: Done"

// An endpoint may answer with 1 MB. These keep a page well under it.
const PAGE_SIZE = 200
const MOST_TASKS = 600
const MOST_NOTES = 1000
const MOST_CHARACTERS = 300_000

export interface Status { value: string; heading: string }

export interface Task {
  title: string
  heading: string
  month?: string
  dueDate?: string
  priority?: string
  initiative?: string
  group?: string
  owner?: string
  notes?: string
}

export interface Contents {
  title: string
  introduction: string
  layout: "board" | "roadmap"
  headings: string[]
  tasks: Task[]
  more: boolean
}

// MissionFlow makes a status's stored value from its label this way: In
// Progress is inProgress. So people type the words they see.
function storedValue(label: string): string {
  return label.split(/[^A-Za-z0-9]+/).filter(Boolean)
    .map((word, i) => (i ? word[0].toUpperCase() : word[0].toLowerCase()) + word.slice(1)).join("")
}

export function readStatuses(text: string | null | undefined): Status[] {
  return (text?.trim() ? text : DEFAULT_STATUSES).split("\n").map((line) => line.trim()).filter(Boolean).map((line) => {
    const colon = line.indexOf(":")
    const label = (colon < 0 ? line : line.slice(0, colon)).trim()
    return { value: storedValue(label), heading: (colon < 0 ? "" : line.slice(colon + 1).trim()) || label }
  })
}

export function contents(tracker: any): Contents {
  const show = tracker.data
  const statuses = readStatuses(show.statuses)
  const headingOf = new Map(statuses.map((s) => [s.value, s.heading]))
  const filters: any[] = [{ field: "status", op: "includes", value: [...headingOf.keys()] }]
  if (show.initiative) filters.push({ field: "initiative", op: "eq", value: show.initiative })
  if (show.group) filters.push({ field: "group", op: "eq", value: show.group })
  if (show.priorities?.length) filters.push({ field: "priority", op: "includes", value: show.priorities })

  const tasks: Task[] = []
  let characters = 0
  let total = 0
  // The most recently changed come first, so a page that can't hold them
  // all leaves out the oldest.
  for (let page = 1; tasks.length < MOST_TASKS && characters < MOST_CHARACTERS; page++) {
    const found = records.find("task", { filters, page, pageSize: PAGE_SIZE, sortField: "updatedAt", sortDirection: "desc" })
    total = found.total
    for (const record of found.records) {
      const { data, references } = record
      const task: Task = { title: data.subject, heading: headingOf.get(data.status)! }
      if (show.layout === "roadmap" && data.dueDate) task.month = data.dueDate.slice(0, 7)
      if (show.showDueDate && data.dueDate) task.dueDate = data.dueDate
      if (show.showPriority && data.priority) task.priority = data.priority[0].toUpperCase() + data.priority.slice(1)
      if (show.showInitiative && references.initiative) task.initiative = references.initiative.label
      if (show.showGroup && references.group) task.group = references.group.label
      if (show.showOwner && record.ownerName) task.owner = record.ownerName
      if (show.showNotes && data.notes) task.notes = shorten(data.notes)
      characters += JSON.stringify(task).length
      if (characters >= MOST_CHARACTERS) break
      tasks.push(task)
    }
    if (page * PAGE_SIZE >= total) break
  }
  // Soonest due first, then those with no date. It sorts by what the page
  // shows, so the order never gives away a date the tracker leaves out.
  const due = (t: Task) => t.dueDate ?? t.month ?? "9999"
  tasks.sort((a, b) => (due(a) < due(b) ? -1 : due(a) > due(b) ? 1 : a.title.localeCompare(b.title)))
  return {
    title: show.title,
    introduction: show.introduction ?? "",
    layout: show.layout === "roadmap" ? "roadmap" : "board",
    headings: [...new Set(statuses.map((s) => s.heading))],
    tasks,
    more: tasks.length < total,
  }
}

function shorten(text: string): string {
  return text.length > MOST_NOTES ? text.slice(0, MOST_NOTES).trimEnd() + "…" : text
}

// The start of a web address, without a path. Only this computer's own
// address may skip https, for trying the plugin out.
export function readAddress(text: string): string | null {
  const match = /^(https:\/\/[a-z0-9.-]+(:\d+)?|http:\/\/(localhost|127\.0\.0\.1)(:\d+)?)(\/.*)?$/i.exec(text.trim())
  return match ? match[1].toLowerCase() : null
}
