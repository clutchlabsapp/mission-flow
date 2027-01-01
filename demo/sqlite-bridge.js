// The SQLite bridge the Go server's demo driver calls
// (server/internal/db/jssqlite). It wraps SQLite's official WebAssembly
// build, with every database kept in memory.
//
// installSQLiteBridge(sqlite3) puts globalThis.missionFlowSQLite in place:
//   open(name)              a handle for the database called name; the same
//                           name always gives the same database
//   run(handle, sql, args)  runs sql with args (JSON [[type, text], ...]) and
//                           answers JSON {columns, rows, changes, lastId}
// Values travel as [type, text] so 64-bit integers keep every digit.

export function installSQLiteBridge(sqlite3) {
  const { capi } = sqlite3;
  const byName = new Map();
  const handles = [];

  function open(name) {
    if (!byName.has(name)) {
      handles.push(new sqlite3.oo1.DB(':memory:', 'c'));
      byName.set(name, handles.length - 1);
    }
    return byName.get(name);
  }

  function toSQL([type, text]) {
    switch (type) {
      case 'null': return null;
      case 'integer': return BigInt(text);
      case 'real': return Number(text);
      case 'text': return text;
      case 'blob': return Uint8Array.from(atob(text), (c) => c.charCodeAt(0));
    }
    throw new Error(`cannot bind a value of type ${type}`);
  }

  function fromSQL(stmt, i) {
    switch (capi.sqlite3_column_type(stmt.pointer, i)) {
      case capi.SQLITE_NULL: return ['null', ''];
      case capi.SQLITE_INTEGER: return ['integer', String(capi.sqlite3_column_int64(stmt.pointer, i))];
      case capi.SQLITE_FLOAT: return ['real', String(stmt.get(i, capi.SQLITE_FLOAT))];
      case capi.SQLITE_BLOB: {
        const bytes = stmt.get(i, capi.SQLITE_BLOB);
        let binary = '';
        for (const b of bytes) binary += String.fromCharCode(b);
        return ['blob', btoa(binary)];
      }
      default: return ['text', stmt.get(i, capi.SQLITE_TEXT)];
    }
  }

  // binding is how args attach to sql. The server writes Postgres-style $1,
  // $2, which SQLite reads as names and numbers in the order they first
  // appear, so $7 before $5 would take the wrong value by position: those
  // are bound by name instead. Plain ? is bound by position.
  function binding(sql, args) {
    if (!args.length) return undefined;
    const numbered = sql.match(/\$\d+/g);
    if (!numbered) return args;
    const byName = {};
    for (const name of numbered) byName[name] = args[Number(name.slice(1)) - 1];
    return byName;
  }

  function run(handle, sql, argsJSON) {
    const db = handles[handle];
    const args = JSON.parse(argsJSON).map(toSQL);
    const columns = [];
    const rows = [];
    db.exec({
      sql,
      bind: binding(sql, args),
      rowMode: 'stmt',
      columnNames: columns,
      callback(stmt) {
        const row = [];
        for (let i = 0; i < stmt.columnCount; i++) row.push(fromSQL(stmt, i));
        rows.push(row);
      },
    });
    return JSON.stringify({
      columns,
      rows,
      changes: String(capi.sqlite3_changes64(db.pointer)),
      lastId: String(capi.sqlite3_last_insert_rowid(db.pointer)),
    });
  }

  globalThis.missionFlowSQLite = { open, run };
}
