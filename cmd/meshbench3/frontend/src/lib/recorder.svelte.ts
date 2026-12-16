// The data recorder: an instrument wired to any nodes, recording whichever of
// their channels were chosen, on the run's clock.
import { BB } from './api';
import { MB, W, fed, type Widget } from './bench.svelte';
import { BV } from './board.svelte';
import { channelsOf, readChannels, type Reading } from './channels.svelte';
import { pickSave } from './parts.svelte';
import { toast } from './store.svelte';

export type Sample = { t: number; v: Record<string, number>; s?: Record<string, string> };

// A recorder holds this many readings; past it every other one goes, so a
// whole run stays in view at a coarser grain and memory stays flat.
const KEEP = 1200;

// available is every channel the recorder's nodes publish, in a stable order.
export const available = (w: Widget): Reading[] => fed(w).flatMap(channelsOf);

// chosen is the recorder's channels that its nodes still publish.
export function chosen(w: Widget): Reading[] {
  const all = available(w);
  return ((w.cfg.chans ?? []) as string[]).map(id => all.find(c => c.id === id)).filter((c): c is Reading => !!c);
}

// Starting points: a menu in the controls, each a filter over what is there.
export const PRESETS: [string, (c: Reading) => boolean][] = [
  ['Current', c => c.id.endsWith('|total_ma')],
  ['Power breakdown', c => !!c.part],
  ['Battery and solar', c => /\|(batt_pct|batt_ma|solar_w|source)$/.test(c.id)],
  ['Traffic', c => /\|(sent_rate|heard_rate|duty_pct|rx_loss_pct)$/.test(c.id)],
  ['Why packets were lost', c => /\|rx_(collision|interference|halfduplex|busy|floor|other)$/.test(c.id)],
  ['Processor and radio', c => /\|(cpu_busy_pct|cpu_awake_pct|radio_(rx|tx|stby|sleep)_pct)$/.test(c.id)],
  ['Memory and storage', c => /\|(ram_used|store_[a-z_]+?)(_pct)?$/.test(c.id)],
];
export function preset(w: Widget, k: number) {
  w.cfg.chans = available(w).filter(PRESETS[k][1]).map(c => c.id);
}

// sample takes one reading from every recorder that is recording.
export async function sample() {
  await readChannels();
  const t = BV.view?.now ?? 0;
  if (!BV.view?.playing) return;
  for (const w of W.list) {
    if (w.type !== 'graph' || w.cfg.paused) continue;
    // Wired with nothing chosen yet: start it on the nodes' current.
    if (!w.cfg.chans?.length && fed(w).length) preset(w, 0);
    const v: Record<string, number> = {}, st: Record<string, string> = {};
    for (const c of chosen(w)) if (c.text) st[c.id] = c.text; else if (c.has && isFinite(c.value)) v[c.id] = c.value;
    const s = (W.trace[w.id] ??= []);
    if (s.length && t <= s[s.length - 1].t) { if (t < s[s.length - 1].t) s.length = 0; else continue; }
    s.push(Object.keys(st).length ? { t, v, s: st } : { t, v });
    if (w.cfg.span) while (s.length && s[0].t < t - w.cfg.span * 1000) s.shift();
    if (s.length > KEEP) W.trace[w.id] = s.filter((_, k) => k % 2 === 0 || k === s.length - 1);
  }
}

// csv is every reading, one row a moment, a column a channel, its unit named.
export function csv(w: Widget): string {
  const cs = chosen(w), q = (x: string) => (/[",]/.test(x) ? `"${x.replace(/"/g, '""')}"` : x);
  const head = ['run_s', ...cs.map(c => `${c.thing} ${c.label}${c.unit ? ` (${c.unit})` : ''}`)];
  const cell = (s: Sample, id: string) => s.s?.[id] ?? (s.v[id] == null ? '' : String(+s.v[id].toPrecision(6)));
  const rows = (W.trace[w.id] ?? []).map(s => [(s.t / 1000).toFixed(1), ...cs.map(c => cell(s, c.id))]);
  return [head, ...rows].map(r => r.map(q).join(',')).join('\n') + '\n';
}

const fileName = (w: Widget, ext: string) => `${(fed(w).map(i => MB.nodes[i].name).join(' and ') || 'recorder').replace(/[^\w .-]+/g, '-')}.${ext}`;

export async function saveCsv(w: Widget) {
  if (!(W.trace[w.id] ?? []).length) return toast('Nothing recorded yet: press Play first.');
  const path = await pickSave('Save the recording as data', fileName(w, 'csv'), '*.csv');
  if (path) toast((await BB.WriteText(path, csv(w))).said);
}

// saveImage draws the chart as it stands - the SVG on screen - onto a canvas
// at twice its size, on its own dark ground, and writes it as a PNG.
// The picture carries its own title and key, so it reads on its own once it
// has left the window.
export async function saveImage(w: Widget, svg: SVGSVGElement | undefined, title: string, keys: { name: string; colour: string }[]) {
  if (!svg || !(W.trace[w.id] ?? []).length) return toast('Nothing recorded yet: press Play first.');
  const path = await pickSave('Save the chart as a picture', fileName(w, 'png'), '*.png');
  if (!path) return;
  const { width, height } = svg.getBoundingClientRect(), k = 2;
  const clone = svg.cloneNode(true) as SVGSVGElement;
  clone.setAttribute('width', String(width)); clone.setAttribute('height', String(height));
  const url = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(new XMLSerializer().serializeToString(clone));
  const img = new Image();
  await new Promise((ok, no) => { img.onload = ok; img.onerror = no; img.src = url; });
  const c = document.createElement('canvas'), g = c.getContext('2d')!;
  const font = (px: number, wt = 400) => `${wt} ${px}px Inter, sans-serif`;
  // Lay the key out in rows the width of the chart.
  g.font = font(12);
  const rows: { name: string; colour: string; x: number }[][] = [[]];
  let x = 12;
  for (const kk of keys) {
    const wd = 18 + g.measureText(kk.name).width + 16;
    if (x + wd > width - 12 && rows[rows.length - 1].length) { rows.push([]); x = 12; }
    rows[rows.length - 1].push({ ...kk, x }); x += wd;
  }
  const top = 34, below = rows.length * 20 + 10;
  c.width = width * k; c.height = (top + height + below) * k;
  g.scale(k, k);
  g.fillStyle = '#0B0A12'; g.fillRect(0, 0, width, top + height + below);
  g.fillStyle = '#F2EFF9'; g.font = font(14, 600); g.fillText(title, 12, 22);
  g.drawImage(img, 0, top, width, height);
  g.font = font(12);
  rows.forEach((r, i) => r.forEach(kk => {
    const y = top + height + 8 + i * 20;
    g.fillStyle = kk.colour; g.fillRect(kk.x, y + 2, 10, 10);
    g.fillStyle = '#C9C4DC'; g.fillText(kk.name, kk.x + 16, y + 11);
  }));
  toast((await BB.WriteImage(path, c.toDataURL('image/png'))).said);
}
