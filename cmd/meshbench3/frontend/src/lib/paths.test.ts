import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { leaf } from './paths.ts';

test('the last part of a path, on any system', () => {
  assert.equal(leaf('C:\\Users\\me\\hill-country.json'), 'hill-country.json');
  assert.equal(leaf('C:\\Users\\me/hill-country.json'), 'hill-country.json');
  assert.equal(leaf('/home/me/hill-country.json'), 'hill-country.json');
  assert.equal(leaf('/home/me/ground/'), 'ground');
  assert.equal(leaf('fixture-fife-strict'), 'fixture-fife-strict');
  assert.equal(leaf(''), '');
});

// Splitting on a slash alone shows a Windows user the whole path.
test('nothing else on the page takes a path apart by its slashes', () => {
  const src = new URL('..', import.meta.url);
  for (const f of readdirSync(src, { recursive: true }) as string[]) {
    if (!/\.(svelte|ts)$/.test(f) || f.endsWith('paths.test.ts')) continue;
    assert.ok(!readFileSync(new URL(f, src), 'utf8').includes("split('/')"), `${f} splits a path on '/': use leaf from paths.ts`);
  }
});
