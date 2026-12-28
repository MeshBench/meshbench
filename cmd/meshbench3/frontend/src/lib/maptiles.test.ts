// Run with: node --test src/lib/maptiles.test.ts
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { Retries, WAITS } from './maptiles.ts';

function bench() {
  const due: (() => void)[] = [], waits: number[] = []; let lost = 0;
  const r = new Retries(n => { lost = n; }, (f, ms) => { due.push(f); waits.push(ms); });
  return { r, waits, tick: () => due.shift()?.(), lost: () => lost };
}

test('a tile that failed is asked for again, less often each time, and then given up on', () => {
  const b = bench(); let asked = 0;
  const fail = () => b.r.failed('base/7/1/2', () => { asked++; return true; });
  fail();
  for (let i = 0; i < WAITS.length; i++) { assert.equal(b.lost(), 0); b.tick(); fail(); }
  assert.equal(asked, WAITS.length);
  assert.deepEqual(b.waits, WAITS);
  assert.equal(b.lost(), 1);
  b.r.now();
  assert.equal(asked, WAITS.length + 1);
  assert.equal(b.lost(), 0);
});

test('one that arrives, or is no longer on the map, is forgotten', () => {
  const b = bench(); let asked = 0;
  b.r.failed('a', () => { asked++; return true; }); b.r.arrived('a'); b.tick();
  assert.equal(asked, 0);
  b.r.failed('b', () => { asked++; return false; }); b.tick(); b.r.now();
  assert.equal(asked, 1);
});

test('nothing is said about a square the map has moved away from', () => {
  const b = bench(); let here = true;
  for (let i = 0; i <= WAITS.length; i++) b.r.failed('a', () => true, () => here);
  assert.equal(b.lost(), 1);
  b.r.moved(); assert.equal(b.lost(), 1);
  here = false; b.r.moved(); assert.equal(b.lost(), 0);
});

test('the timer it uses unasked works in a browser, which refuses one called as a method', async () => {
  const real = globalThis.setTimeout; let at: unknown = 'not called';
  globalThis.setTimeout = function (this: unknown) { at = this; return 0; } as unknown as typeof setTimeout;
  try { new Retries(() => {}).failed('a', () => true); } finally { globalThis.setTimeout = real; }
  assert.ok(at === undefined || at === globalThis, 'called as a method');
});

// The map library has no public way to ask again for a failed tile without
// drawing it as loaded first, so its own is used. This says when it moves.
test('the map library still has the call that asks for a tile again', () => {
  const src = readFileSync(new URL('../../node_modules/maplibre-gl/src/tile/tile_manager.ts', import.meta.url), 'utf8');
  assert.match(src, /async _reloadTile\(id: string, state: TileState\)/);
  assert.match(src, /if \(tile\.state !== 'loading'\) \{\s*tile\.state = state;/);
});

// WebKit, which draws the page on Linux and macOS, hands back another tile's
// picture about once in a thousand where tiles are decoded off the page.
test('the map reads its tiles as plain pictures', () => {
  const map = readFileSync(new URL('./MapView.svelte', import.meta.url), 'utf8');
  assert.match(map, /refreshExpiredTiles: false/);
  const lib = readFileSync(new URL('../../node_modules/maplibre-gl/src/util/image_request.ts', import.meta.url), 'utf8');
  assert.match(lib, /canUseHTMLImageElement = supportImageRefresh === false/);
});
