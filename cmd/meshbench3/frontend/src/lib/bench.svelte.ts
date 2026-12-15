// Breadboard state: a network with no map. Its nodes and pinned links are
// its own, separate from whatever real network is open.

export type BNode = { k: string; x: number; y: number; name: string; hop: number | null; bubble?: string; build?: string; dev?: string; devOpen?: boolean; ox?: number; oy?: number };
export type Msg = { from: string; to: string; text: string; at: number; got: { name: string; hops: number }[] };
export type BLink = { ab: number; ba: number; deaf?: boolean };

export const MB = $state({
  nodes: [] as BNode[],
  pins: {} as Record<string, BLink>,
  sel: -1,
  link: '' as string,
  pulses: [] as { a: number; b: number; t0: number }[],
  name: 'Breadboard 1',
  msgs: [] as Msg[],
});

export const PARTS = [
  { k: 'r', name: 'Repeater', what: 'Relays everything it hears' },
  { k: 'c', name: 'Companion', what: 'A phone or handheld' },
  { k: 's', name: 'Room server', what: 'Stores and serves a room' },
  { k: 'o', name: 'Observer', what: 'Listens and reports' },
];

// Devices are real boards (emulated, so their screens are the firmware's own
// output) or a real phone app talking to a companion over Bluetooth.
export const DEVICES = [
  { id: 'tdeck', name: 'LilyGO T-Deck', k: 'c', screen: 'tft', what: 'Colour screen and keyboard', emu: true },
  { id: 'heltec', name: 'Heltec V3', k: 'c', screen: 'oled', what: 'Tiny OLED, one button', emu: true },
  { id: 'techo', name: 'LilyGO T-Echo', k: 'c', screen: 'eink', what: 'E-ink, lasts for weeks', emu: true },
  { id: 'phone', name: 'Phone app', k: 'c', screen: 'phone', what: 'The MeshCore app on a phone', emu: false },
  { id: 'p1', name: 'SenseCAP Solar', k: 'r', screen: 'led', what: 'Solar repeater, LEDs only', emu: true },
] as const;
export const devOf = (n: BNode) => DEVICES.find(d => d.id === n.dev);
export const buildFor = (k: string) => (k === 'r' ? 'repeater-v1.17.1' : k === 's' ? 'room-server-v1.17.1' : k === 'o' ? '' : 'companion-v1.17.1');

export const TEMPLATES: Record<string, { label: string; what: string; make: () => { n: [string, number, number, string][]; pins?: Record<string, BLink> } }> = {
  power: { label: 'A day of real traffic', what: 'One repeater fed a day from CoreScope, current graph and battery wired up', make: () => ({ n: [['r', 520, 330, 'Repeater', 'p1'], ['c', 780, 260, 'Phone A'], ['c', 780, 420, 'Phone B']] as any }) },
  devices: { label: 'T-Deck to a phone', what: 'A T-Deck and a phone app, one repeater between, screens showing', make: () => ({ n: [['c', 230, 330, 'T-Deck', 'tdeck'], ['r', 500, 330, 'Repeater', 'p1'], ['c', 770, 330, 'Phone', 'phone']] as any }) },
  hidden: { label: 'Hidden terminal', what: 'Two phones that cannot hear each other, one relay between', make: () => ({ n: [['c', 250, 280, 'Phone A'], ['r', 500, 280, 'Relay'], ['c', 750, 280, 'Phone C']] }) },
  chain: { label: 'Chain of five', what: 'Each repeater hears only its neighbours', make: () => ({ n: [0, 1, 2, 3, 4].map(i => ['r', 160 + i * 170, 280, 'R' + (i + 1)] as [string, number, number, string]) }) },
  star: { label: 'Star', what: 'One busy repeater, six phones', make: () => ({ n: [['r', 500, 280, 'Hub'] as [string, number, number, string]].concat([0, 1, 2, 3, 4, 5].map(i => ['c', 500 + Math.cos(i * 1.047) * 190, 280 + Math.sin(i * 1.047) * 170, 'Phone ' + (i + 1)] as [string, number, number, string])) }) },
  ring: { label: 'Ring', what: 'Two ways round; watch duplicates', make: () => ({ n: [0, 1, 2, 3, 4, 5].map(i => ['r', 500 + Math.cos(i * 1.047) * 210, 280 + Math.sin(i * 1.047) * 185, 'R' + (i + 1)] as [string, number, number, string]) }) },
  pole: { label: 'Pole to Lucklaw', what: 'The real OTA route, with the weak first hop pinned', make: () => ({ n: [['c', 140, 360, 'Pole companion'], ['r', 320, 270, 'Pole'], ['r', 560, 210, 'West Lomond'], ['r', 800, 290, 'Lucklaw'], ['c', 880, 420, 'Lucklaw companion']], pins: { '1-2': { ab: 141.5, ba: 141.5 } } }) },
};

