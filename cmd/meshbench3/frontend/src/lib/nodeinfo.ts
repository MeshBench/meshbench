// What a node's properties are drawn from, on the map or on a breadboard: the
// same real firmware, each answered by the session it lives in.
import { offer, runNeeds, toast } from './store.svelte';
import { B, BB } from './api';

export type Info = { name: string; k: string; board: string; version: string; height: number; regions: string[]; hears: number; strong: number; state?: string; running?: string; flashed?: boolean; unsaved?: string[]; lost?: string[]; emulated?: boolean; why?: string; crash?: { count: number; last: string; reason: string; quiet: boolean; before: string } };
export type Said = { ok: boolean; said: string; value?: any };

export const apiOf = (bench: boolean) => (bench ? BB : B);

// canStart offers whatever this node has yet to download before it can start,
// the way Play does for a whole run. False is somebody saying not now.
export async function canStart(bench: boolean, node: string | string[]): Promise<boolean> {
  const api = apiOf(bench), of = [node].flat();
  const wants = async () => (await runNeeds(api)).filter(x => !x.update && x.nodes.some(k => of.some(n => k === n || k === `Board-${n}`)));
  const rows = await wants();
  return !rows.length || offer(api, rows, wants, 'Download and start', `${of.length === 1 ? `${of[0]} starts` : 'They start'} as soon as everything has landed.`);
}

// doit runs a verb in the node's own session and says what came of it.
export async function doit(bench: boolean, verb: string, params: Record<string, string>): Promise<Said> {
  if (verb === 'node.start' && !(await canStart(bench, params.node))) return { ok: false, said: '' };
  const r = await apiOf(bench).Do(verb, params);
  toast(r.said);
  return r;
}

// advert has a node say it is here. A companion only does so for the app on the
// end of its link, so with none there the workbench connects first.
export async function advert(bench: boolean, node: string, phone: boolean): Promise<Said> {
  if (!phone) return doit(bench, 'console.type', { node, command: 'advert' });
  const api = apiOf(bench), link = async () => ((await api.Ask('companion.state', { node })) as any)?.link;
  if (!(await link())) {
    const r = await api.Do('companion.connect', { node });
    if (!r.ok) { toast(r.said); return r; }
    for (let i = 0; i < 30 && (await link()) !== 'connected'; i++) await new Promise(f => setTimeout(f, 200));
  }
  return doit(bench, 'companion.advert', { node, flood: 'true' });
}

// typeAt sends a node one line at its own serial port, or over the air from
// another node's companion.
export const typeAt = (bench: boolean, node: string, text: string, via = '') =>
  via ? doit(bench, 'companion.cli', { node: via, to: node, command: text }) : doit(bench, 'console.type', { node, command: text });
