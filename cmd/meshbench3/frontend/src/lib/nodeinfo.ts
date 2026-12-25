// What a node's properties are drawn from, on the map or on a breadboard: the
// same real firmware, each answered by the session it lives in.
import { toast } from './store.svelte';
import { B, BB } from './api';

export type Info = { name: string; k: string; board: string; version: string; height: number; regions: string[]; hears: number; strong: number; state?: string; running?: string; unsaved?: string[]; lost?: string[]; emulated?: boolean; why?: string; crash?: { count: number; last: string; reason: string; quiet: boolean; before: string } };
export type Said = { ok: boolean; said: string; value?: any };

export const apiOf = (bench: boolean) => (bench ? BB : B);

// doit runs a verb in the node's own session and says what came of it.
export async function doit(bench: boolean, verb: string, params: Record<string, string>): Promise<Said> {
  const r = await apiOf(bench).Do(verb, params);
  toast(r.said);
  return r;
}

// typeAt sends a node one line at its own serial port, or over the air from
// another node's companion.
export const typeAt = (bench: boolean, node: string, text: string, via = '') =>
  via ? doit(bench, 'companion.cli', { node: via, to: node, command: text }) : doit(bench, 'console.type', { node, command: text });