export function loadTemplate(id: string) {
  const t = TEMPLATES[id].make();
  MB.nodes = t.n.map(([k, x, y, name, dev]: any) => ({ k, x, y, name, hop: null as number | null, build: buildFor(k), dev, devOpen: !!dev && dev !== 'p1', ox: x < 400 ? -40 : x > 600 ? 40 : 0, oy: -150 }));
  MB.msgs = [];
  W.list = []; W.batt = {}; W.rx = {};
  if (id === 'power') { addWidget('traffic', 270, 330, 0); addWidget('graph', 520, 150, 0); addWidget('battery', 450, 480, 0); addWidget('solar', 590, 480, 0); }
  if (id === 'devices') { addWidget('battery', 430, 470, 1); addWidget('solar', 575, 470, 1); addWidget('meter', 500, 175, 1); addWidget('usb', 160, 470, 0); }
  MB.pins = t.pins ?? {};
  MB.sel = 0; MB.link = '';
}

export function key(i: number, j: number) { return Math.min(i, j) + '-' + Math.max(i, j); }
export function distLoss(a: BNode, b: BNode) { return Math.round(96 + Math.hypot(a.x - b.x, a.y - b.y) * 0.13); }
export function bandOf(loss: number) { const m = 140 - loss; return m > 14 ? 'Strong' : m > 4 ? 'OK' : m > 0 ? 'Weak' : 'None'; }

export function pairs() {
  const out: { i: number; j: number; key: string; loss: number; band: string; pin: boolean }[] = [];
  for (let i = 0; i < MB.nodes.length; i++) for (let j = i + 1; j < MB.nodes.length; j++) {
    const k = key(i, j); const p = MB.pins[k];
    const loss = p ? Math.max(p.ab, p.ba) : distLoss(MB.nodes[i], MB.nodes[j]);
    const band = p?.deaf ? 'None' : bandOf(loss);
    if (band !== 'None' || p) out.push({ i, j, key: k, loss, band, pin: !!p });
  }
  return out;
}

export function flood(src: number) {
  MB.nodes.forEach(n => (n.hop = null));
  const adj: number[][] = MB.nodes.map((): number[] => []);
  for (const l of pairs()) {
    if (l.band === 'None') continue;
    if (l.band === 'Weak' && Math.random() < 0.5) continue;
    adj[l.i].push(l.j); adj[l.j].push(l.i);
  }
  const hop: (number | null)[] = MB.nodes.map((): number | null => null); hop[src] = 0;
  let front = [src]; let h = 0; const seq: [number, number, number][] = [];
  while (front.length) {
    const nx: number[] = [];
    for (const a of front) for (const b of adj[a]) if (hop[b] == null) { hop[b] = h + 1; nx.push(b); seq.push([a, b, h]); }
    front = nx.filter(i => MB.nodes[i].k !== 'c'); h++;
  }
  MB.nodes[src].hop = 0;
  for (const [a, b, hh] of seq) setTimeout(() => { MB.pulses.push({ a, b, t0: performance.now() }); W.tx[a] = performance.now(); (W.rx[b] ??= []).push(-80 - Math.round(Math.random() * 35)); if (W.rx[b].length > 24) W.rx[b].shift(); setTimeout(() => (MB.nodes[b].hop = hop[b]), 550); }, hh * 700 + 50);
  return { reached: seq.length, of: MB.nodes.length - 1, hops: h - 1, hop };
}

