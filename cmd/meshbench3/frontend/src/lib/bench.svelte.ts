// Breadboard state: a network with no map. Its nodes and pinned links are
// its own, separate from whatever real network is open.

export type BNode = { k: string; x: number; y: number; name: string; hop: number | null; bubble?: string; build?: string; board?: string; bbuild?: string; dev?: string; devOpen?: boolean; ox?: number; oy?: number; phone?: { ox: number; oy: number }; script?: string; scriptSaid?: string };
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

// Devices are real boards, run emulated so their screens are the firmware's
// own output, or a real phone app talking to a companion over Bluetooth.
// board is the profile a device boots as; the phone has none.
export const DEVICES: { id: string; name: string; k: string; screen: string; what: string; board?: string }[] = [
  { id: 'tdeck', name: 'LilyGO T-Deck', k: 'c', screen: 'tft', what: 'Colour screen and keyboard', board: 'LilyGo_TDeck' },
  { id: 'heltec', name: 'Heltec V3', k: 'c', screen: 'oled', what: 'Tiny OLED, one button', board: 'Heltec_v3' },
  { id: 'p1', name: 'SenseCAP Solar', k: 'r', screen: 'led', what: 'Solar repeater, LEDs only', board: 'SenseCap_Solar' },
];
export const devOf = (n: BNode) => DEVICES.find(d => d.id === n.dev);
// A phone is not on the mesh: the MeshCore app talks to one companion radio
// over Bluetooth, and that radio is the node. So it attaches to a companion
// rather than standing on the board itself.
export const PHONE = { id: 'phone', name: 'Phone app', k: 'c', screen: 'phone', what: 'Talks to a companion over Bluetooth' };
export function attachPhone(i: number): string | void {
  const n = MB.nodes[i];
  if (!n) return 'A phone connects to a companion radio over Bluetooth: drop it on one.';
  if (n.k !== 'c') return `A phone connects to a companion radio over Bluetooth, not to a ${n.k === 'r' ? 'repeater' : 'room server'}: drop it on a companion.`;
  n.phone ??= { ox: n.x > 500 ? 60 : -60, oy: -170 };
}
// The build a new node runs on this computer: the newest official release in
// the firmware library, one already on disk before one still to download;
// until the library has answered, the release this was last checked against.
export const HOST = $state({ newest: {} as Record<string, string> });
const LAST_CHECKED: Record<string, string> = { r: 'repeater-v1.17.1', s: 'room-server-v1.17.1', c: 'companion-v1.17.1' };
export const buildFor = (k: string) => (k === 'o' ? '' : HOST.newest[k] ?? LAST_CHECKED[k] ?? LAST_CHECKED.c);

