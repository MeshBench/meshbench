// The Breadboard's link to its own session. The board decides what is on it
// and how strongly each pair hears; the session runs the firmware and says
// what happened, which is what the board then draws.
import { Events } from '@wailsio/runtime';
import { BB } from './api';
import { ensureReady, fresh } from './store.svelte';
import { warned } from './messages.svelte';
import { untilTaken } from './resend';
import { portFree } from './portfree';
import type { View, Comp } from './api';
import { MB, W, pairs, fed, FEEDER, buildFor } from './bench.svelte';

export const BV = $state({ view: null as null | View, comps: [] as Comp[], said: '', syncing: false });

const kindOf: Record<string, string> = { r: 'r', c: 'c', s: 's', o: 'o' };
// The transmissions already given a pulse on the board.
const drawn = new Set<string>();
let listening = false;

export function listen() {
  if (listening) return;
  listening = true;
  Events.On('benchview', (e: any) => apply(e.data as View));
}

// watchBench is listen for a window that opens on a bench already running.
export function watchBench() {
  listen();
  void BB.View().then(v => { if (!BV.view) apply(v); });
}

function apply(v: View) {
  warned(v, 'board');
  BV.view = v; BV.comps = v.comps ?? [];
  const now = performance.now();
  for (const [a, b] of fresh(drawn, v.trails ?? [])) {
    if (b < 0) continue;
    const i = MB.nodes.findIndex(n => n.name === v.nodes[a]?.name), j = MB.nodes.findIndex(n => n.name === v.nodes[b]?.name);
    if (i >= 0 && j >= 0) MB.pulses.push({ a: i, b: j, t0: now });
    if (i >= 0) W.tx[i] = now;
  }
  if (MB.pulses.length > 600) MB.pulses.splice(0, MB.pulses.length - 600);
}

// stateOf is a board node's firmware state as its session reports it.
export function stateOf(name: string) { return BV.view?.nodes?.find(n => n.name === name)?.state ?? ''; }

// unsavedOf and lostOf are the settings a board node holds only in memory, and
// those a restart has thrown away, as its session reports them.
export function unsavedOf(name: string): string[] { return BV.view?.nodes?.find(n => n.name === name)?.unsaved ?? []; }
export function lostOf(name: string): string[] { return BV.view?.nodes?.find(n => n.name === name)?.lost ?? []; }

// crashOf is what a board node's console said about crashing, as its session
// reports it; undefined for one that has not.
export function crashOf(name: string) { return BV.view?.nodes?.find(n => n.name === name)?.crash ?? undefined; }

// shape is what the session needs to know about the board; when it changes,
// the board is synced.
export function shape() {
  // A node moved to a board whose image is not on disk yet runs here until it
  // is; one put down as that board waits for it, never having run as anything.
  const nodes = MB.nodes.filter(n => kindOf[n.k] && !(n.board && !n.bbuild && !BV.view?.nodes?.some(v => v.name === n.name))).map(n => {
    const emu = !!(n.board && n.bbuild);
    const build = n.k === 'o' ? '' : (emu ? n.bbuild : n.build) ?? buildFor(n.k);
    return { name: n.name, kind: n.k, build, board: emu ? n.board : '', ...(emu && n.brole ? { role: n.brole } : {}), ...(!emu && n.linux?.build === build ? { linux: n.linux!.launch } : {}) };
  });
  const links = pairs().filter(p => p.band !== 'None' && kindOf[MB.nodes[p.i].k] && kindOf[MB.nodes[p.j].k]).map(p => ({ a: MB.nodes[p.i].name, b: MB.nodes[p.j].name, loss: p.loss }));
  // A wired generator feeds its repeaters from one feeder node, there from
  // the moment it is wired so choosing its capture does not rebuild the run.
  const gen = W.list.find(w => w.type === 'traffic' && fed(w).length);
  if (gen) {
    nodes.push({ name: FEEDER, kind: 'o', build: '', board: '' });
    for (const i of fed(gen)) links.push({ a: FEEDER, b: MB.nodes[i].name, loss: 110 });
  }
  return { nodes, links };
}

// tellClock gives the session the board's own start, once for each board and
// session, and before its parts: a node that has started will not take an
// earlier time. One that has all the same is started again at zero, where
// nothing is lost by it. Part way through a run it waits for the next one: the
// clock beside Play is how a run's own time is moved.
let told = '';
export async function tellClock() {
  const k = `${BV.view?.session} ${MB.starts} ${MB.zone}`, p = { at: MB.starts, zone: MB.zone || 'UTC' };
  if ((BV.view?.now ?? 0) > 0 || k === told) return;
  told = k;
  const r = await BB.Do('sim.clock', p);
  if (r.ok || r.code !== 'conflict' || (BV.view?.now ?? 0) > 0) return;
  if ((await BB.Do('sim.reset', {})).ok) await BB.Do('sim.clock', p);
}

