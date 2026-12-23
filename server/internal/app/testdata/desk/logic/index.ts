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
