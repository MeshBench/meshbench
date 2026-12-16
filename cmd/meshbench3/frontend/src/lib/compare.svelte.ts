// A comparison: every node it is wired to, read on the run's clock, so two
// firmwares fed the same day can be laid side by side and kept as a CSV.
import { valueOf } from './channels.svelte';
import { BB } from './api';
import { MB, W, fed, supply, type CmpSample, type Widget } from './bench.svelte';
import { BV, stateOf } from './board.svelte';
import { P } from './power.svelte';
import { lines } from './startup.svelte';
import { pickSave } from './parts.svelte';
import { toast } from './store.svelte';

// KEEP is how many readings a comparison holds; past it every other one goes,
// so a whole day stays in view at a coarser grain.
const KEEP = 1500;

// record takes one reading for each comparison, from what node.power last said.
export function record() {
  const t = BV.view?.now ?? 0;
  if (!BV.view?.playing) return;
  for (const w of W.list.filter(x => x.type === 'compare')) {
    const by: CmpSample['by'] = {};
    for (const i of fed(w)) {
      const n = MB.nodes[i], v = P.by[n.name];
      if (!v) continue;
      by[n.name] = { ma: v.avg_ma, mah: valueOf(`${n.name}|charge_mah`) ?? 0, soc: v.soc, volts: v.volts, tx_s: v.tx_ms / 1000 };
    }
    if (!Object.keys(by).length) continue;
    const s = (W.cmp[w.id] ??= []);
    if (s.length && t < s[s.length - 1].t) s.length = 0; // the run started again
    s.push({ t, by });
    if (s.length > KEEP) W.cmp[w.id] = s.filter((_, k) => k % 2 === 0 || k === s.length - 1);
  }
}

export type Step = { done: boolean; text: string; why?: string };

// steps is what is left before a comparison means anything, in plain words,
// in the order somebody would do them.
export function steps(w: Widget): Step[] {
  const ns = fed(w).map(i => MB.nodes[i]);
  const gen = W.list.find(x => x.type === 'traffic');
  const g = gen ? W.gen[gen.id] : undefined;
  const feeds = gen ? fed(gen) : [];
  const builds = ns.map(n => n.bbuild ?? n.build);
  return [
    { done: ns.length >= 2, text: 'Wire it to two repeaters or more', why: 'drag its socket onto each one' },
    { done: !!g?.file, text: 'Choose the recorded day on the traffic generator', why: 'click the generator, then Choose a CSV' },
    { done: ns.length > 0 && ns.every((_, k) => feeds.includes(fed(w)[k])), text: 'Feed every compared repeater from that generator', why: 'drag the generator\'s socket onto any that are missing' },
    { done: ns.every(n => supply(MB.nodes.indexOf(n)).batt), text: 'Give each the same battery', why: 'right-click a repeater, Add a battery' },
    { done: new Set(ns.map((n, k) => [builds[k], n.board, lines(n).join('\n')].join('|'))).size === ns.length, text: 'Make each one different: firmware, board or start-up script', why: 'select a repeater, then Runs on for its build, or When its firmware starts for its settings' },
    { done: ns.every(n => stateOf(n.name) === 'running'), text: 'Wait for every firmware to come up', why: ns.filter(n => stateOf(n.name) !== 'running').map(n => n.name).join(', ') + ' still starting' },
    { done: ns.every(n => !lines(n).length || /answered OK/.test(n.scriptSaid ?? '')), text: 'Start-up scripts answered OK, where given', why: 'select a repeater to see which line it stopped at' },
  ];
}

// csv is every reading, one row a moment, a column group per repeater.
export function csv(w: Widget) {
  const s = W.cmp[w.id] ?? [];
  const names = fed(w).map(i => MB.nodes[i].name);
  const head = ['run_s', ...names.flatMap(n => ['avg_ma', 'mah_drawn', 'battery_pct', 'volts', 'tx_s'].map(c => `${n} ${c}`))];
  const q = (x: string) => (/[",]/.test(x) ? `"${x.replace(/"/g, '""')}"` : x);
  const rows = s.map(r => [(r.t / 1000).toFixed(0), ...names.flatMap(n => { const v = r.by[n]; return v ? [v.ma.toFixed(3), v.mah.toFixed(3), (v.soc * 100).toFixed(3), v.volts.toFixed(3), v.tx_s.toFixed(1)] : ['', '', '', '', '']; })]);
  return [head.map(q).join(','), ...rows.map(r => r.join(','))].join('\n') + '\n';
}

export async function exportCsv(w: Widget) {
  if (!(W.cmp[w.id] ?? []).length) return toast('Nothing recorded yet: press Play first.');
  const path = await pickSave('Save the comparison', `${MB.name.replace(/[^\w .-]+/g, '-')}.csv`, '*.csv');
  if (!path) return;
  const r = await BB.WriteText(path, csv(w));
  toast(r.said);
}
