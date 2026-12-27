// What the menu bar holds. Each line does what a control elsewhere in the
// window does, through the same function, so the two never disagree.
import { PLACE, place } from './placenode.svelte';
import { D, S, SPEEDS, UI, act, look, openForm, resetLayout, run, setScale, toast } from './store.svelte';
import { B, BB } from './api';
import { F, closeFront, fieldOpen, mine, momentName, openNet, quit, save, saveRun, saveCopy, title } from './files.svelte';
import { MB } from './bench.svelte';
import { clock, drive, nothingOpen, onBoard, playing, reset, setSpeed, speedWords, starting, toggle } from './drive.svelte';
import { flip, pickStyle, BM, STYLES } from './basemap.svelte';
import { HANDS, MT, fitAll, setTool, theMap } from './maptool.svelte';
import { packetsLive, packetsToFile } from './packets.svelte';
import { goTo } from './goto.svelte';
import { manual } from './panels.svelte';
import { docking, openDocked, resetDocks, setDocking } from './docks.svelte';
import { TABS } from './docklayout';
import { chord } from './keys';
import { canCopy, canRedo, canUndo, duplicate, redo, remove, undo } from './edits.svelte';
import { BV } from './board.svelte';
import { AR, goBackTo, keepThis } from './arrangements.svelte';
import type { Item } from './menus';

const rule = { rule: true } as const;
const field = () => fieldOpen() && !onBoard();

export function fileItems(): Item[] {
  const board = onBoard(), front = board ? MB.name : fieldOpen() ? title(D.project) : '';
  return [
    { label: 'New bench…', key: chord('N'), act: () => (F.chooser = true) },
    { label: 'Open…', key: chord('O'), act: () => (F.open = true) },
    ...(front ? [{ head: front },
      { label: 'Save', key: chord('S'), tip: board ? 'Keeps the parts, their builds, every link and instrument; it opens again from New bench or Open' : '', act: () => save() },
      { label: 'Save as…', key: chord('S', true), act: () => save(true) },
      ...(board ? [] : [{ label: 'Save a copy…', tip: 'Writes the network to a file anywhere on this computer: to send to somebody, or to keep with your code', act: saveCopy }]),
      { label: "Save this run's numbers", off: board, tip: board ? "A breadboard's numbers are in its data recorder: Save CSV there" : '', act: saveRun }] : []),
    ...(F.mine.length ? [{ head: 'Recent' }, ...F.mine.slice(0, 4).map(p => ({ label: title(p), act: () => openNet(mine(p)) }))] : []),
    rule,
    ...(front ? [{ label: 'Close this bench', key: chord('W'), act: closeFront }] : []),
    { label: 'Settings', act: () => (F.system = 'sim') },
    { label: 'Quit', key: chord('Q'), act: quit },
  ];
}