// sendMsg floods a message from src and records who got it. A direct message
// only counts as delivered at its target; a channel message at every companion
// and room server it reaches.
export function sendMsg(src: number, text: string, to: string) {
  const r = flood(src);
  const got: { name: string; hops: number }[] = [];
  MB.nodes.forEach((n, i) => {
    if (i === src || r.hop[i] == null) return;
    const wants = to.startsWith('#') || to === 'Public' ? n.k === 'c' || n.k === 's' : n.name === to;
    if (wants) {
      got.push({ name: n.name, hops: r.hop[i]! });
      setTimeout(() => { n.bubble = text; setTimeout(() => { n.bubble = undefined; }, 3500); }, r.hop[i]! * 700 + 500);
    }
  });
  MB.msgs.unshift({ from: MB.nodes[src].name, to, text, at: Date.now(), got });
  return { got, missed: to.startsWith('#') || to === 'Public' ? MB.nodes.filter((n, i) => i !== src && (n.k === 'c' || n.k === 's') && r.hop[i] == null).map(n => n.name) : got.length ? [] : [to] };
}

// Instruments are breadboard widgets wired to one node. Readings are drawn
// from a demo clock: a day lasts a minute so solar charging is visible.
export type Widget = { id: number; type: string; x: number; y: number; node: number; hist: number[]; cfg: any };
export const INSTRUMENTS = [
  { id: 'battery', name: 'Battery', what: 'Pick chemistry and capacity', wire: '#E23D4E' },
  { id: 'solar', name: 'Solar panel', what: 'A real day of sun for a place', wire: '#F2B705' },
  { id: 'usb', name: 'USB power', what: 'Wall adapter, power bank or computer', wire: '#9A93B8' },
  { id: 'meter', name: 'Current meter', what: 'mA now, spikes on transmit', wire: '#F2B705' },
  { id: 'airtime', name: 'Airtime', what: 'Share of time transmitting', wire: '#7C5CFF' },
  { id: 'scope', name: 'Signal scope', what: 'Strength of each packet heard', wire: '#2A9DB0' },
  { id: 'graph', name: 'Current graph', what: 'mA over time, average, mAh a day', wire: '#F2B705' },
  { id: 'traffic', name: 'Traffic generator', what: 'Replays a real day from CoreScope', wire: '#FF7A3D' },
] as const;
export type Gen = { src: string; repeater: string; day: string; speed: number; on: boolean; pos: number; sent: number; acc: number; vis: number };
export const W = $state({ list: [] as Widget[], seq: 1, batt: {} as Record<number, number>, tx: {} as Record<number, number>, rx: {} as Record<number, number[]>, ma: {} as Record<number, number[]>, gen: {} as Record<number, Gen>, hour: 8, speed: 120 });

// Sample shape of a day at one Fife repeater, packets per hour. The real
// generator pulls this from CoreScope for the chosen repeater and day.
export const DAY = [22, 15, 11, 9, 8, 10, 18, 35, 52, 60, 64, 70, 74, 72, 69, 71, 80, 96, 118, 131, 122, 98, 66, 40];
export const MIX = [['Adverts', 38], ['Channel messages', 31], ['Direct messages', 18], ['Acks', 9], ['Other', 4]] as const;
export const SOURCES = ['Everything this repeater heard', 'All floods in #sco', 'Only adverts', 'Sample: busy evening'];
export const REPEATERS = ['Pole (Glenrothes)', 'West Lomond', 'Lucklaw Hill', 'Kellie Law', 'Bishop Hill'];
export const SPEEDS: [number, string][] = [[120, 'a day in 2 minutes'], [600, 'a day in 10 minutes'], [86400, 'real time']];

export function maNow(node: number, now: number) {
  const tx = now - (W.tx[node] ?? -1e9) < 160;
  return tx ? 118 : 13.6 + (Math.sin(now / 900 + node) + 1) * 0.6;
}

// modelMa is the true average: idle receive plus airtime for this hour's
// packet rate (about 0.35 s on air per relay at SF8, 104 mA above idle).
export function modelMa(node: number) {
  const g = W.list.find(w => w.type === 'traffic' && w.node === node);
  const perHour = g && W.gen[g.id]?.on ? DAY[Math.floor(W.hour)] : 0;
  return 14.2 + (perHour * 0.35 * 104) / 3600;
}

// relayFrom: a packet arrives at node i from outside the bench and the node
// repeats it to everyone it hears.
export function relayFrom(i: number) {
  if (isFlat(i)) return;
  const now = performance.now();
  W.tx[i] = now;
  for (const l of pairs()) {
    if (l.band === 'None' || (l.i !== i && l.j !== i)) continue;
    const b = l.i === i ? l.j : l.i;
    MB.pulses.push({ a: i, b, t0: now });
    (W.rx[b] ??= []).push(-80 - Math.round(Math.random() * 35)); if (W.rx[b].length > 24) W.rx[b].shift();
  }
}

