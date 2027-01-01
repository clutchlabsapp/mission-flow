// Fills the demo's new database with made-up records (sample-data.json), so a
// visitor has people, groups and gifts to look at. Each record goes through
// the API, as if typed in, so validation rules and formulas apply as usual.
//
// In sample-data.json a value "@key" is the id of the record with that key,
// and {"$days": n} is the date n days from today, so the data stays recent.

function isoDate(daysFromToday) {
  const d = new Date();
  d.setDate(d.getDate() + daysFromToday);
  return d.toISOString().slice(0, 10);
}

export async function loadSampleData(serve, origin, rows) {
  const ids = new Map();
  const resolve = (value) => {
    if (typeof value === 'string' && value.startsWith('@')) return ids.get(value.slice(1)) ?? null;
    if (value && typeof value === 'object' && '$days' in value) return isoDate(value.$days);
    return value;
  };
  const encoder = new TextEncoder();
  const decoder = new TextDecoder();
  let failed = 0;
  for (const row of rows) {
    const data = Object.fromEntries(Object.entries(row.data).map(([k, v]) => [k, resolve(v)]));
    const answer = await serve('POST', `${origin}/api/records/${row.object}`,
      [['Content-Type', 'application/json']], encoder.encode(JSON.stringify({ data })));
    const body = decoder.decode(answer.body);
    if (answer.status !== 200) {
      failed++;
      console.warn(`sample ${row.object} ${row.key ?? ''} was refused (${answer.status}): ${body.slice(0, 200)}`);
      continue;
    }
    if (row.key) ids.set(row.key, JSON.parse(body).id);
  }
  return failed;
}
