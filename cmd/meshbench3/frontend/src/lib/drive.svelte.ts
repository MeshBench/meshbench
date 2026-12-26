// The run in front, and what drives it: the Field's session, or the
// Breadboard's own. The top bar in Guided, the bar over the timeline in Full,
// the Run menu and the space bar all go through here.
import { place } from './placenode.svelte';
import { B, BB } from './api';
import { D, S, FASTEST, SPEEDS, ensureReady, run, toast } from './store.svelte';
import { BV } from './board.svelte';
import { again, fieldOpen, F } from './files.svelte';

export const onBoard = () => S.lens === 'bench';
export const nothingOpen = () => !fieldOpen() && !F.board;
export const front = () => (onBoard() ? BV.view : D.view);
export const playing = () => (onBoard() ? !!BV.view?.playing : S.playing);
// Play pressed and the boards still coming up: neither playing nor idle.
export const starting = () => onBoard() && !playing() && !!BV.view?.starting;
export const clock = () => (onBoard() ? (BV.view?.now ?? 0) / 1000 : S.t);

export async function drive(verb: string, p: Record<string, string> = {}) {
  if (!onBoard()) return run(verb, p);
  const r = await BB.Do(verb, p); toast(r.said); return r;
}
export async function toggle() {
  const on = playing() || starting();
  if (!on && !(front()?.nodes ?? []).length) return toast('There is nothing to run yet.', onBoard() ? '' : 'Add a repeater', onBoard() ? null : () => place());
  if (!on && !(await ensureReady(onBoard() ? BB : B))) return;
  await drive(on ? 'sim.pause' : 'sim.play');
}
export const reset = () => again(onBoard() ? BB : B, clock(), (front()?.nodes ?? []).length);
export async function setSpeed(x: number) { S.speed = x; await drive('sim.speed', { factor: String(x) }); }
export const speedWords = (v: number) => (v >= FASTEST ? 'As fast as it can' : `${v}x`);
// nearest is the speed offered that is closest to the session's own.
export const nearest = (x: number) => SPEEDS.reduce((a, b) => (Math.abs(b - x) < Math.abs(a - x) ? b : a), SPEEDS[0]);
