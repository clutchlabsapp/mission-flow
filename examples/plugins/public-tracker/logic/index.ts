// Public Tracker: pages that show tasks to anyone. A tracker record says
// which tasks and details to show, the screen makes its page as a file, and
// the page asks the endpoint for the tasks each time someone opens it.
import { files, records, ValidationError } from "mission-flow"
import { fileName, page } from "./page"
import { contents, readAddress, readStatuses, TRACKER } from "./tracker"

export function beforeSave(record: any) {
  const errors: { field: string; message: string }[] = []
  const changes: Record<string, unknown> = {}

  const statuses = readStatuses(record.data.statuses)
  const values = statuses.map((s) => s.value)
  if (values.includes("")) {
    errors.push({ field: "statuses", message: "Start each line with a task status, such as Open: Planned" })
  } else if (new Set(values).size < values.length) {
    errors.push({ field: "statuses", message: "List each status once" })
  }

  if (record.data.siteAddress?.trim()) {
    const address = readAddress(record.data.siteAddress)
    if (address) changes.siteAddress = address
    else errors.push({ field: "siteAddress", message: "Enter an address that starts with https://, such as https://missionflow.example.org" })
  } else {
    const others = records.find(TRACKER, { filters: [{ field: "siteAddress", op: "notNull" }], sortField: "updatedAt",
      sortDirection: "desc", pageSize: 1 })
    if (others.records.length) changes.siteAddress = others.records[0].data.siteAddress
  }
  if (errors.length) throw new ValidationError(errors)
  return { changes }
}

const ID = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i

export const endpoints = {
  // Anyone can call this. A tracker that isn't published answers just as
  // one that doesn't exist, so nobody can tell which it is.
  tasks(request: any) {
    const id = request.query.tracker ?? ""
    const found = ID.test(id) ? records.find(TRACKER, { filters: [{ field: "id", op: "eq", value: id }], pageSize: 1 }).records : []
    if (!found.length || found[0].data.published !== true) return { status: 404, body: { error: "not found" } }
    return { headers: { "Cache-Control": "public, max-age=60" }, body: contents(found[0]) }
  },
}

export const screens = {
  pages: {
    render(state: any) {
      const all = records.find(TRACKER, { sortField: "title", pageSize: 200 }).records
      if (!all.length) {
        return [
          { type: "text", text: "A tracker is a web page that shows some of your tasks to anyone who opens it. Add one, then come back here to make its page." },
          { type: "link", object: TRACKER, text: "Go to Trackers" },
        ]
      }
      const tracker = all.find((t: any) => t.id === state?.tracker)
      const picker = { type: "select", name: "tracker", label: "Tracker", value: tracker?.id ?? "", onChange: "pick",
        options: [{ value: "", label: "Choose a tracker" }, ...all.map((t: any) => ({ value: t.id, label: t.data.title }))] }
      return tracker ? [picker, ...describe(tracker, state.made)] : [picker]
    },
    pick: (_: any, event: any) => ({ tracker: event.value }),
    make(state: any) {
      const tracker = records.get(TRACKER, state.tracker)
      if (!tracker.data.siteAddress) return state
      const file = files.create({ filename: fileName(tracker.data.title), contentType: "text/html", content: page(tracker) })
      return { tracker: tracker.id, made: files.attach(TRACKER, tracker.id, file).attached ? file.filename : "" }
    },
  },
}

function describe(tracker: any, made: string | undefined) {
  const { tasks, more } = contents(tracker)
  const open = { type: "link", object: TRACKER, id: tracker.id, text: `Open ${tracker.data.title}` }
  const view: any[] = []
  if (made) {
    view.push({ type: "alert", tone: "success", title: "The page is ready.",
      text: `Open the tracker, download ${made} from its files, and put it on your website. If the page can't load its tasks, turn on this plugin's endpoint under Setup › Plugins.` })
  } else if (made === "") {
    view.push({ type: "alert", tone: "danger", text: "The page is larger than the files MissionFlow allows, so it wasn't saved." })
  }
  if (!tracker.data.published) {
    view.push({ type: "alert", tone: "warning", title: "Not published.",
      text: "The page says it isn't available until you select Published on the tracker." })
  }
  if (tracker.data.siteAddress) view.push({ type: "button", label: "Make the page", tone: "primary", onClick: "make" })
  else view.push({ type: "alert", tone: "warning", text: "Fill in MissionFlow address on the tracker first. The page gets its tasks from there." })
  view.push(open, { type: "heading", text: "What anyone with the page can see" })
  if (more) view.push({ type: "text", tone: "muted", text: "This tracker picks more tasks than a page can hold. The ones changed longest ago are left out." })
  const columns = [["title", "Task"], ["heading", "Status"], ["month", "Month"], ["dueDate", "Due"], ["priority", "Priority"],
    ["initiative", "Initiative"], ["group", "Group"], ["owner", "Assigned to"], ["notes", "Notes"]]
    .filter(([key]) => key === "title" || key === "heading" || tasks.some((t: any) => t[key]))
  view.push({ type: "table", columns: columns.map(([key, label]) => ({ key, label })), rows: tasks.slice(0, 200),
    empty: "No tasks match this tracker yet." })
  if (tasks.length > 200) view.push({ type: "text", tone: "muted", text: `And ${tasks.length - 200} more.` })
  return view
}