export function nearestNode(x: number, y: number, max = 190) {
  let best = -1, bd = max;
  MB.nodes.forEach((n, i) => { const d = Math.hypot(n.x - x, n.y - y); if (d < bd) { bd = d; best = i; } });
  return best;
}
export function addWidget(type: string, x: number, y: number, wire?: number) {
  const node = wire ?? nearestNode(x, y);
  const id = W.seq++;
  const cfg = type === 'battery' ? { chem: CHEMS[0][0], mah: 3000 } : type === 'solar' ? { watts: 5, area: AREAS[0][0], day: SUNDAYS[0][0] } : type === 'usb' ? { src: USBS[0] } : {};
  W.list.push({ id, type, x, y, node, hist: [], cfg });
  if (type === 'traffic') W.gen[id] = { src: SOURCES[0], repeater: REPEATERS[0], day: 'Yesterday', speed: 120, on: false, pos: 0, sent: 0, acc: 0, vis: 0 };
  if (node >= 0 && W.batt[node] == null) W.batt[node] = 78;
}

// Power supplies. Batteries, USB and solar are widgets wired to a node; a
// node with none of them is on the bench supply and never runs flat.
export const CHEMS: [string, number][] = [['Li-ion 18650', 3.7], ['LiPo pouch', 3.7], ['LiFePO4', 3.2], ['3 x AA alkaline', 4.5]];
export const USBS = ['5 V wall adapter', 'Power bank, 10,000 mAh', 'Computer USB port'];
// Sun: the real build takes hourly shortwave radiation for the place and day
// from Open-Meteo's history. These are sample curves of the same shape.
export const AREAS: [string, number][] = [['Glenrothes, Fife', 1], ['Edinburgh', 1], ['Aberdeen', 0.9], ['Fort William', 0.7]];
export const SUNDAYS: [string, number, number, number, number][] = [
  // name, sunrise, sunset, clear-sky peak (fraction of panel rating), cloud factor
  ['Yesterday, overcast with bright spells', 8.7, 15.6, 0.28, 0.4],
  ['Last Saturday, clear', 8.6, 15.6, 0.3, 0.95],
  ['Shortest day', 8.8, 15.5, 0.25, 0.55],
  ['Midsummer', 4.5, 22.0, 1.0, 0.85],
];
export function sunNow(cfg: any, hour: number) {
  const d = SUNDAYS.find(x => x[0] === cfg.day) ?? SUNDAYS[0];
  const a = AREAS.find(x => x[0] === cfg.area)?.[1] ?? 1;
  if (hour < d[1] || hour > d[2]) return 0;
  const clear = Math.sin(((hour - d[1]) / (d[2] - d[1])) * Math.PI) * d[3];
  const spells = d[4] < 0.6 ? 0.55 + 0.45 * Math.abs(Math.sin(hour * 2.3)) : 1;
  return Math.max(0, clear * d[4] * spells * a);
}
export const supply = (node: number) => ({
  batt: W.list.find(w => w.type === 'battery' && w.node === node),
  usb: W.list.find(w => w.type === 'usb' && w.node === node),
  solar: W.list.find(w => w.type === 'solar' && w.node === node),
});
export const isFlat = (node: number) => { const s = supply(node); return !!s.batt && !s.usb && (W.batt[node] ?? 78) <= 0; };
export const fmtHour = (h: number) => `${String(Math.floor(h)).padStart(2, '0')}:${String(Math.floor((h % 1) * 60)).padStart(2, '0')}`;

// powerStep moves every battery on by dt real seconds of bench time.
export function powerStep(dt: number, now: number) {
  const simH = (dt * 24) / W.speed;
  const seen = new Set<number>();
  for (const w of W.list) {
    if (w.type !== 'battery' || w.node < 0 || seen.has(w.node)) continue;
    seen.add(w.node);
    const s = supply(w.node);
    let ma = s.usb ? -500 : modelMa(w.node);
    if (s.solar) ma -= (s.solar.cfg.watts * sunNow(s.solar.cfg, W.hour) / 3.7) * 1000 * 0.8;
    const pct = (W.batt[w.node] ?? 78) - ((ma * simH) / w.cfg.mah) * 100;
    W.batt[w.node] = Math.max(0, Math.min(100, pct));
  }
}
