// The session's history written as the Python that would do it again.

// py is a value from the session as Python writes it.
export function py(v: unknown): string {
  if (v === null || v === undefined) return 'None';
  if (v === true) return 'True';
  if (v === false) return 'False';
  if (Array.isArray(v)) return `[${v.map(py).join(', ')}]`;
  if (typeof v === 'object') return `{${Object.entries(v).map(([k, x]) => `${JSON.stringify(k)}: ${py(x)}`).join(', ')}}`;
  return JSON.stringify(v);
}

// line is one call, or a comment where its parameters were too long to keep:
// a script that ran it without them would do something else.
export function line(r: { verb: string; params?: boolean; call?: unknown }): string {
  if (r.params && r.call === undefined) return `# ${r.verb}: what it was given was too long to keep`;
  return `wb.call(${JSON.stringify(r.verb)}${r.params ? ', ' + py(r.call) : ''})`;
}