export const TEMPLATES: Record<string, { label: string; what: string; isolated?: boolean; make: () => { n: [string, number, number, string][]; pins?: Record<string, BLink> } }> = {
  power: { label: 'A day of real traffic', what: 'One repeater fed a day from CoreScope, current graph and battery wired up', make: () => ({ n: [['r', 520, 330, 'Repeater', 'p1'], ['c', 780, 260, 'Companion A'], ['c', 780, 420, 'Companion B']] as any }) },
  devices: { label: 'T-Deck to a phone', what: 'A T-Deck, one repeater, and a companion with the phone app on it over Bluetooth', make: () => ({ n: [['c', 230, 330, 'T-Deck', 'tdeck'], ['r', 500, 330, 'Repeater'], ['c', 770, 330, 'Companion']] as any }) },
  hidden: { label: 'Hidden terminal', what: 'Two companions that cannot hear each other, one relay between', make: () => ({ n: [['c', 250, 280, 'Companion A'], ['r', 500, 280, 'Relay'], ['c', 750, 280, 'Companion C']] }) },
  chain: { label: 'Chain of five', what: 'Each repeater hears only its neighbours', make: () => ({ n: [0, 1, 2, 3, 4].map(i => ['r', 160 + i * 170, 280, 'R' + (i + 1)] as [string, number, number, string]) }) },
  star: { label: 'Star', what: 'One busy repeater, six companions', make: () => ({ n: [['r', 500, 280, 'Hub'] as [string, number, number, string]].concat([0, 1, 2, 3, 4, 5].map(i => ['c', 500 + Math.cos(i * 1.047) * 190, 280 + Math.sin(i * 1.047) * 170, 'Companion ' + (i + 1)] as [string, number, number, string])) }) },
  ring: { label: 'Ring', what: 'Two ways round; watch duplicates', make: () => ({ n: [0, 1, 2, 3, 4, 5].map(i => ['r', 500 + Math.cos(i * 1.047) * 210, 280 + Math.sin(i * 1.047) * 185, 'R' + (i + 1)] as [string, number, number, string]) }) },
  compare: { label: 'Compare two firmwares', what: 'One recorded day into two repeaters that cannot hear each other, batteries and a side-by-side readout', isolated: true, make: () => ({ n: [['r', 470, 170, 'Repeater A', 'p1'], ['r', 470, 450, 'Repeater B', 'p1']] as any }) },
  pole: { label: 'Pole to Lucklaw', what: 'The real OTA route, with the weak first hop pinned', make: () => ({ n: [['c', 140, 360, 'Pole companion'], ['r', 320, 270, 'Pole'], ['r', 560, 210, 'West Lomond'], ['r', 800, 290, 'Lucklaw'], ['c', 880, 420, 'Lucklaw companion']], pins: { '1-2': { ab: 141.5, ba: 141.5 } } }) },
};

// emptyBoard clears everything drawn: an empty breadboard is a real choice,
// and stays empty until something is dropped on it.
export function emptyBoard() {
  MB.nodes = []; MB.pins = {}; MB.msgs = []; MB.sel = -1; MB.link = '';
  W.list = []; W.batt = {}; W.rx = {}; W.gen = {}; W.trace = {}; W.cmp = {};
}

export function loadTemplate(id: string) {
  const t = TEMPLATES[id].make();
  MB.nodes = t.n.map(([k, x, y, name, dev]: any) => ({ k, x, y, name, hop: null as number | null, build: buildFor(k), dev, board: DEVICES.find(d => d.id === dev)?.board, devOpen: !!dev && dev !== 'p1', ox: x < 400 ? -40 : x > 600 ? 40 : 0, oy: -150 }));
  MB.msgs = [];
  W.list = []; W.batt = {}; W.rx = {}; W.gen = {}; W.trace = {}; W.cmp = {};
  for (const k of Object.keys(avgMa)) delete avgMa[k];
  for (const k of Object.keys(flat)) delete flat[k];
  if (id === 'power') { addWidget('traffic', 270, 330, 0); addWidget('graph', 520, 150, 0); addWidget('battery', 450, 480, 0); addWidget('solar', 590, 480, 0); }
  if (id === 'devices') { MB.nodes[2].phone = { ox: 40, oy: -150 }; addWidget('battery', 430, 470, 1); addWidget('solar', 575, 470, 1); addWidget('meter', 500, 175, 1); addWidget('usb', 160, 470, 0); }
  if (id === 'compare') {
    // Mirrors: the same feed, the same pack and panel, and out of each
    // other's reach, so the firmware is the only difference.
    addWidget('traffic', 150, 310, 0); W.list[W.list.length - 1].also = [1];
    for (const i of [0, 1]) {
      const y = MB.nodes[i].y, out = i ? 1 : -1;
      addWidget('battery', 350, y + out * 10, i); W.list[W.list.length - 1].cfg = { chem: CHEMS[0][0], cell: 3200, fitted: [true, true, true, true], mah: 12800 };
      addWidget('solar', 590, y + out * 10, i); Object.assign(W.list[W.list.length - 1].cfg, { watts: 1.5, tilt: 0, charger: 'own' });
    }
    addWidget('compare', 830, 310, 0); W.list[W.list.length - 1].also = [1];
    import('./emu.svelte').then(m => m.pairBoards());
  }
  MB.pins = TEMPLATES[id].isolated ? { ...(t.pins ?? {}) } : { ...byDistance(), ...(t.pins ?? {}) };
  MB.sel = 0; MB.link = '';
}

