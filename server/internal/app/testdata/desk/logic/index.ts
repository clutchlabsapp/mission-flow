// A small plugin for the tests, with one public endpoint and two that need a
// token. read and write run the same code: only the manifest lets write add.
import { records } from "mission-flow"

function desk(request: any) {
  let asked: any
  try {
    asked = JSON.parse(request.body)
  } catch {
    return { status: 400, body: "Send JSON" }
  }
  const { search, task } = asked
  try {
    if (task) return { body: { id: records.create("task", { ...task, status: "open" }).id } }
    if (search) return { body: { ids: records.find("person", { search }).records.map((r: any) => r.id) } }
  } catch (e: any) {
    return { body: { isError: true, message: e.message } }
  }
  return { status: 202 }
}

export const endpoints = {
  upcoming() {
    const found = records.find("initiative", { filters: [
      { field: "type", op: "eq", value: "event" },
      { field: "status", op: "eq", value: "active" },
    ] })
    return {
      headers: { "Cache-Control": "public, max-age=300" },
      body: { events: found.records.map((r: any) => ({ name: r.data.name, startDate: r.data.startDate })) },
    }
  },
  read: desk,
  write: desk,
}

// Public pages: one drawn from MissionFlow's parts, one from the plugin's own
// HTML, which tries what a hostile page would.
export const pages = {
  events(request: any) {
    if (request.query.missing) return { title: "Gone", status: 404, parts: [{ type: "text", text: "No such event" }] }
    try {
      records.create("task", { name: "Written by a page" })
    } catch (e: any) {
      var refused = e.message
    }
    const found = records.find("initiative", { filters: [{ field: "status", op: "eq", value: "active" }] })
    return {
      title: "Events",
      parts: [
        { type: "heading", text: "Coming up" },
        { type: "table", columns: [{ key: "name", label: "Name" }], rows: found.records.map((r: any) => ({ name: r.data.name })) },
        { type: "text", text: refused ? "Writing was refused" : "Writing worked" },
      ],
    }
  },
  story() {
    return { title: "Our story", html: '<h1>{{.name}}</h1><p onclick="steal()">Hi</p><script>fetch("/api/records/person")</script>', data: { name: "<b>Desk</b>" } }
  },
}
