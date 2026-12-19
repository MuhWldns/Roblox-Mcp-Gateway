// Install the Worker binding before starting Go. D1 owns transaction boundaries.
export function installD1(db) {
  const prepare = (sql, args) => db.prepare(sql).bind(...args.map(value =>
    value instanceof Uint8Array ? value.buffer.slice(value.byteOffset, value.byteOffset + value.byteLength) : value));
  globalThis.robloxkitD1Query = async (sql, args, mode) => {
    const statement = prepare(sql, args);
    if (mode === "query") {
      const rows = await statement.raw({ columnNames: true });
      return { columns: rows.shift() ?? [], rows: rows.map(row => row.map(value =>
        Array.isArray(value) ? Uint8Array.from(value) : value)) };
    }
    const result = await statement.run();
    return { changes: result.meta.changes ?? 0, lastRowId: result.meta.last_row_id ?? 0 };
  };
  globalThis.robloxkitD1Batch = async statements => {
    const results = await db.batch(statements.map(item => prepare(item.sql, item.args)));
    return results.map(result => ({ changes: result.meta.changes ?? 0, lastRowId: result.meta.last_row_id ?? 0 }));
  };
}