export function key(i: number, j: number) { return Math.min(i, j) + '-' + Math.max(i, j); }
export function distLoss(a: BNode, b: BNode) { return Math.round(96 + Math.hypot(a.x - b.x, a.y - b.y) * 0.13); }
export function bandOf(loss: number) { const m = 140 - loss; return m > 14 ? 'Strong' : m > 4 ? 'OK' : m > 0 ? 'Weak' : 'None'; }

// pairs are the links somebody drew. Two nodes hear each other only when
// linked: where they sit on the board is layout, not range.
export function pairs() {
  const out: { i: number; j: number; key: string; loss: number; band: string }[] = [];
  for (const [k, p] of Object.entries(MB.pins)) {
    const [i, j] = k.split('-').map(Number);
    if (p.deaf || !MB.nodes[i] || !MB.nodes[j]) continue;
    const loss = Math.max(p.ab, p.ba);
    out.push({ i, j, key: k, loss, band: bandOf(loss) });
  }
  return out;
}

// byDistance draws the links a layout implies, as a template or an older
// saved board meant them: close pairs linked, strength by how close.
export function byDistance() {
  const out: Record<string, BLink> = {};
  for (let i = 0; i < MB.nodes.length; i++) for (let j = i + 1; j < MB.nodes.length; j++) {
    const loss = distLoss(MB.nodes[i], MB.nodes[j]);
    if (bandOf(loss) !== 'None') out[key(i, j)] = { ab: loss, ba: loss };
  }
  return out;
}

