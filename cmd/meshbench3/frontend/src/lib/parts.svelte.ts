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
    F.ask = { kind: 'name', title, label: 'File', note: 'This computer has no file dialog MeshBench can use, so give the whole path to write to.', value: filename, then: async (v: string) => res(v) };
  });
}

// pickOpen is pickSave's twin, for a file to read.
export async function pickOpen(title: string, pattern: string): Promise<string> {
  try {
    const p = await Dialogs.OpenFile({ Title: title, Filters: [{ DisplayName: pattern, Pattern: pattern }] });
    if (typeof p === 'string') return p;
  } catch { /* as above */ }
  return new Promise(res => {
    F.ask = { kind: 'name', title, label: 'File', yes: 'Open', note: 'This computer has no file dialog MeshBench can use, so give the whole path of the file.', value: '', then: async (v: string) => res(v) };
  });
}

// pickBuilds asks for firmware files, several at once, or for a folder of
// them; the fallback, where the system has no dialog, takes one path.
export async function pickBuilds(folder: boolean): Promise<string[]> {
  try {
    const p: unknown = await Dialogs.OpenFile({
      Title: folder ? 'Import a folder of builds' : 'Import your own builds',
      CanChooseFiles: !folder, CanChooseDirectories: folder, AllowsMultipleSelection: !folder,
      Filters: folder ? [] : [{ DisplayName: 'Firmware (.uf2, .bin, .hex, .elf, .zip, programs)', Pattern: '*' }],
    } as any);
    if (Array.isArray(p)) return p as string[];
    if (typeof p === 'string') return p ? [p] : [];
  } catch { /* as above */ }
  const one = await pickOpen(folder ? 'Import a folder of builds' : 'Import your own builds', '*');
  return one ? [one] : [];
}

// pickFolder asks for a folder, to keep things in.
export async function pickFolder(title: string, now = ''): Promise<string> {
  try {
    const p: unknown = await Dialogs.OpenFile({ Title: title, CanChooseFiles: false, CanChooseDirectories: true, CanCreateDirectories: true } as any);
    if (typeof p === 'string') return p;
    if (Array.isArray(p)) return p[0] ?? '';
  } catch { /* as above */ }
  return new Promise(res => {
    F.ask = { kind: 'name', title, label: 'Folder', yes: 'Use it', note: 'This computer has no folder dialog MeshBench can use, so give the whole path.', value: now, then: async (v: string) => res(v) };
  });
}

// clockOf is a simulated time as the tables show it; zero is never.
export function clockOf(ms: number) {
  if (!ms) return 'never';
  const s = Math.floor(ms / 1000);
  return `${String(Math.floor(s / 3600)).padStart(2, '0')}:${String(Math.floor(s / 60) % 60).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`;
}

// whyNoFirmware says what stands between this Field and a node running real
// firmware, in the order a person would have to deal with it.
export async function whyNoFirmware(playing: boolean): Promise<string> {
  const k = await B.Ask('sim.kind', {});
  if (!((k.value as any)?.real ?? true)) return 'Needs a node running firmware. This network runs on the channel only: press the Channel only chip, choose Real firmware, then press Play.';
  const n = await B.Ask('firmware.needed', {});
  const missing = (((n.value as any)?.roles ?? []) as { nodes: number }[]).reduce((a, r) => a + r.nodes, 0);
  if (missing) return `Needs a node running firmware, and ${missing} ${missing === 1 ? 'node has' : 'nodes have'} no build to run yet. Start offers to download them, and so does Play.`;
  if (!playing) return 'Needs a node running firmware. Press Play to start it.';
  const f = await B.Ask('firmware.state', {});
  return (f.value as any)?.starting ? 'The firmware is starting; this fills in when a node is up.'
    : 'Real firmware starts at the next Play, and this run was already playing: pause, then press Play again.';
}
