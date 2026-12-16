// The Breadboard's power widgets, on the session.
//
// A battery, a panel or a USB lead wired to a node is that node's supply in
// the bench's session: node.power is told what is wired, and what it answers -
// where the run's airtime went, the charge left, the panel's output at the
// run's own time of day - is what the widgets draw. One clock, the run's; the
// widgets no longer keep a day of their own.
import { BB } from './api';
import { BV } from './board.svelte';
import { MB, W, PLACES, supply, avgMa, flat, startClock, clockHours } from './bench.svelte';
import { EMU, profileOf } from './emu.svelte';

export type Power = {
  soc: number; volts: number; flat: boolean; avg_ma: number; mah_per_day: number; harvest_w: number;
  tx_ms: number; rx_ms: number; listen_ms: number; day: string; weather: string;
  panel: { w: number; tilt_deg?: number; facing_deg?: number }; usb: string;
  measured_by?: 'hardware' | 'airtime'; draw?: Draw; span_ms?: number;
  battery?: { chemistry: string; cells: number; capacity_mah: number };
};
// Where the current went, from the emulated hardware's own time in each state.
export type Draw = {
  radio_rx_ma: number; radio_tx_ma: number; radio_rest_ma: number;
  cpu_run_ma: number; cpu_sleep_ma: number; board_ma: number;
  cpu_share: number; cpu_priced: boolean; mcu: string; regulator: 'dcdc' | 'ldo';
};
export const P = $state({ by: {} as Record<string, Power>, said: {} as Record<string, string>, stopped: {} as Record<string, boolean> });

// The chemistry each battery choice is, and how many cells in series.
export const PACKS: Record<string, [string, number]> = {
  'Li-ion 18650': ['li-ion', 1], 'LiPo pouch': ['li-ion', 1], LiFePO4: ['lifepo4', 1], '3 x AA alkaline': ['alkaline', 3],
};
export const USBKIND: Record<string, string> = { '5 V wall adapter': 'adapter', 'Power bank, 10,000 mAh': 'bank', 'Computer USB port': 'computer' };

// params is what node.power is told for one board node, from its widgets.
export function params(node: number): Record<string, string> {
  const n = MB.nodes[node], s = supply(node);
  const p: Record<string, string> = { node: n.name };
  if (s.batt) {
    const [chem, cells] = PACKS[s.batt.cfg.chem] ?? ['li-ion', 1];
    Object.assign(p, { battery: chem, cells: String(cells), capacity_mah: String(s.batt.cfg.mah) });
  } else p.capacity_mah = '0';
  if (s.solar) {
    const c = s.solar.cfg, pl = PLACES.find(x => x[0] === c.area) ?? PLACES[0];
    Object.assign(p, { panel_w: String(c.watts), tilt_deg: String(c.tilt), facing_deg: String(c.facing), lat: String(pl[1]), lon: String(pl[2]), day: c.day, start: startClock() || '00:00' });
    // The charger is the board's own unless an MPPT controller was put in,
    // or the board has no solar input and one is the only way a panel reaches it.
    const prof = profileOf(n.board), own = prof?.charge_efficiency;
    const mppt = c.charger === 'mppt' || (prof?.supply && !prof.supply.solar);
    if (mppt) p.charge_efficiency = String(EMU.mppt);
    else if (own) p.charge_efficiency = String(own);
  } else p.panel_w = '0';
  const usb = s.usb ? USBKIND[s.usb.cfg.src] ?? 'adapter' : 'none';
  p.usb = usb;
  if (usb === 'bank') p.bank_mah = '10000';
  return p;
}

let sent: Record<string, string> = {};

// stale is whether the session's battery for node i is not the wired one.
function stale(i: number, v: Power): boolean {
  const b = supply(i).batt;
  if (!b || !v.battery) return false;
  const [chem, cells] = PACKS[b.cfg.chem] ?? ['li-ion', 1];
  return v.battery.chemistry !== chem || v.battery.cells !== cells || v.battery.capacity_mah !== b.cfg.mah;
}
// wired is whether anything powers node i. With nothing wired it is on the
// bench supply and never runs flat; with only a panel it runs on the sun.
const wired = (i: number) => { const s = supply(i); return !!(s.batt || s.solar || s.usb); };

// push tells the session what powers every node whose wiring changed. A node
// with nothing wired is on the bench supply, and the session is told so, so a
// script sees the same bench the window does.
export async function push() {
  for (let i = 0; i < MB.nodes.length; i++) {
    const p = wired(i) ? params(i) : { node: MB.nodes[i].name, capacity_mah: '0', panel_w: '0', usb: 'bench' };
    const k = JSON.stringify(p);
    if (sent[p.node] === k) continue;
    sent[p.node] = k;
    const r = await BB.Do('node.power', p);
    P.said[p.node] = r.ok ? '' : r.said;
    // A node not placed yet is refused; ask again on the next push.
    if (!r.ok) delete sent[p.node];
  }
}

// read asks the session for every powered node, and takes a node that has
// gone flat off the air as the real board would go, then back at 20%.
export async function read() {
  if (!BV.view) return;
  for (let i = 0; i < MB.nodes.length; i++) {
    const name = MB.nodes[i].name;
    if (!wired(i)) {
      delete P.by[name]; delete avgMa[name]; flat[name] = false;
      // Taken off everything while flat: the bench supply brings it back.
      if (P.stopped[name] && (await BB.Do('node.start', { node: name })).ok) P.stopped[name] = false;
      continue;
    }
    const r = await BB.Do('node.power', { node: name });
    if (!r.ok) { P.said[name] = r.said; continue; }
    const v = r.value as Power;
    // What the session holds can drift from the widget - a board reopened, an
    // engine rebuilt - and the cache above would never notice. So a battery
    // that is not the one wired is sent again on the next push.
    if (stale(i, v)) delete sent[name];
    P.by[name] = v;
    if (supply(i).batt) W.batt[i] = v.soc * 100;
    avgMa[name] = v.avg_ma;
    flat[name] = v.flat;
    await flatness(name, v, !!supply(i).batt);
  }
}

// flatness takes a flat node off the air, and brings it back: with a pack at
// 20%, so it does not flicker at the cut-off; with none, as soon as the sun
// covers it again.
async function flatness(name: string, v: Power, pack: boolean) {
  if (v.flat && !P.stopped[name] && BV.view?.playing) {
    const r = await BB.Do('node.stop', { node: name });
    if (r.ok) P.stopped[name] = true;
  } else if (P.stopped[name] && (pack ? v.soc >= 0.2 : !v.flat)) {
    const r = await BB.Do('node.start', { node: name });
    if (r.ok) P.stopped[name] = false;
  }
}

// hour is the run's time of day: the run's clock starts at midnight UTC on the
// chosen day.
export const runHour = () => ((BV.view?.now ?? 0) / 3.6e6 + clockHours(startClock())) % 24;

