// Run with: node --test src/lib/filenames.test.ts
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync } from 'node:fs';

// A module x.svelte.ts is imported as './x.svelte', which is also how the
// component X.svelte is named on a disk that ignores case: macOS and Windows.
// There the import finds the component, the build fails with "not exported",
// and Linux, where every build had been made, never notices. boards.svelte.ts
// beside Boards.svelte and recorder.svelte.ts beside Recorder.svelte did
// exactly that to the macOS build.
test('no two files here are the same name on a disk that ignores case', () => {
  const seen = new Map<string, string>();
  for (const f of readdirSync(new URL('.', import.meta.url))) {
    const as = f.replace(/\.svelte\.ts$/, '.svelte').replace(/\.ts$/, '').toLowerCase();
    assert.ok(!seen.has(as), `${f} and ${seen.get(as)} are one import on macOS and Windows`);
    seen.set(as, f);
  }
});
