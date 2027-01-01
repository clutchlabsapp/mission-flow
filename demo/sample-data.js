// Fills the demo's new database with made-up records (sample-data.json), so a
// visitor has people, groups and gifts to look at. Each record goes through
// the API, as if typed in, so validation rules and formulas apply as usual.
//
// Each entry is a record, {object, key, data}, or anything else the API
// makes, {post, key, body}, such as a view, a dashboard or a home page. A
// value "@key" anywhere in it is the id of what was made with that key, and
// {"$days": n} is the date n days from today, so the data stays recent.

function isoDate(daysFromToday) {
  const d = new Date();
  d.setDate(d.getDate() + daysFromToday);
  return d.toISOString().slice(0, 10);
}

export async function loadSampleData(serve, origin, rows) {
  const ids = new Map();
  const resolve = (value) => {
    if (typeof value === 'string' && value.startsWith('@')) return ids.get(value.slice(1)) ?? null;
    if (Array.isArray(value)) return value.map(resolve);
    if (value && typeof value === 'object') {
      if ('$days' in value) return isoDate(value.$days);
      return Object.fromEntries(Object.entries(value).map(([k, v]) => [k, resolve(v)]));
    }
    return value;
  };
  const encoder = new TextEncoder();
  const decoder = new TextDecoder();
  let failed = 0;
  for (const row of rows) {
    const address = row.post ?? `/api/records/${row.object}`;
    const body = row.post ? resolve(row.body) : { data: resolve(row.data) };
    const answer = await serve('POST', `${origin}${address}`,
      [['Content-Type', 'application/json']], encoder.encode(JSON.stringify(body)));
    const reply = decoder.decode(answer.body);
    if (answer.status !== 200) {
      failed++;
      console.warn(`sample ${address} ${row.key ?? ''} was refused (${answer.status}): ${reply.slice(0, 200)}`);
      continue;
    }
    if (row.key) ids.set(row.key, JSON.parse(reply).id);
  }
  return failed;
}
