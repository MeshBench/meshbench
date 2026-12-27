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

export type Entry = { verb: string; params?: boolean; call?: unknown; err?: string; now_ms?: number; playing?: boolean };

// What a node is told. These take at_ms, the moment in the run to say it.
const told = /^(console\.(type|cli)|companion\.(connect|reconnect|send|advert|add_channel|scope|refresh|raw|configure|cli|dm))$/;
const ms = (n: number) => `timedelta(milliseconds=${n})`;
// wait_started settles the clock itself, so the settling that followed is not done twice.
const settles = (r?: Entry) => r?.verb === 'sim.settle' && !r.params;
const moving = (r: Entry) => !!r.playing && told.test(r.verb);

// script is the whole history, waiting where the person waited. The calls on
// their own answer at once, so one after another they said everything in the
// first instant of the run. What a node was told during a run is placed at the
// moment it was told, before the clock starts, so no speed can overtake it.
export function script(entries: Entry[]): string {
  const rows = entries.filter(r => !r.err && r.verb !== 'session.start'), out: string[] = [];
  let waited = -1;
  for (let i = 0; i < rows.length; i++) {
    const r = rows[i], at = r.now_ms ?? 0;
    if (r.verb === 'firmware.start') { out.push('wb.wait_idle()', line(r), 'wb.firmware.wait_started()'); if (settles(rows[i + 1])) i++; continue; }
    const length = r.verb === 'sim.play' ? Infinity : r.verb === 'sim.run' ? Number((r.call as { for_ms?: number })?.for_ms ?? r.call ?? 10000) : 0;
    if (moving(r)) { out.push(placed(r)); continue; }
    if (r.playing && at !== waited) { out.push(`wb.sim.wait_until(${ms(at)})`); waited = at; }
    if (!length || r.playing) { out.push(line(r)); continue; }
    waited = at;
    let n = i + 1;
    while (n < rows.length && moving(rows[n])) out.push(placed(rows[n++]));
    i = n - 1;
    const next = rows[n], until = next ? (next.now_ms ?? 0) : at;
    if (next?.verb === 'sim.pause' && until > at) { out.push(`wb.sim.run(${ms(until - at)})`); i = n; }
    else if (length < Infinity && (!next || !next.playing)) out.push(`wb.sim.run(${ms(length)})`);
    else out.push(line(r));
  }
  return ['from datetime import timedelta', '', 'from meshbench import Workbench', '', 'wb = Workbench.attach()', ...out].join('\n') + '\n';
}

function placed(r: Entry): string {
  const c = r.call;
  if (!c || typeof c !== 'object' || Array.isArray(c) || 'at_ms' in c) return line(r);
  return line({ ...r, call: { ...c, at_ms: r.now_ms } });
}
