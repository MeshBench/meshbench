// What a right click offers on the breadboard: one menu per kind of thing
// under the pointer - a node, a link, an instrument, a device or phone, or
// the empty board. Each item does what the same drag or click would, through
// the view's own actions, so the menu is a shortcut rather than a second way.
import { S, toast } from './store.svelte';
import { MB, W, PARTS, byDistance, attachPhone, wireTo, addWidget, type Widget } from './bench.svelte';
import { remove } from './edits.svelte';
import { runHere } from './emu.svelte';
import { duplicatePart, duplicateTool } from './benchedits.svelte';

type Item = { label: string; act: () => void };

// View is what the breadboard lends the menu: the drags it can start, and
// the popovers it can open, at the pointer.
export type View = {
  link: (from: number) => void;
  wire: (w: Widget) => void;
  addPart: (k: string, x: number, y: number) => void;
  openLink: (k: string) => void;
  openWidget: (w: Widget) => void;
  templates: () => void;
};

// freeSpot is the first place round a node that no instrument stands on:
// below, then either side, then above, then further out.
function freeSpot(x: number, y: number) {
  const ring = [[0, 130], [-140, 120], [140, 120], [0, -140], [-180, 0], [180, 0], [-140, -120], [140, -120], [0, 250]];
  for (const [dx, dy] of ring) {
    const p = { x: Math.max(70, Math.min(930, x + dx)), y: Math.max(60, Math.min(520, y + dy)) };
    if (W.list.every(w => Math.abs(w.x - p.x) > 120 || Math.abs(w.y - p.y) > 100) && MB.nodes.every(n => Math.hypot(n.x - p.x, n.y - p.y) > 80)) return p;
  }
  return { x: x + 90, y: y + 120 };
}

const BANDS: [string, number][] = [['Strong', 120], ['OK', 131], ['Weak', 137]];

const focusOn = (i: number) => () => { MB.sel = i; MB.link = ''; MB.focus = true; };

function nodeItems(v: View, i: number): Item[] {
  const n = MB.nodes[i];
  const tab = (t: string) => () => { MB.sel = i; MB.link = ''; S.ntab = t; };
  const items: Item[] = [
    ...(n.k === 'o' ? [] : [{ label: 'Focus on it', act: focusOn(i) }]),
    { label: 'Duplicate', act: () => toast(`Added ${duplicatePart(i)}`) },
    { label: 'Link to another node…', act: () => v.link(i) },
    { label: 'Power and batteries', act: tab('Power') },
    { label: n.board ? 'Run it on this computer instead' : 'Run it on a real board, emulated…', act: n.board ? () => runHere(n) : tab('Overview') },
    { label: 'Console', act: tab('Console') },
  ];
  if (n.k === 'c') items.push(n.phone ? { label: 'Disconnect the phone', act: () => (n.phone = undefined) } : { label: 'Connect a phone over Bluetooth', act: () => { const why = attachPhone(i); if (why) toast(why); } });
  if (n.dev) items.push({ label: n.devOpen ? 'Hide the device' : 'Show the device', act: () => (n.devOpen = !n.devOpen) });
  for (const [t, label] of [['battery', 'Add a battery to it'], ['solar', 'Add a solar panel to it'], ['graph', 'Record its data'], ['usb', 'Plug in USB']] as const)
    items.push({ label, act: () => { const at = freeSpot(n.x, n.y); addWidget(t, at.x, at.y, i); } });
  const mine = Object.keys(MB.pins).filter(k => k.split('-').map(Number).includes(i));
  if (mine.length) items.push({ label: `Remove its ${mine.length === 1 ? 'link' : mine.length + ' links'}`, act: () => { for (const k of mine) delete MB.pins[k]; } });
  items.push({ label: 'Remove', act: () => remove(i) });
  return items;
}

function linkItems(v: View, k: string): Item[] {
  return [
    ...BANDS.map(([b, L]) => ({ label: `Make it ${b}`, act: () => (MB.pins[k] = { ab: L, ba: L }) })),
    { label: 'Set each direction…', act: () => v.openLink(k) },
    { label: 'Remove the link', act: () => { delete MB.pins[k]; if (MB.link === k) MB.link = ''; } },
  ];
}

function widgetItems(v: View, w: Widget): Item[] {
  const items: Item[] = [];
  if (['battery', 'solar', 'usb', 'graph', 'traffic'].includes(w.type)) items.push({ label: 'Settings…', act: () => v.openWidget(w) });
  items.push({ label: w.node >= 0 ? `Wire to another node…` : 'Wire to a node…', act: () => v.wire(w) });
  if (MB.sel >= 0 && MB.sel !== w.node) items.push({ label: `Wire to ${MB.nodes[MB.sel].name}`, act: () => wireTo(w, MB.sel) });
  if (w.node >= 0) items.push({ label: 'Unplug', act: () => wireTo(w, -1) });
  if (w.type === 'graph') items.push(
    { label: w.cfg.paused ? 'Record' : 'Pause recording', act: () => (w.cfg.paused = !w.cfg.paused) },
    { label: 'Clear the recording', act: () => (W.trace[w.id] = []) },
  );
  items.push({ label: 'Duplicate', act: () => duplicateTool(w) });
  items.push({ label: 'Remove', act: () => (W.list = W.list.filter(x => x !== w)) });
  return items;
}

function deviceItems(i: number, phone: boolean): Item[] {
  const n = MB.nodes[i];
  return phone
    ? [{ label: 'Put it back beside the companion', act: () => (n.phone = { ox: n.x > 500 ? 60 : -60, oy: -170 }) }, { label: 'Disconnect the phone', act: () => (n.phone = undefined) }]
    : [{ label: 'Focus on it', act: focusOn(i) }, { label: 'Put it back beside the node', act: () => { n.ox = 0; n.oy = -150; } }, { label: 'Hide the device', act: () => (n.devOpen = false) }];
}

function boardItems(v: View, x: number, y: number): Item[] {
  return [
    ...PARTS.map(p => ({ label: `Add ${/^[aeiou]/i.test(p.name) ? 'an' : 'a'} ${p.name.toLowerCase()} here`, act: () => v.addPart(p.k, x, y) })),
    { label: 'Link every pair in reach, by distance', act: () => (MB.pins = { ...byDistance(), ...MB.pins }) },
    ...(Object.keys(MB.pins).length ? [{ label: 'Remove every link', act: () => (MB.pins = {}) }] : []),
    { label: 'Start from a template…', act: () => v.templates() },
  ];
}

// open shows the menu for whatever is under the pointer; at is the pointer in
// board coordinates, for "add here".
export function open(e: MouseEvent, v: View, at: { x: number; y: number }) {
  e.preventDefault();
  const t = e.target as Element, d = (s: string) => (t.closest(`[${s}]`) as HTMLElement | null)?.getAttribute(s);
  let items: Item[];
  const dev = d('data-dev') ?? d('data-devclose'), wid = d('data-w') ?? d('data-wsock')?.split(':')[0], node = d('data-b') ?? d('data-h'), link = d('data-bl');
  if (dev != null) { const [k, ph] = dev.split(':'); items = deviceItems(+k, !!ph); }
  else if (wid != null) { const w = W.list.find(x => x.id === +wid); items = w ? widgetItems(v, w) : []; }
  else if (node != null) { MB.sel = +node; MB.link = ''; items = nodeItems(v, +node); }
  else if (link != null) { MB.link = link; MB.sel = -1; items = linkItems(v, link); }
  else items = boardItems(v, at.x, at.y);
  S.ctx = { x: e.clientX, y: e.clientY, items };
}
