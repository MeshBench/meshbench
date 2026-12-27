// Open, save, close and quit: the File menu's half of the window. Each bench
// is a session of its own; closing one stops every node on it.
import type { Build } from './fwwords';
import { leaf } from './paths';
import { Dialogs } from '@wailsio/runtime';
import { B, BB } from './api';
import { D, S, forgetFollowed, toast } from './store.svelte';
import { forget } from './board.svelte';

export type Ask =
  | { kind: 'name'; title: string; note: string; value: string; label?: string; yes?: string; blank?: boolean; then: (name: string) => Promise<void> }
  | { kind: 'sure'; title: string; body: string; yes: string; no?: string; then: (yes: boolean | null) => Promise<void> }
  | { kind: 'confirm'; title: string; body: string; then: (save: boolean) => Promise<void> };

// Choose is who a build is being looked for: the device and the role the page
// opens on, and what puts one on them. `use` answers what went wrong, or ''.
export type Choose = { who: string; device: string; role: string; only: boolean; use: (b: Build) => Promise<string> };

export const F = $state({
  open: false, chooser: false, keys: false, ask: null as null | Ask, board: false,
  mine: [] as string[], shipped: [] as string[], dir: '', shown: '',
  // look has the Firmware page ask for releases as it opens: somebody pressed a
  // button for a build that is not here.
  look: false,
  // choose is the node the Firmware page was opened from to find a build for.
  choose: null as null | Choose,
  system: '' as '' | 'sim' | 'boot' | 'map' | 'firmware' | 'ui' | 'machine' | 'resources' | 'help' | 'licences' | 'history',
});

// sure asks before something that cannot be taken back, and answers whether
// the person said yes. Closing the question is a no.
// With a third choice, `no` names the button that answers false, and closing
// the question answers null: it decides nothing.
export function sure(title: string, body: string, yes: string, no?: string): Promise<boolean | null> {
  return new Promise(done => { F.ask = { kind: 'sure', title, body, yes, no, then: async v => done(v) }; });
}

export const fieldOpen = () => !!D.view && !D.view.closed;

// title is a network's name as people say it: fixture-fife-strict reads as
// Fife strict.
export function title(p: string) {
  const b = leaf(p || 'Untitled').replace(/\.json$/, '').replace(/^fixture-/, '').replace(/-/g, ' ');
  return b[0].toUpperCase() + b.slice(1);
}

export async function listProjects() {
  const p = await B.Projects();
  F.mine = p.mine ?? []; F.shipped = p.shipped ?? []; F.dir = p.dir; F.shown = p.shown;
}

// openNet loads a network onto the Field. With unsaved changes on it, it asks
// first rather than dropping them.
// mine is the path of one of the person's own saved networks.
export const mine = (p: string) => `${F.dir}/${p}.json`;

// A network opened while another is open goes beside it, in a tab of its
// own, so nothing has to be saved first and the first keeps running.
export async function openNet(name: string) {
  F.open = false;
  const r = fieldOpen() ? await B.OpenBeside(name) : await B.Open(name);
  toast(r.ok ? `Opened ${title(name)}` : r.said);
  if (r.ok) { forgetSelection(); S.lens = 'map'; S.home = false; }
}

// forgetSelection clears what was picked on the last network, whose node
// numbers mean nothing on another.
export function forgetSelection() { forgetFollowed(); D.nodes = []; D.links = []; S.pulses = []; S.sel = { kind: 'none' }; S.multi = []; }

// switchField brings a Field open behind to the front.
export async function switchField(i: number) {
  const r = await B.SwitchField(i);
  if (!r.ok) return toast(r.said);
  forgetSelection(); S.lens = 'map';
}

// closeParked closes a Field that is not in front. One with unsaved changes
// is brought forward first, so the question about saving is asked of the
// network on screen.
export async function closeParked(i: number, dirty: boolean) {
  if (dirty) { await switchField(i); return closeField(); }
  const r = await B.CloseParked(i);
  toast(r.said);
}

export async function openElsewhere() {
  F.open = false;
  const p = await Dialogs.OpenFile({ Title: 'Open a network', Filters: [{ DisplayName: 'MeshBench network', Pattern: '*.json' }] });
  if (typeof p === 'string' && p) await openNet(p);
}

// save writes straight away when the network has a name of its own; a
// shipped one is never overwritten, so it asks.
export async function save(as = false) {
  if (S.lens === 'bench' && F.board) return (await import('./savedboards.svelte')).saveBoard(as);
  if (!fieldOpen()) return toast('Nothing is open to save');
  if (!as) {
    const r = await B.Save('');
    if (r.ok) return toast(r.said);
    if (!r.missing?.length) return elsewhere(r.said);
  }
  return new Promise<void>(done => {
    F.ask = { kind: 'name', title: as ? 'Save as' : `Save ${title(D.project)}`, value: suggest(), note: `Saved with your other networks, in ${F.shown || 'your MeshBench folder'}`,
      then: async name => {
        await listProjects();
        // Its own name again is an ordinary save.
        if (F.mine.includes(name) && name !== D.view?.name && !(await sure(`Replace ${name}?`, `You already have a network called ${name}. Saving this one under the same name loses it.`, 'Replace it'))) return done();
        const r = await B.Save(name); done(); if (r.ok) toast(r.said); else await elsewhere(r.said, name);
      } };
  });
}

