// Panels that read more than the view carries: a slice of the snapshot,
// fetched while the panel is on screen and dropped when it is not.
import { Dialogs } from '@wailsio/runtime';
import { B } from './api';
import { F } from './files.svelte';

// poll asks for one part now and every ms after, until the returned stop is
// called. Use it inside an $effect so leaving the panel stops the asking.
export function poll(name: string, ms: number, got: (v: any) => void) {
  let live = true;
  const tick = async () => { if (!live) return; try { got(await B.Part(name)); } catch { /* the next tick tries again */ } };
  tick();
  const t = setInterval(tick, ms);
  return () => { live = false; clearInterval(t); };
}

// pickSave asks where to write a file. The desktop app uses the system's own
// save dialog; a browser has none, so it asks for a path in a box instead.
export async function pickSave(title: string, filename: string, pattern: string): Promise<string> {
  try {
    const p = await Dialogs.SaveFile({ Title: title, Filename: filename, Filters: [{ DisplayName: pattern, Pattern: pattern }], CanCreateDirectories: true });
    if (typeof p === 'string') return p;
  } catch { /* no system dialog here: ask in the page */ }
  return new Promise(res => {
    F.ask = { kind: 'name', title, note: 'The full path to write to.', value: `/tmp/${filename}`, then: async (v: string) => res(v) };
  });
}

// pickOpen is pickSave's twin, for a file to read.
export async function pickOpen(title: string, pattern: string): Promise<string> {
  try {
    const p = await Dialogs.OpenFile({ Title: title, Filters: [{ DisplayName: pattern, Pattern: pattern }] });
    if (typeof p === 'string') return p;
  } catch { /* as above */ }
  return new Promise(res => {
    F.ask = { kind: 'name', title, note: 'The full path of the file.', value: '', then: async (v: string) => res(v) };
  });
}

// clockOf is a simulated time as the tables show it; zero is never.
export function clockOf(ms: number) {
  if (!ms) return 'never';
  const s = Math.floor(ms / 1000);
  return `${String(Math.floor(s / 3600)).padStart(2, '0')}:${String(Math.floor(s / 60) % 60).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`;
}