let timer: any;
let pending = '';
// sync sends the board to its session, after the hand has stopped moving:
// each changed pair rebuilds the engine, and a slider drag is dozens of them.
export function sync() {
  // Sent half-chosen, the session started each board here as a stand-in and
  // then raced its own restart onto the real one, and play gave up on it.
  if (MB.pairing || !MB.ready) return;
  const s = shape(), k = JSON.stringify(s);
  if (k === pending) return;
  pending = k;
  clearTimeout(timer);
  timer = setTimeout(async () => {
    BV.syncing = true;
    await tellClock();
    const r = await untilTaken(() => BB.Sync(s.nodes, s.links), () => pending === k);
    // A newer drawing is on its way, and what it is told replaces this.
    if (pending !== k) return;
    BV.syncing = false;
    BV.said = r.said;
    // Forgotten, or the same drawing would never be sent again.
    if (!r.ok) pending = '';
  }, 700);
}

async function waitFor(ok: () => boolean, ms: number) {
  for (let t = 0; t < ms && !ok(); t += 400) await new Promise(r => setTimeout(r, 400));
  return ok();
}

// bringUp gets a node ready to put something on the air: the run playing,
// whether or not the node is up yet, since anything sent on a paused clock
// sits in the firmware; its firmware running; and, for a companion, every
// companion on the board connected and answering, so what it sends lands in
// each chat it reaches. It answers why not, or nothing.
// One bring-up per node at a time: the phone opening and a send pressed
// beside it used to race, and the second connect came back "already
// connected" and was shown as the failure.
const rising = new Map<string, Promise<string>>();
export function bringUp(name: string): Promise<string> {
  let p = rising.get(name);
  if (!p) { p = rise(name).finally(() => rising.delete(name)); rising.set(name, p); }
  return p;
}

// pair connects a phone on the bench to its companion once that companion is
// up, as a phone that already knows a radio does on its own. It starts
// nothing, and a companion another app already holds is left to that app.
export async function pair(name: string) {
  if (!BV.view?.playing || stateOf(name) !== 'running' || rising.has(name) || !portFree(BV.comps, name)) return;
  await BB.Do('companion.connect', { node: name });
}

// play starts the bench's clock and says why when it will not. Its answer
// used to be dropped, so a refused play left every board "running" at time
// zero, never stepped, and a companion that could not answer anything.
async function play(): Promise<string> {
  const r = await BB.Do('sim.play', {});
  return r.ok ? '' : r.said;
}

// started waits for the clock to run. Play holds the clock until every board
// has booted, which for an emulated one is a minute or more, so it waits for
// as long as the bench says it is still starting rather than a fixed few
// seconds that would call a slow boot a refusal.
async function started(): Promise<boolean> {
  if (await waitFor(() => !!BV.view?.playing, 3000)) return true;
  await waitFor(() => !!BV.view?.playing || !BV.view?.starting, 180000);
  return !!BV.view?.playing;
}

async function rise(name: string): Promise<string> {
  if (!BV.view?.playing) {
    if (!(await ensureReady(BB))) return 'Not started: it needs a download first.';
    await play();
  }
  if (!(await waitFor(() => stateOf(name) === 'running', 90000))) return `${name}'s firmware did not come up.`;
  if (!(await started())) {
    const why = await play();
    if (why || !(await started())) return `The bench would not play${why ? `: ${why}` : ''}.`;
  }
  // The session's nodes rather than the drawing's: a node's own window has
  // the first and not the second.
  const talks = (BV.view?.nodes ?? []).filter(n => n.kind === 'companion' || n.kind === 'room-server');
  if (!talks.some(n => n.name === name)) return '';
  const comp = () => BV.comps.find(c => c.node === name);
  for (const n of talks) {
    // The one asked for is opened whoever it was offered to; the others only
    // where nobody has given their port away.
    if (stateOf(n.name) === 'running' && (n.name === name ? !comp()?.connected : portFree(BV.comps, n.name))) {
      const r = await BB.Do('companion.connect', { node: n.name });
      if (!r.ok && n.name === name) return r.said;
    }
  }
  if (!(await waitFor(() => !!comp()?.ready, 20000))) { await BB.Do('companion.refresh', { node: name }); if (!(await waitFor(() => !!comp()?.ready, 10000))) return `${name} has not answered since it was connected.`; }
  return '';
}

// send puts a message on the air from a board companion, bringing the board
// up first if it is not running: on a breadboard, sending is the whole point.
export async function send(name: string, text: string, channel = '0') {
  const why = await bringUp(name);
  if (why) return why;
  const r = await BB.Do('companion.send', { node: name, text, channel });
  return r.ok ? 'Sent. Relays light up on the board; replies land in Messages.' : r.said;
}

// forget is called when the board's session is closed: the next one starts
// empty, so the whole board has to be sent again.
export function forget() { pending = ''; clearTimeout(timer); BV.view = null; BV.comps = []; }
