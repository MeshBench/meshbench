// What is open that has nodes on it: the breadboard, the network in front and
// those behind it. The Firmware page works on one of them at a time, starting
// with the one it was opened from.
import { B, BB } from './api';
import { MB } from './bench.svelte';
import { F, fieldOpen, title } from './files.svelte';
import { D, S } from './store.svelte';

export type Place = { id: string; name: string; bench: boolean; order: number };

// BENCH is the breadboard's id; a network's is where it sits among the tabs.
export const BENCH = 'bench';
const net = (name: string, order: number): Place => ({ id: `net${order}`, name: title(name), bench: false, order });

// places is everything open, in the order of the tabs.
export function places(): Place[] {
  const v = D.view, out: Place[] = [];
  if (fieldOpen()) out.push(net(v?.name || D.project, v?.order ?? 0));
  for (const o of v?.others ?? []) out.push(net(o.name || o.project, o.order));
  out.sort((a, b) => a.order - b.order);
  if (F.board) out.push({ id: BENCH, name: MB.name, bench: true, order: -1 });
  return out;
}

// inView is the one on screen.
export const inView = () => (S.lens === 'bench' && F.board ? BENCH : `net${D.view?.order ?? 0}`);

// askAt puts a question to a place's own session. With nothing open the
// machine's answers still come from the bridge.
export const askAt = (p: Place | undefined, verb: string, params: Record<string, any> = {}) =>
  (!p ? B.Ask(verb, params) : p.bench ? BB.Ask(verb, params) : B.AskField(p.order, verb, params));