// elsewhere offers another folder when the usual one would not take it: a full
// or read-only disk is no reason to lose the network.
async function elsewhere(why: string, name = suggest()) {
  if (!(await sure('It was not saved', why, 'Save it somewhere else'))) return;
  const { pickSave } = await import('./parts.svelte');
  const path = await pickSave('Save the network', `${name}.json`, '*.json');
  if (path) toast((await B.SaveTo(path)).said);
}

// saveCopy writes the network to a file of the person's choosing, to send to
// somebody or keep beside their code. The network open stays the one it was,
// saved or not.
export async function saveCopy() {
  const { pickSave } = await import('./parts.svelte');
  const path = await pickSave('Save a copy', `${suggest()}.json`, '*.json');
  if (!path) return;
  const r = await B.Ask('project.copy', { path });
  toast(r.ok ? `Saved a copy as ${path}` : r.said);
}

// again puts the run back to its start, asking first when there is a run to
// lose: with a mesh up, that is every node stopped and started.
export async function again(api: { Do: (v: string, p: any) => Promise<{ ok: boolean; said: string }> }, t: number, nodes: number) {
  if (t > 0 && !(await sure('Start the run again?', `The clock goes back to 00:00:00 and ${nodes === 1 ? 'the node starts' : `all ${nodes} nodes start`} fresh. The network stays; scheduled sends are cleared.`, 'Start again'))) return;
  toast((await api.Do('sim.reset', {})).said);
}

function suggest() {
  const n = D.view?.name || title(D.project).toLowerCase().replace(/\s+/g, '-');
  return F.mine.includes(n) ? `${n}-2` : n;
}

export function saveRun() {
  const t = D.view ? clock(D.view.now / 1000) : '';
  F.ask = { kind: 'name', title: "Save this run's numbers", value: `${title(D.project)} at ${t}`,
    note: `Keeps sent, heard, delivered and airtime per node as they stand at ${t}, so a later run can be put beside it.`,
    then: async name => { const r = await B.SaveRun(name); toast(r.said); } };
}

// keepFirst asks before something that would lose unsaved changes, and does
// it after a save or without one, as the person says.
function keepFirst(what: string, then: () => Promise<void>) {
  F.ask = { kind: 'confirm', title: `Save ${title(D.project)} first?`, body: `${what} will lose the changes made since it was last saved.`,
    then: async keep => { if (keep) await save(); await then(); } };
}

// closeField stops the Field's firmware and lets its session go.
export async function closeField() {
  const go = async () => { const others = (D.view?.others ?? []).length; await B.CloseFront(); forgetSelection(); if (!others) afterClose('map'); };
  if (D.view?.dirty) return keepFirst(`Closing it stops the firmware on ${D.nodes.length === 1 ? 'its one node' : `all ${D.nodes.length} nodes`}, and`, go);
  await go();
}

export async function closeBoard() {
  await BB.Close(); forget(); F.board = false; afterClose('bench');
}

// afterClose shows whichever bench is left, or the start screen.
function afterClose(was: 'map' | 'bench') {
  if (was === 'bench' && fieldOpen()) S.lens = 'map';
  else if (was === 'map' && F.board) S.lens = 'bench';
  else { S.lens = 'map'; S.home = true; S.guided = true; }
}

export async function closeFront() { if (S.lens === 'bench') await closeBoard(); else await closeField(); }

export async function quit() {
  const r = await B.Quit(false);
  if (!r.ok) askQuit((r.value as string[]) ?? []);
}

export function askQuit(names: string[]) {
  F.ask = { kind: 'confirm', title: `Save ${names.join(' and ')} before quitting?`, body: 'Quitting stops every node on every bench.',
    then: async keep => { if (keep) await save(); await B.Quit(true); } };
}

export function clock(t: number) {
  const s = Math.max(0, Math.round(t));
  return [Math.floor(s / 3600), Math.floor(s / 60) % 60, s % 60].map(x => String(x).padStart(2, '0')).join(':');
}
// momentName is what a checkpoint is called when nobody names it.
export const momentName = () => `${D.view?.name ? title(D.view.name) : title(D.project)} at ${clock((D.view?.now ?? 0) / 1000)}`;

// findBuild opens the Firmware page on what a node can run.
export function findBuild(c: Choose) { F.choose = c; F.system = 'firmware'; }
