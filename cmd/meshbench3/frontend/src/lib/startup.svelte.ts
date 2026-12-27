// A node's start-up script: console lines typed into its firmware each time
// it comes up, before the run goes on. For what a real repeater is given once
// by hand - region scopes, filters, radio settings - so a bench run starts
// from the same configuration every time, and a comparison differs only in
// what was meant to differ.
import { BB } from './api';
import { MB, type BNode } from './bench.svelte';
import { BV, stateOf } from './board.svelte';
import { fail } from './messages.svelte';
import { stayedUp } from './stayedup';
import { NEEDS, offer, runNeeds } from './store.svelte';

// A reply that says a line was not taken. MeshCore answers a good setting
// with OK and a bad one with an error, unknown command or a usage line.
const REFUSED = /\b(error|err|unknown|invalid|not found|denied|usage|bad)\b/i;

export const lines = (n: BNode) => (n.script ?? '').split('\n').map(l => l.trim()).filter(l => l && !l.startsWith('#'));

async function reply(name: string, after: number) {
  for (let t = 0; t < 4000; t += 250) {
    const r = await BB.Do('console.read', { node: name });
    const v = r.value as { lines: number; tail: string[] } | undefined;
    if (v && v.lines > after) return { text: v.tail.slice(-(v.lines - after)).join(' ').trim(), lines: v.lines };
    await new Promise(r => setTimeout(r, 250));
  }
  return { text: '', lines: after };
}

// runScript types each line and reads what the firmware says to it. It stops
// at the first refusal and says which line, so a typo cannot quietly change
// what is being measured.
export async function runScript(n: BNode): Promise<string> {
  const ls = lines(n);
  if (!ls.length) return '';
  let count = ((await BB.Do('console.read', { node: n.name })).value as any)?.lines ?? 0;
  for (const [k, line] of ls.entries()) {
    const r = await BB.Do('console.type', { node: n.name, command: line });
    if (!r.ok) return (n.scriptSaid = `Line ${k + 1}, “${line}”: ${r.said}`);
    const got = await reply(n.name, count);
    count = got.lines;
    const answer = got.text.replace(line, '').trim();
    // Silence is not consent: a console that dropped the line changed nothing.
    if (!answer) return (n.scriptSaid = `Line ${k + 1}, “${line}”: no answer from the console, so it was not taken.`);
    if (REFUSED.test(answer)) return (n.scriptSaid = `Line ${k + 1}, “${line}”: ${answer}`);
  }
  n.scriptSaid = `${ls.length} of ${ls.length} lines answered OK.`;
  return '';
}

// watchStarts runs each node's script as its firmware comes up, holding the
// clock while it does; a refusal leaves the clock stopped.
const seen: Record<string, string> = {};
let busy = false;
// down is when each node was first seen not running, so a firmware that a
// rebuild cut short is started again rather than left off for good.
const down: Record<string, number> = {};
// A board put on a bench already playing starts without Play being pressed, so
// what it still needs is offered here, once: "Not now" leaves it as it is
// until the next Play, which asks for itself.
const offered = new Set<string>();
async function waitsOn(name: string): Promise<boolean> {
  if (!BV.view?.playing) return false;
  const mine = async () => (await runNeeds(BB)).filter(r => !r.update && r.nodes.some(x => x === name || x === `Board-${name}`));
  const rows = await mine();
  if (rows.length && !offered.has(name) && !NEEDS.open) {
    offered.add(name);
    void offer(BB, rows, mine, 'Download', `${name} starts as soon as everything has landed.`);
  }
  return rows.length > 0;
}
async function keepUp() {
  const t = performance.now();
  for (const n of MB.nodes) {
    const s = stateOf(n.name);
    // A board still choosing its image is asked about there, and
    // 'stopped' is down on purpose - by hand, or out of power - and the
    // session starts it again itself once it has power. A node the session has
    // not been handed yet is not down either.
    if (s === 'running' || s === 'starting' || s === 'stopped' || (n.board && !n.bbuild) || !(n.bbuild ?? n.build) || n.k === 'o' || BV.syncing || !BV.view?.nodes?.some(v => v.name === n.name)) { delete down[n.name]; continue; }
    down[n.name] ??= t;
    if (await waitsOn(n.name)) continue;
    if (t - down[n.name] < 15000) continue;
    down[n.name] = t;
    const r = await BB.Do('node.start', { node: n.name, wait: 'false' });
    // A start already under way is not a failure: the next look tries again.
    // Nor is a node the session says is running while the view still lagged.
    // Nor is a build still to be downloaded: Play asks about that one.
    if (!r.ok && !/while the firmware is starting|is already (running|starting)|not downloaded yet/.test(r.said)) fail(`${n.name} would not start: ${r.said}`);
  }
}

export async function watchStarts() {
  if (busy) return;
  await keepUp();
  // Every node that has just come up and has a script, taken together: one
  // pause, every script, one resume. Taken one at a time, the second read
  // the clock its own neighbour had just paused and never started it again.
  const due = MB.nodes.filter(n => {
    const now = stateOf(n.name), was = seen[n.name] ?? '';
    seen[n.name] = now;
    return now === 'running' && was !== 'running' && lines(n).length > 0;
  });
  if (!due.length) return;
  busy = true;
  const playing = !!BV.view?.playing;
  if (playing) await BB.Do('sim.pause', {});
  // An emulated board's console drops what is typed for its first 10 to
  // 20 seconds of wall time after a boot, at any speed.
  const board = due.some(n => n.board), at = BV.view?.now ?? 0;
  if (board) for (const n of due) n.scriptSaid = 'Waiting 20 s for its console to listen…';
  const ready = await stayedUp(due.map(n => n.name), n => stateOf(n) === 'running', board ? 20000 : 0);
  // One that restarted meanwhile is due again when it is next up.
  for (const n of due) if (!ready.includes(n.name)) { seen[n.name] = ''; n.scriptSaid = ''; }
  let stopped = false;
  for (const n of due.filter(n => ready.includes(n.name))) {
    const why = await runScript(n);
    if (why) { stopped = true; fail(`${n.name}'s start-up script stopped the run. ${why}`); }
  }
  // A run reset during the wait is not one to set going again.
  if (playing && !stopped && (BV.view?.now ?? 0) >= at) await BB.Do('sim.play', {});
  busy = false;
}
