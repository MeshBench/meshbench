// The tools that lead somewhere else: a control that lives in a node's
// properties, or a setting. They are left out of Full's toolbar, and search
// and scripts that ask for one are taken to where it is.

// The group of a node's properties each one is, and which nodes it suits.
export type NodeTool = { tab: string; only?: 'any' | 'running' | 'companion' | 'emulated'; many?: boolean };
export const ON_NODE: Record<string, NodeTool> = {
  wf: { tab: 'Radio' }, sdr: { tab: 'Radio' }, endpoint: { tab: 'Connect' },
  debug: { tab: 'Device', only: 'emulated' }, board: { tab: 'Device', only: 'emulated' }, consoles: { tab: 'Console', only: 'running' },
  send: { tab: 'Messages', only: 'companion' }, energy: { tab: 'Power' }, hw: { tab: 'Antenna', many: true }, radio: { tab: 'Radio', many: true }, fw: { tab: 'Firmware', many: true },
};
export type SysTool = { section: 'sim' | 'firmware' | 'machine' | 'resources' | 'map' | 'ui'; what: 'physics' | 'library' | 'machine' | 'look' };
export const SYS: Record<string, SysTool> = {
  physics: { section: 'sim', what: 'physics' }, library: { section: 'firmware', what: 'library' },
  resources: { section: 'resources', what: 'machine' }, updates: { section: 'machine', what: 'machine' }, look: { section: 'ui', what: 'look' },
};
export const leads = (id: string) => id in ON_NODE || id in SYS;

type Named = { id: string; name: string };
export type Shelf = { name: string; items: Named[] };
// shelf is a mode's groups as the toolbar shows them: only tools with a panel
// of their own, and no group left empty.
export function shelf<T extends Named>(groups: { name: string; items: T[] | null }[]): { name: string; items: T[] }[] {
  return groups.map(g => ({ name: g.name, items: (g.items ?? []).filter(i => !leads(i.id)) })).filter(g => g.items.length);
}
// firstTool is what a mode opens on.
export const firstTool = (groups: { name: string; items: Named[] | null }[]) => shelf(groups)[0]?.items[0]?.id ?? '';

// suits says whether a node has what one of these asks for. A node is on an
// emulated board once its build is pinned to one, before it starts as well as
// while it runs.
export function suits(only: NodeTool['only'], n: { state: string; kind: string; backend: string; board: string }): boolean {
  if (only === 'running') return n.state === 'running';
  if (only === 'companion') return n.kind === 'companion';
  if (only === 'emulated') return n.backend ? n.backend === 'emulated' : !!n.board;
  return true;
}

// The page of the manual each one is on; anything unnamed is on the page about
// this window.
const PAGES: Record<string, string> = {
  import: 'importing', area: 'importing', exp: 'studies', sweep: 'studies', coverage: 'studies', validate: 'studies', packet: 'debugging', linkb: 'debugging',
  blank: 'usb-bluetooth', network: 'usb-bluetooth', faults: 'testing-repeaters', library: 'firmware-library', sdr: 'sdr-observer', board: 'board-view', node: 'meshbench-3', settings: 'settings',
};
export const pageOf = (id: string) => PAGES[id] ?? 'meshbench-3';

// itemOf is the tool in a panel's id, which names its mode first: compare:exp.
export const itemOf = (panel: string) => panel.split(':').pop()!;
