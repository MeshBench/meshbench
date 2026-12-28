import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

// The session refuses a detail outside 64 to 4096, so no choice may be.
test('every detail offered is one the session takes', () => {
  const src = readFileSync(new URL('./coverage.svelte.ts', import.meta.url), 'utf8');
  const cells = [...src.match(/DETAIL: .*= (\[\[.*\]\]);/)![1].matchAll(/\[(\d+),/g)].map(m => Number(m[1]));
  assert.ok(cells.length > 4);
  for (const c of cells) assert.ok(c >= 64 && c <= 4096, String(c));
});
// A picture made for a dark ground, laid over the maps, was a grey sheet.
test('the hills are drawn from heights on every map', () => {
  const src = readFileSync(new URL('./basemap.svelte.ts', import.meta.url), 'utf8');
  assert.match(src, /type: 'hillshade'/);
  assert.doesNotMatch(src, /World_Hillshade/);
});
// Hiding did nothing: the effect asked whether there was a picture before it
// read the switch, so with none at first it never watched the switch at all.
test('hiding coverage is watched before there is any', () => {
  const src = readFileSync(new URL('./MapView.svelte', import.meta.url), 'utf8');
  assert.match(src, /\$effect\(\(\) => \{ const on = layers\.Coverage; if \(ready\)/);
});
// The outline is there to be asked for: over a whole country it was the
// loudest thing on the map.
test('the study area outline starts off', () => {
  const src = readFileSync(new URL('./maptool.svelte.ts', import.meta.url), 'utf8');
  assert.match(src, /'Study area': false/);
});