// removeNode takes node i off the board with its links and wires; every
// later node moves down one, and its links and wires with it.
export function removeNode(i: number) {
  const at = (n: number) => (n > i ? n - 1 : n);
  const pins: Record<string, BLink> = {};
  for (const [k, p] of Object.entries(MB.pins)) {
    const [a, b] = k.split('-').map(Number);
    if (a !== i && b !== i) pins[key(at(a), at(b))] = p;
  }
  for (const w of W.list) {
    const keep = fed(w).filter(x => x !== i).map(at);
    w.node = keep[0] ?? -1; w.also = keep.slice(1);
  }
  MB.nodes.splice(i, 1); MB.pins = pins; MB.sel = -1; MB.link = '';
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

// Instruments are breadboard widgets wired to one node. The power ones read
// the bench's session through node.power, on the run's own clock.
export type Widget = { id: number; type: string; x: number; y: number; node: number; also?: number[]; side?: 'top' | 'right' | 'bottom' | 'left'; hist: number[]; cfg: any };
export const INSTRUMENTS = [
  { id: 'battery', name: 'Battery', what: 'Pick chemistry and capacity', wire: '#E23D4E' },
  { id: 'solar', name: 'Solar panel', what: 'Measured sun for a real day and place', wire: '#F2B705' },
  { id: 'usb', name: 'USB power', what: 'Wall adapter, power bank or computer', wire: '#9A93B8' },
  { id: 'meter', name: 'Current meter', what: 'mA now, spikes on transmit', wire: '#F2B705' },
  { id: 'airtime', name: 'Airtime', what: 'Share of time transmitting', wire: '#7C5CFF' },
  { id: 'scope', name: 'Signal scope', what: 'Strength of each packet heard', wire: '#2A9DB0' },
  { id: 'graph', name: 'Current graph', what: 'mA over time, average, mAh a day', wire: '#F2B705' },
  { id: 'traffic', name: 'Traffic generator', what: 'Flies a recorded day into every repeater wired to it', wire: '#FF7A3D' },
  { id: 'compare', name: 'Comparison', what: 'Repeaters side by side, saved as CSV', wire: '#338ced' },
] as const;
// Instruments that wire to several nodes at once.
export const MULTI = new Set(['traffic', 'compare']);
// A comparison's series colours, in fixed order, checked against the board's dark ground.
export const SERIES = ['#338ced', '#e76624'];
export type Gen = { src: string; repeater: string; day: string; on: boolean; pos: number; sent: number; acc: number; vis: number; file?: string; total?: number; loaded?: boolean; said?: string;
  // from and to are the window of the recorded day flown, as UTC times of day
  // like '22:00'; from is the run's zero. Absent: the whole day.
  from?: string; to?: string };
// startClock is the time of day the run's zero stands for: a generator flying
// its day from 22:00 starts the run at 22:00, and the sun and every clock on
// the bench follow it.
export function startClock() {
  return Object.values(W.gen).find(g => g.file && g.from)?.from ?? '';
}
export const clockHours = (c: string) => { const [h, m] = c.split(':').map(Number); return (h || 0) + (m || 0) / 60; };
// replayWindow is the start and end a generator's replay.frames is given.
// Not from and to: the window reads those as node names.
export const replayWindow = (g: Gen) => ({ ...(g.from ? { start: g.from } : {}), ...(g.to ? { end: g.to } : {}) });
export const W = $state({ list: [] as Widget[], seq: 1, batt: {} as Record<number, number>, tx: {} as Record<number, number>, rx: {} as Record<number, number[]>, trace: {} as Record<number, { t: number; v: number }[]>, gen: {} as Record<number, Gen>, hour: 0,
  cmp: {} as Record<number, CmpSample[]> });
// One reading of every node a comparison is wired to, at a moment of run time.
export type CmpRow = { ma: number; mah: number; soc: number; volts: number; tx_s: number };
export type CmpSample = { t: number; by: Record<string, CmpRow> };

// Sample shape of a day at one Fife repeater, packets per hour. The real
// generator pulls this from CoreScope for the chosen repeater and day.
export const DAY = [22, 15, 11, 9, 8, 10, 18, 35, 52, 60, 64, 70, 74, 72, 69, 71, 80, 96, 118, 131, 122, 98, 66, 40];
export const MIX = [['Adverts', 38], ['Channel messages', 31], ['Direct messages', 18], ['Acks', 9], ['Other', 4]] as const;
export const newGen = (): Gen => ({ src: SOURCES[0], repeater: REPEATERS[0], day: 'Yesterday', on: false, pos: 0, sent: 0, acc: 0, vis: 0 });
export const SOURCES = ['Everything this repeater heard', 'All floods in #sco', 'Only adverts', 'Sample: busy evening'];
export const REPEATERS = ['Pole (Glenrothes)', 'West Lomond', 'Lucklaw Hill', 'Kellie Law', 'Bishop Hill'];

// maNow is the current at this instant: the SX1262's transmit current at 22
// dBm while the session has the node on the air, its listening current
// otherwise - the datasheet figures node.power averages over the run.
export function maNow(node: number, now: number) {
  return now - (W.tx[node] ?? -1e9) < 300 ? 118 : 14;
}

// modelMa is the run's average current at a node, as its session measured
// it from the firmware's own airtime; zero until node.power has answered.
export const avgMa: Record<string, number> = $state({});
export function modelMa(node: number) { return avgMa[MB.nodes[node]?.name] ?? 0; }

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
// How far back a current graph keeps, in run seconds; 0 keeps the whole run
// and grows forward from the first sample.
export const SPANS: [string, number][] = [['30 s', 30], ['1 min', 60], ['10 min', 600], ['1 hour', 3600], ['1 day', 86400], ['Whole run', 0]];
const KEEP = 600;

// record adds one sample to graph w at run time t. Points are on the run's
// clock, not the screen's, so a run at ten times speed fills ten times the
// span; a stopped run adds nothing, and a run that restarted starts afresh.
export function record(w: Widget, t: number, v: number) {
  const pts = (W.trace[w.id] ??= []);
  const last = pts[pts.length - 1];
  if (w.cfg.paused || (last && t === last.t)) return;
  if (last && t < last.t) pts.length = 0;
  pts.push({ t, v });
  if (w.cfg.span) while (pts.length && pts[0].t < t - w.cfg.span * 1000) pts.shift();
  // Past KEEP points, every other one goes: the shape survives, the memory
  // stays flat however long it records.
  if (pts.length > KEEP) W.trace[w.id] = pts.filter((_, k) => k % 2 === 0 || k === pts.length - 1);
}

// fed is every node an instrument is wired to: one, or for a traffic
// generator, as many repeaters as it feeds.
export const fed = (w: Widget) => [w.node, ...(w.also ?? [])].filter(x => x >= 0);
// FEEDER is the node in the session a generator's frames fly from: no
// firmware, so it adds nothing of its own, linked strongly to each repeater
// the generator feeds and to nothing else.
export const FEEDER = 'Traffic feeder';

// wireTo moves an instrument's jumper to node i, or off every node at -1.
// A node that has never had a battery reading starts full.
export function wireTo(w: Widget, i: number, side?: Widget['side']) {
  // A generator feeds every repeater wired to it: another node is added,
  // one already wired comes off, and off into space unplugs them all.
  if (MULTI.has(w.type) && i >= 0) {
    const all = fed(w);
    const next = all.includes(i) ? all.filter(x => x !== i) : [...all, i];
    w.node = next[0] ?? -1; w.also = next.slice(1);
    if (side) w.side = side;
    return;
  }
  if (MULTI.has(w.type)) w.also = [];
  w.node = i;
  if (side) w.side = side;
  if (i >= 0 && W.batt[i] == null) W.batt[i] = 100;
}
export function addWidget(type: string, x: number, y: number, wire?: number) {
  const node = wire ?? -1;
  const id = W.seq++;
  const cfg = type === 'graph' ? { span: 60, paused: false, fit: false } : type === 'battery' ? { chem: CHEMS[0][0], mah: 3000 } : type === 'solar' ? { watts: 5, area: PLACES[0][0], day: darkestDay(), tilt: 60, facing: 180 } : type === 'usb' ? { src: USBS[0] } : {};
  W.list.push({ id, type, x, y, node, hist: [], cfg });
  if (type === 'traffic') W.gen[id] = newGen();
  if (node >= 0 && W.batt[node] == null) W.batt[node] = 100;
}

// Power supplies. Batteries, USB and solar are widgets wired to a node; a
// node with none of them is on the bench supply and never runs flat.
export const CHEMS: [string, number][] = [['Li-ion 18650', 3.7], ['LiPo pouch', 3.7], ['LiFePO4', 3.2], ['3 x AA alkaline', 4.5]];
export const USBS = ['5 V wall adapter', 'Power bank, 10,000 mAh', 'Computer USB port'];
// Places a bench panel can stand: a breadboard has no map, and the sun
// depends on where.
export const PLACES: [string, number, number][] = [
  ['Glenrothes, Fife', 56.195, -3.177], ['Edinburgh', 55.953, -3.188], ['Aberdeen', 57.149, -2.094],
  ['Fort William', 56.819, -5.105], ['Lerwick, Shetland', 60.155, -1.145], ['London', 51.507, -0.128],
];
// darkestDay is the winter solstice of the last year the weather archive
// holds whole, the day a solar node is most likely to fail.
export function darkestDay() {
  return `${new Date(Date.now() - 8 * 864e5).getUTCFullYear() - 1}-12-21`;
}
export const lastArchiveDay = () => `${new Date(Date.now() - 8 * 864e5).getUTCFullYear() - 1}-12-31`;
export const supply = (node: number) => ({
  batt: W.list.find(w => w.type === 'battery' && w.node === node),
  usb: W.list.find(w => w.type === 'usb' && w.node === node),
  solar: W.list.find(w => w.type === 'solar' && w.node === node),
});
export const flat: Record<string, boolean> = $state({});
export const isFlat = (node: number) => !!flat[MB.nodes[node]?.name];
export const fmtHour = (h: number) => `${String(Math.floor(h)).padStart(2, '0')}:${String(Math.floor((h % 1) * 60)).padStart(2, '0')}`;
