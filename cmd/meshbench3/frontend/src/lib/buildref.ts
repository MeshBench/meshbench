// Following a branch or pull request build to its end. The session fetches
// one commit and builds it (firmware.build_ref) under a single job that says
// which step it is on, and answers the outcome in firmware.build_result.
import type { Client } from './downloads.svelte';

export type Built = { ok: boolean; reason?: string; tail?: string[]; log?: string };

export async function followBuild(c: Client, checkout: string, step: (s: string) => void): Promise<Built> {
  for (let t = 0; t < 1800; t++) {
    await new Promise(res => setTimeout(res, 1000));
    // A job is keyed either way, depending on which session sent it.
    const jobs = ((await c.Part('jobs').catch((): null => null)) ?? []) as any[];
    const j = jobs.find(x => (x.id ?? x.ID) === 'firmware-build');
    // The last try's row stays in the list, saying how that one ended.
    if (j && !(j.Finished ?? j.finished)) step(j.What ?? j.what ?? '');
    const v = (await c.Do('firmware.build_result', {})).value as any;
    if (v && 'ok' in v && v.source === checkout) return v;
  }
  return { ok: false, reason: 'no answer in half an hour' };
}

// buildLog is the whole of the last build's output, empty when the fetch
// stopped before anything was built.
export async function buildLog(c: Client): Promise<string> {
  return ((await c.Do('firmware.build_result', { full: 'true' })).value as any)?.text ?? '';
}
