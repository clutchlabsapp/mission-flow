// The page itself: one HTML file with its styles and script inside, which
// works from any website. It holds the address to ask and the tracker's id,
// never a task, so an old copy shows nothing once a tracker is unpublished.
import { TRACKER } from "./tracker"

const escape = (text: string) =>
  text.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]!)

export function fileName(title: string): string {
  const words = title.normalize("NFKD").replace(/[^A-Za-z0-9]+/g, "-").replace(/^-+|-+$/g, "").toLowerCase().slice(0, 60)
  return (words || "tracker") + ".html"
}

export function page(tracker: any): string {
  const site = tracker.data.siteAddress
  const address = `${site}/api/plugins/${TRACKER.split("__")[0]}/tasks?tracker=${tracker.id}`
  const title = escape(tracker.data.title)
  return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src ${escape(site)}; base-uri 'none'; form-action 'none'">
<title>${title}</title>
<style>${STYLE}</style>
</head>
<body>
<header>
<h1 id="title">${title}</h1>
<p id="introduction" hidden></p>
</header>
<main>
<p id="message" role="status">Loading…</p>
<div id="tasks"></div>
<p id="more" hidden>Only the most recent work is shown here.</p>
</main>
<noscript><p>This page needs JavaScript to show the work under way.</p></noscript>
<script>
const address = ${JSON.stringify(address).replace(/</g, "\\u003c")}
${SCRIPT}</script>
</body>
</html>
`
}

const STYLE = `
:root {
  color-scheme: light dark;
  --page: #f6f7f8; --card: #fff; --text: #1c2329; --quiet: #56616b; --line: #dce1e5; --accent: #1f6f78;
}
@media (prefers-color-scheme: dark) {
  :root { --page: #14181b; --card: #1e2428; --text: #e8ecef; --quiet: #a3aeb7; --line: #323b42; --accent: #6cc3cd; }
}
* { box-sizing: border-box; }
body {
  margin: 0; padding: 2rem clamp(1rem, 4vw, 3rem) 3rem; background: var(--page); color: var(--text);
  font: 1rem/1.5 system-ui, -apple-system, "Segoe UI", sans-serif; overflow-wrap: anywhere;
}
header { max-width: 44rem; margin-bottom: 2rem; }
h1 { margin: 0; font-size: clamp(1.5rem, 4vw, 2.1rem); line-height: 1.2; text-wrap: balance; }
#introduction { margin: .75rem 0 0; color: var(--quiet); white-space: pre-line; }
#message:empty { display: none; }
#more { color: var(--quiet); }
h2 { margin: 0 0 .75rem; font-size: 1.05rem; }
h2 span { margin-left: .4rem; color: var(--quiet); font-weight: 400; }
h3 { margin: 0; font-size: 1rem; font-weight: 600; }
ul { margin: 0; padding: 0; list-style: none; display: grid; gap: .6rem; }
li { padding: .75rem .9rem; background: var(--card); border: 1px solid var(--line); border-radius: .5rem; }
li p { margin: .4rem 0 0; font-size: .925rem; white-space: pre-line; }
dl { display: flex; flex-wrap: wrap; gap: .1rem 1rem; margin: .35rem 0 0; font-size: .875rem; color: var(--quiet); }
dl div { display: flex; gap: .3rem; }
dd { margin: 0; color: var(--text); }
.board { display: grid; gap: 1.5rem; align-items: start; }
.empty { margin: 0; color: var(--quiet); font-size: .925rem; }
.roadmap { max-width: 52rem; display: grid; gap: 2rem; }
.roadmap section { padding-left: 1.1rem; border-left: 3px solid var(--accent); }
@media (min-width: 48rem) {
  .board { grid-auto-flow: column; grid-auto-columns: minmax(15rem, 1fr); overflow-x: auto; }
}
`

// Every word from a task goes in as text, never as HTML. The script has no
// backticks or backslashes, so it can sit in this template as it is.
const SCRIPT = `
const at = (id) => document.getElementById(id)
const make = (tag, text, className) => {
  const element = document.createElement(tag)
  if (text) element.textContent = text
  if (className) element.className = className
  return element
}
// A date with no time is the same day everywhere, so it's read and shown in UTC.
const day = (text, options) => new Intl.DateTimeFormat(undefined, { ...options, timeZone: "UTC" }).format(new Date(text + "T00:00:00Z"))

function card(task, withStatus) {
  const item = make("li")
  item.append(make("h3", task.title))
  const details = [
    ["Status", withStatus && task.heading],
    ["Due", task.dueDate && day(task.dueDate, { day: "numeric", month: "short", year: "numeric" })],
    ["Priority", task.priority],
    ["Part of", task.initiative],
    ["Group", task.group],
    ["Assigned to", task.owner],
  ].filter((detail) => detail[1])
  if (details.length) {
    const list = make("dl")
    for (const [name, value] of details) {
      const pair = make("div")
      pair.append(make("dt", name + ":"), make("dd", value))
      list.append(pair)
    }
    item.append(list)
  }
  if (task.notes) item.append(make("p", task.notes))
  return item
}

function section(heading, tasks, withStatus) {
  const part = make("section")
  const title = make("h2", heading)
  title.append(make("span", String(tasks.length)))
  part.append(title)
  if (tasks.length) {
    const list = make("ul")
    list.append(...tasks.map((task) => card(task, withStatus)))
    part.append(list)
  } else {
    part.append(make("p", "Nothing here right now.", "empty"))
  }
  return part
}

function draw(tracker) {
  document.title = tracker.title
  at("title").textContent = tracker.title
  at("introduction").textContent = tracker.introduction
  at("introduction").hidden = !tracker.introduction
  at("more").hidden = !tracker.more
  at("message").textContent = tracker.tasks.length ? "" : "There's nothing to show yet. Please check back soon."
  if (!tracker.tasks.length) return
  const holder = at("tasks")
  holder.className = tracker.layout
  if (tracker.layout === "roadmap") {
    const months = [...new Set(tracker.tasks.map((task) => task.month || ""))].sort((a, b) => (a || "9999").localeCompare(b || "9999"))
    holder.append(...months.map((month) => section(month ? day(month + "-01", { month: "long", year: "numeric" }) : "No date yet",
      tracker.tasks.filter((task) => (task.month || "") === month), true)))
  } else {
    holder.append(...tracker.headings.map((heading) => section(heading, tracker.tasks.filter((task) => task.heading === heading), false)))
  }
}

fetch(address, { credentials: "omit" }).then(async (response) => {
  if (response.status === 404) at("message").textContent = "This page isn't available right now."
  else if (!response.ok) throw new Error("answered " + response.status)
  else draw(await response.json())
}).catch(() => { at("message").textContent = "We couldn't load this page. Please try again in a few minutes." })
`
