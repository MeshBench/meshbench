import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';

const here = new URL('.', import.meta.url), root = new URL('../../../../../', here);
const read = (u: URL) => readFileSync(u, 'utf8');

// The session's own callbacks are in the manifest too, and refuse a window.
function callbacks(): Set<string> {
  const out = new Set<string>(), dir = new URL('internal/app/session/', root);
  for (const f of readdirSync(dir, { recursive: true }) as string[])
    if (f.endsWith('.go')) for (const [, v] of read(new URL(f.replaceAll('\\', '/'), dir)).matchAll(/HandleInternal\("([^"]+)"/g)) out.add(v);
  return out;
}

// A control names its command so that right-clicking it can copy the script
// line. One named a command that does not exist, and the menu did nothing;
// another called a callback, which the session refuses.
test('every command the window names is one it may give', () => {
  const known = JSON.parse(read(new URL('docs/verbs.json', root))).verbs, inside = callbacks();
  assert.ok(inside.size > 20);
  const wrong: string[] = [];
  const check = (f: string, name: string) => { if (!(name in known) || inside.has(name)) wrong.push(`${f}: ${name}`); };
  for (const f of readdirSync(here).filter(f => /\.(svelte|ts)$/.test(f) && !f.endsWith('.test.ts'))) {
    const src = read(new URL(f, here));
    for (const [, , attr] of src.matchAll(/\b(data-)?verb=("[^"]+"|\{[^}]+\})/g))
      for (const [, name] of attr.matchAll(/["']([a-z]+\.[a-z_0-9]+)["']/g)) check(f, name);
    for (const [, name] of src.matchAll(/\b(?:Do|act|call|run|openForm|doit)\((?:bench, )?'([a-z]+\.[a-z_0-9]+)'/g)) check(f, name);
  }
  assert.deepEqual([...new Set(wrong)], []);
});
