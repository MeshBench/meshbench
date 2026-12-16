// The channels the session publishes for each node an instrument reads from.
//
// Every reading is the session's, through node.channels: this keeps the last
// answer for each node and nothing else, so a recorder, a meter and a script
// all see the same figures.
import { BB } from './api';
import { MB, W, fed } from './bench.svelte';

export type Reading = { id: string; thing: string; label: string; unit: string; part?: boolean; note?: string; text?: string; value: number; has: boolean };

export const CH = $state({ by: {} as Record<string, Reading[]> });

// readChannels asks the session for every node an instrument is wired to.
export async function readChannels() {
  for (const i of new Set(W.list.flatMap(fed))) {
    const name = MB.nodes[i]?.name;
    if (!name) continue;
    const r = await BB.Do('node.channels', { node: name });
    if (r.ok) CH.by[name] = (r.value as { channels: Reading[] }).channels ?? [];
  }
}

export const channelsOf = (i: number): Reading[] => CH.by[MB.nodes[i]?.name] ?? [];

// valueOf is one channel's value now, or undefined where there is none yet.
export function valueOf(id: string): number | undefined {
  const r = CH.by[id.split('|')[0]]?.find(c => c.id === id);
  return r?.has ? r.value : undefined;
}

// The series colours, in a fixed order that keeps neighbours apart for
// colour-blind readers on a dark ground; a channel keeps its colour by its
// place in the recorder's list, never by its rank in a reading.
export const SERIES = ['#338ced', '#e76624', '#00a888', '#d28e05', '#e24d8b', '#0aac23', '#9887ef', '#eb6263'];
