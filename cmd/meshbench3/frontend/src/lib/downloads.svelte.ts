// One firmware download, followed by its job rather than guessed at. The
// session reports bytes as they arrive and says why a download stopped; the
// buttons used to show "Downloading…" until the library happened to list the
// file, so a failed fetch looked like one stuck for five minutes.
import { B, BB } from './api';

export type Dl = { done: number; total: number; failed: boolean; finished: boolean; what: string };
type Job = Dl & { id: string };

// DL is keyed by what is being fetched, so two buttons asking for the same
// build show the same bar, and a bar exists before the session has answered.
export const DL = $state<Record<string, Dl>>({});
export const dlKey = (role: string, version: string, board = '') => `${role}|${version}|${board}`;

// Client is either session's bindings: the Field's or the breadboard's.
export type Client = { Do: (v: string, p: Record<string, string>) => Promise<any>; Part: (name: string) => Promise<any> };
const client: Record<'field' | 'board', Client> = { field: B, board: BB };

// download fetches one firmware build on the Field's or the breadboard's
// session and resolves when its job finishes, ok when the file is here.
export function download(on: 'field' | 'board', role: string, version: string, board = '') {
  return fetchFor(client[on], 'firmware.download', { role, version, ...(board ? { board } : {}) }, dlKey(role, version, board));
}

// fetchFor runs any verb that answers with a download job, and keeps DL[k]
// as that job stands: bytes while it runs, the reason when it fails.
export async function fetchFor(c: Client, verb: string, params: Record<string, string>, k: string): Promise<{ ok: boolean; said: string }> {
  DL[k] = { done: 0, total: 0, failed: false, finished: false, what: 'starting' };
  const r = await c.Do(verb, params);
  const id = (r?.value as any)?.job as string | undefined;
  const stop = (ok: boolean, what: string) => { DL[k] = { ...DL[k], finished: true, failed: !ok, what }; return { ok, said: what }; };
  if (!r?.ok) return stop(false, r?.said ?? 'refused');
  // A verb with no job has finished by the time it answers.
  if (!id) return stop(true, r.said);
  // Ten minutes in all, so a session that loses the job does not hold the
  // bar for ever.
  let seen = false;
  for (let t = 0; t < 600; t++) {
    await new Promise(res => setTimeout(res, 1000));
    const jobs = ((await c.Part('jobs').catch((): null => null)) ?? []) as Job[];
    const j = jobs.find(x => x.id === id);
    // A job some verbs end by dropping rather than finishing: gone after it
    // was seen is over. Whether it worked is the caller's next read to say.
    if (!j) { if (seen) return stop(true, r.said); continue; }
    seen = true;
    DL[k] = { done: j.done, total: j.total, failed: j.failed, finished: j.finished, what: j.what };
    if (j.finished) return { ok: !j.failed, said: j.what };
  }
  return stop(false, 'no word from the download for ten minutes');
}

export const kB = (k: number) => (k >= 1024 ? `${(k / 1024).toFixed(1)} MB` : `${k} kB`);
