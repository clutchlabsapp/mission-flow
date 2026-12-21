import { records } from "mission-flow"

// Anyone can call this, so it gives out only each event's name and dates,
// and only events marked Active.
export const endpoints = {
  upcoming(request: any) {
    const wanted = Number.parseInt(request.query.limit ?? "", 10)
    const limit = Math.min(Math.max(wanted || 10, 1), 50)
    const page = records.find("initiative", {
      filters: [
        { field: "type", op: "eq", value: "event" },
        { field: "status", op: "eq", value: "active" },
        { field: "startDate", op: "nextDays", value: 365 },
      ],
      sortField: "startDate",
      sortDirection: "asc",
      pageSize: limit,
    })
    const events = page.records.map((r: any) => ({
      name: r.data.name,
      startDate: r.data.startDate,
      endDate: r.data.endDate ?? null,
    }))
    // Browsers keep the answer for five minutes, so a busy page calls less.
    return { headers: { "Cache-Control": "public, max-age=300" }, body: { events } }
  },
}
