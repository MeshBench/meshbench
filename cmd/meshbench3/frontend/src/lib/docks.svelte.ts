// Panels docked where a person put them, each mode with its own arrangement,
// kept on this computer. Off until it is turned on in Settings, and then the
// window starts exactly as it does without it.
import { D, S } from './store.svelte';
import { close, kept, move, open, start, TABS, type Drop, type Layout } from './docklayout';
import type { Item } from './menus';

const read = () => { try { return JSON.parse(localStorage.getItem('mb3.docks') || '{}'); } catch { return {}; } };
export const DK = $state({ on: localStorage.getItem('mb3.docking') === '1', raw: read() as Record<string, unknown>, drag: '', drop: null as Drop | null });
export const docking = () => DK.on;
export function setDocking(on: boolean) { DK.on = on; localStorage.setItem('mb3.docking', on ? '1' : '0'); }

const known = (id: string) => { const [m, t] = id.split(':'); return D.modes.some(x => x.id === m && x.groups.some(g => g.items.some(i => i.id === t))); };
// layout is the arrangement of the mode in front.
export const layout = (): Layout => (DK.raw[S.mode] ? kept(DK.raw[S.mode], known) : start());
function put(l: Layout) { DK.raw = { ...DK.raw, [S.mode]: l }; localStorage.setItem('mb3.docks', JSON.stringify(DK.raw)); }
// arranged and rearrange carry every mode's arrangement into a saved view and
// back out of one.
export const arranged = () => $state.snapshot(DK.raw);
export function rearrange(raw: unknown) { DK.raw = raw && typeof raw === 'object' ? { ...raw } : {}; localStorage.setItem('mb3.docks', JSON.stringify(DK.raw)); }

export const inFront = (id: string) => (['left', 'right', 'bottom'] as const).some(z => layout()[z].some(g => g.on === id));
export const openDocked = (id: string) => { if (id) put(open(layout(), id)); };
export const closeDocked = (id: string) => put(close(layout(), id));
export const dropped = (id: string, d: Drop) => put(move(layout(), id, d));
export function resetDocks(all = false) { rearrange(all ? {} : Object.fromEntries(Object.entries(DK.raw).filter(([k]) => k !== S.mode))); }

export const dockMenu = (id: string): Item[] => [
  { label: 'Move to', sub: (['left', 'right', 'bottom'] as const).map(z => ({ label: { left: 'Left edge', right: 'Right edge', bottom: 'Bottom edge' }[z], act: () => dropped(id, { zone: z, at: z === 'left' ? 0 : layout()[z].length, how: 'new' }) })) },
  { label: 'Panels', sub: ['props', ...TABS].map(t => ({ label: t === 'props' ? 'Properties' : t, on: [...layout().left, ...layout().right, ...layout().bottom].some(g => g.tabs.includes(t)), act: () => openDocked(t) })) },
  { label: 'Reset this workspace', act: () => resetDocks() },
];