const chosen = () => S.sel.kind === 'node' && field();
function selectAll() { S.sel = { kind: 'node', i: 0 }; S.multi = D.nodes.map((_, i) => i).slice(1); }
const editItems = (): Item[] => [
  { label: canUndo() ? `Undo ${canUndo()}` : 'Undo', key: chord('Z'), off: !canUndo(), act: undo },
  { label: canRedo() ? `Redo ${canRedo()}` : 'Redo', key: chord('Z', true), off: !canRedo(), act: redo },
  rule,
  { label: 'Bring back removed nodes', off: !field(), act: () => run('nodes.undelete') },
  { label: 'Go back to a checkpoint…', off: !field(), act: () => goTo('run', 'ckpt') },
  rule,
  { label: 'Select every node', off: !field() || !D.nodes.length, act: selectAll },
  { label: 'Deselect', off: S.sel.kind === 'none', act: () => { S.sel = { kind: 'none' }; S.multi = []; } },
  ...HANDS.map(([t, label, key]) => ({ label, key, on: MT.tool === t, off: !field(), act: () => setTool(t) })),
  rule,
  { label: 'Duplicate', key: chord('D'), off: !canCopy(), tip: 'Another like it beside it, with the same board, build and settings', act: duplicate },
  { label: 'Rename…', off: !chosen(), act: () => openForm('node.rename') },
  { label: 'Remove', key: 'Del', off: !canCopy(), tip: 'Takes it away. Undo brings it back.', act: () => remove() },
];
const networkItems = (): Item[] => [
  { label: 'Add a node', off: !field(), tip: 'In the middle of the map. Right-click the map to put one where you point.', sub: [...PLACE.map(([kind, label]) => ({ label, act: () => place(kind) })), rule, { label: 'With exact settings…', act: () => openForm('nodes.place') }] },
  { label: 'Bring in a real network…', act: () => goTo('build', 'import') },
  { label: 'Study area…', off: !field(), act: () => goTo('build', 'area') },
  { label: 'Change many nodes…', off: !field(), act: () => goTo('run', 'fleet') },
  rule,
  { label: 'Terrain and buildings…', off: !field(), act: () => goTo('build', 'ground') },
  { label: 'Coverage…', off: !field(), act: () => goTo('build', 'coverage') },
  { label: 'Weak points…', off: !field(), tip: 'The repeaters whose loss would cut other nodes off', act: () => goTo('explain', 'weak') },
  { label: 'Measure every link again', off: !field(), act: () => run('links.recompute') },
  rule,
  { label: 'Firmware library…', act: () => (F.system = 'firmware') },
];
const recording = () => !!(onBoard() ? BV.view : D.view)?.capture;
const runItems = (): Item[] => {
  const shut = nothingOpen(), on = playing() || starting(), fast = D.view?.rfMode === 'calculated';
  return [
    { label: on ? 'Pause' : 'Play', key: 'Space', off: shut, act: toggle },
    { label: 'One step', off: shut, act: () => drive('sim.step') },
    { label: 'Back to the start', off: shut, act: reset },
    { label: 'Speed', off: shut, sub: SPEEDS.map(v => ({ label: speedWords(v), on: S.speed === v, act: () => setSpeed(v) })) },
    ...([[60, '1 minute on'], [600, '10 minutes on'], [3600, '1 hour on']] as const).map(([d, label]) => ({ label: `Run to ${label}`, off: shut, act: async () => toast((await (onBoard() ? BB : B).RunTo(clock() + d)).said) })),
    rule,
    { label: 'Full chain physics', on: !fast, off: !field(), tip: 'Demodulates every packet, so collisions are caught', act: () => { if (fast) void run('rf.toggle'); } },
    { label: 'Fast physics', on: fast, off: !field(), tip: 'Works each link out from its budget', act: () => { if (!fast) void run('rf.toggle'); } },
    rule,
    { label: 'Record packets to a file…', off: shut || recording(), act: packetsToFile },
    { label: 'Packets into Wireshark', off: shut || recording(), act: packetsLive },
    { label: 'Keep a checkpoint', off: !field(), tip: 'Named after the time on the clock. Checkpoints and undo has a box for a name of your own.', act: () => run('session.checkpoint', { name: momentName() }) },
    { label: 'Events and jobs…', act: () => goTo('run', 'jobs') },
  ];
};
const viewItems = (): Item[] => [
  { label: 'Fit the network', off: !field(), act: fitAll },
  { label: 'Zoom in', off: !field(), act: () => theMap()?.zoomIn() },
  { label: 'Zoom out', off: !field(), act: () => theMap()?.zoomOut() },
  rule,
  { label: 'Show on the map', off: !field(), sub: Object.keys(MT.layers).map(k => ({ label: k, on: MT.layers[k], act: () => flip(k) })) },
  { label: 'Map style', off: !field(), sub: Object.entries(STYLES).map(([k, [label]]) => ({ label, on: BM.style === k, act: () => pickStyle(k) })) },
  { label: 'Text size', sub: [0.9, 1, 1.15, 1.3, 1.5].map(x => ({ label: `${Math.round(x * 100)}%`, on: UI.scale === x, act: () => setScale(x) })) },
  { label: 'Theme and colours…', act: () => (F.system = 'ui') },
];
const tab = (t: string) => { if (docking() && !onBoard()) openDocked(t); else S.dock = t; };
const windowItems = (): Item[] => [
  ...D.modes.map(m => ({ label: m.name, sub: m.groups.flatMap(g => [{ head: g.name }, ...g.items.map(i => ({ label: i.name, tip: i.blurb, on: S.mode === m.id && S.item === i.id, act: () => goTo(m.id, i.id) }))]) })),
  rule,
  { label: onBoard() ? 'Under the bench' : 'Under the map', off: nothingOpen(), sub: TABS.map(t => ({ label: t, on: (onBoard() || !docking()) && S.dock === t, act: () => tab(t) })) },
  ...(docking() ? [{ label: 'Properties', off: !fieldOpen(), act: () => openDocked('props') }] : []),
  { label: 'Map in its own window', off: !field(), act: async () => toast((await B.OpenMap()).said) },
  { label: 'Arrangements', sub: [
    { label: 'Keep this one…', tip: 'Keeps what is open and where, the sizes, and the windows beside this one, under a name', act: keepThis },
    ...(AR.names.length ? [{ head: 'Go to' }, ...AR.names.map(n => ({ label: n, act: () => goBackTo(n) }))] : []),
    rule,
    { label: 'Manage…', act: () => goTo('system', 'workspace') },
  ] },
  rule,
  { label: 'Dock panels anywhere', on: docking(), tip: 'Drag a panel by its tab to an edge of the window or into another panel', act: () => setDocking(!docking()) },
  { label: docking() ? 'Reset this workspace' : 'Reset the layout', act: () => (docking() ? resetDocks() : resetLayout()) },
];
const helpItems = (): Item[] => [
  { label: 'Search everything', key: chord('K'), act: () => (S.finder = true) },
  { label: 'Manual', act: () => manual('meshbench-3') },
  { label: 'Shortcuts', key: '?', act: () => (F.keys = true) },
  { label: 'Help and support…', act: () => (F.system = 'help') },
  { label: 'Script commands', tip: 'Every command, by the menu its control is under', sub: D.modes.map(m => ({ label: m.name, sub: m.groups.flatMap(g => g.items).map(i => ({ label: i.name, sub: i.verbs.map(v => ({ label: v, tip: D.verbs.find(z => z.name === v)?.title, act: () => look(v) })) })) })) },
  rule,
  { label: 'History of this session…', act: () => (F.system = 'history') },
  { label: 'Updates…', act: () => (F.system = 'machine') },
  { label: 'Licences…', act: () => (F.system = 'licences') },
];
export const MENUS: [string, () => Item[]][] = [['File', fileItems], ['Edit', editItems], ['Network', networkItems], ['Run', runItems], ['View', viewItems], ['Window', windowItems], ['Help', helpItems]];
