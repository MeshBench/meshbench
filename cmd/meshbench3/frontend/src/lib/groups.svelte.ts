// Which groups of a property list are folded open: remembered, and opened by
// anything that asks for what is in one.
import { S } from './store.svelte';

const KEY = 'mb3.groups';
const FIRST = { Firmware: true, Overview: true, Antenna: true } as Record<string, boolean>;
function read(): Record<string, boolean> { try { return { ...FIRST, ...JSON.parse(localStorage.getItem(KEY) ?? '{}') }; } catch { return { ...FIRST }; } }
export const G = $state({ open: read() });

export function fold(id: string, open: boolean) {
  G.open[id] = open;
  try { localStorage.setItem(KEY, JSON.stringify(G.open)); } catch { /* a private window keeps nothing */ }
  if (open) S.ntab = id;
}
