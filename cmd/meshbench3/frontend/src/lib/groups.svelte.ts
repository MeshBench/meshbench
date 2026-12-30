// Which groups of a property list are folded open: remembered, and opened by
// anything that asks for what is in one.
import { S } from './store.svelte';

const KEY = 'mb3.groups';
const FIRST = { Firmware: true, Overview: true, Antenna: true, Interference: true, Sight: true } as Record<string, boolean>;
function read(): Record<string, boolean> { try { return { ...FIRST, ...JSON.parse(localStorage.getItem(KEY) ?? '{}') }; } catch { return { ...FIRST }; } }
// What is in each, said while it is pointed at.
export const ABOUT: Record<string, string> = {
  Firmware: 'Whether it is on, the build it runs, and starting, stopping or wiping it.',
  Overview: 'Its name, where it stands, the regions it relays, and who hears it.',
  Messages: 'Send from it and read what it has been sent, as its phone app would.',
  Radio: 'Its preset, how much it can afford to lose, and what its receiver sees.',
  Antenna: 'What it transmits through, how strong that is, and which way it points.',
  Interference: 'How much of the time it is on, and for how long at a time.',
  Sight: 'Whether each selected node can see the next, and the paths a message could take along them.',
  Console: 'Type commands at its firmware, and read what it prints.',
  Power: 'Its battery and solar panel, what it draws, and whether it lasts a year.',
  Connect: 'Reach it from outside: a phone, an app or a flashing tool on this computer.',
  Device: 'Its board: the screen and buttons, how it is reset, and what it starts with.',
};
export const G = $state({ open: read() });

export function fold(id: string, open: boolean) {
  G.open[id] = open;
  try { localStorage.setItem(KEY, JSON.stringify(G.open)); } catch { /* a private window keeps nothing */ }
  if (open) S.ntab = id;
}
