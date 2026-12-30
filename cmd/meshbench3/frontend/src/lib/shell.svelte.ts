// What a script can ask of the window. The shell's verbs arrive here as
// events and are carried out the way the same click would be, through the
// same functions; the window reports back what it shows, which is what
// shell.state answers.
import { freeSpot } from './place';
import { Events } from '@wailsio/runtime';
import { B } from './api';
import { S, D, toast, UI, setScale, setSizes, resetLayout } from './store.svelte';
import { MT, camera } from './maptool.svelte';
import { openNet, switchField, title, F, closeBoard } from './files.svelte';
import { MB, W, CHEMS, supply, PARTS, loadTemplate, emptyBoard, TEMPLATES, key, attachPhone, wireTo, buildFor } from './bench.svelte';
import { BS, openSavedBoard } from './savedboards.svelte';
import { full, goTo, setMode } from './goto.svelte';
import { arranged, closeDocked, docking, openDocked, rearrange, setDocking } from './docks.svelte';
import { toolId } from './panels.svelte';
import { runOn, runHere, settle, fitCells, panelOn, profileOf } from './emu.svelte';

type Ask = { verb: string; params: Record<string, any> | null };

const benchNode = (name?: string) => MB.nodes.findIndex(n => n.name === name);

// handlers, by verb. Each returns nothing on success or the reason it could
// not be done, which the window says as a toast: the verb itself has already
// answered "asked".
const handlers: Record<string, (p: Record<string, any>) => string | void> = {
  'shell.view': p => {
    // An item of Full mode by its id, such as fleet or import, opens with its
    // mode around it.
    if (p.item) {
      const m = D.modes.find(x => x.groups.some(g => g.items.some(it => it.id === p.item)));
      if (!m) return `No item called ${p.item}: ${D.modes.flatMap(x => x.groups.flatMap(g => g.items.map(it => it.id))).join(', ')}.`;
      S.sel = { kind: 'none' }; goTo(m.id, String(p.item));
      return;
    }
    const v = String(p.view ?? '');
    if (v === 'guided') { S.guided = true; S.home = false; return; }
    if (v === 'full') { full(); return; }
    if (v === 'start') { S.home = true; S.guided = true; return; }
    if (v === 'map' || v === 'field') { S.lens = 'map'; S.home = false; S.flow = ''; return; }
    if (v === 'breadboard' || v === 'bench') { S.lens = 'bench'; S.home = false; S.flow = ''; return; }
    return `No view called ${v}: guided, full, start, map or breadboard.`;
  },
  // The classic app's window verbs arrive as these, translated in classic.go.
  'shell.mode': p => {
    if (!D.modes.some(m => m.id === p.mode)) return `No mode called ${p.mode}.`;
    S.item = ''; setMode(String(p.mode));
  },
  'shell.dock': p => { S.guided = false; S.home = false; S.lens = 'map'; S.dock = String(p.tab ?? 'Timeline'); if (docking()) openDocked(S.dock); },
  'shell.close': () => { if (docking() && toolId()) closeDocked(toolId()); S.item = ''; },
  'shell.system': p => { F.system = String(p.section ?? 'help') as any; },
  'shell.reset': () => resetLayout(),
  'shell.scale': p => { const x = Number(p.scale); if (!(x >= 0.5 && x <= 3)) return `A text size between 0.5 and 3, not ${p.scale}.`; setScale(x); },
  'shell.camera': p => { if (!camera(p)) return 'The map is not on screen: show the Field first.'; },
  'shell.filter': p => { MT.name = String(p.query ?? ''); },
  'shell.tool': p => { MT.tool = (p.tool ?? '') as any; },
  'shell.layer': p => { if (p.name in MT.layers) MT.layers[p.name] = !!p.on; },
  'shell.arrange': p => {
    // A saved view put back: Guided or Full, the mode and item, the Dock's
    // tab, the Field or the Breadboard, the text size and the parts' sizes.
    S.home = false; S.flow = ''; S.guided = !!p.guided;
    if (p.mode) S.mode = String(p.mode);
    S.item = String(p.item ?? '');
    if (p.dock) S.dock = String(p.dock);
    if (p.lens === 'bench' || p.lens === 'map') S.lens = p.lens;
    if (p.scale) setScale(Number(p.scale));
    if (p.sizes) setSizes(p.sizes);
    if (p.docks) rearrange(p.docks);
    if (typeof p.docking === 'boolean') setDocking(p.docking);
  },
  'shell.open': p => {
    // A network by name, as File > Open does: beside any already open.
    if (!p.name) return 'shell.open needs the name of a network';
    openNet(String(p.name));
  },
  'shell.field': p => {
    // An open network behind the one in front, by its name, brought forward.
    const want = String(p.name ?? '').toLowerCase();
    const o = (D.view?.others ?? []).find(x => [x.name, x.project, title(x.name || x.project)].some(n => n.toLowerCase().includes(want)));
    if (!want || !o) return `No network called ${p.name} open behind this one: ${(D.view?.others ?? []).map(x => title(x.name || x.project)).join(', ') || 'none is'}.`;
    switchField(o.index);
  },
  'shell.bench': p => {
    // A saved board by name, as Open would.
    if (p.saved) { openSavedBoard(String(p.saved)); return ''; }
    const t = String(p.template ?? '');
    const id = Object.keys(TEMPLATES).find(k => k === t || TEMPLATES[k].label.toLowerCase() === t.toLowerCase());
    if (t && !id) return `No template called ${t}: ${Object.values(TEMPLATES).map(x => x.label).join(', ')}.`;
    BS.saved = ''; MB.name = 'Breadboard 1';
    if (id) { loadTemplate(id); settle(); } else emptyBoard();
    S.lens = 'bench'; S.flow = ''; S.home = false;
  },
  // nodes.place on the breadboard: a part added to the drawing, as the Parts
  // list would, in the first clear spot; the session is synced from it.
  'shell.place': p => {
    if (S.lens !== 'bench') return 'Open the breadboard first.';
    const name = String(p.name ?? ''), k = String(p.kind ?? 'r');
    if (!name || !PARTS.some(x => x.k === k)) return `Cannot place ${name || 'a part'} as ${k}.`;
    if (benchNode(name) >= 0) return `${name} is already on the breadboard.`;
    MB.nodes.push({ k, ...freeSpot(MB.nodes), name, build: buildFor(k), ox: 0, oy: -150 });
  },
  // bench.clear and bench.close, from a script: the same as Start from >
  // Clear the bench and the tab's close button.
  'shell.clear_bench': () => { emptyBoard(); },
  'shell.close_bench': () => { if (F.board) closeBoard(); },
  'shell.select': p => {
    if (S.lens === 'bench') {
      const i = benchNode(p.node);
      if (i < 0) return `No ${p.node} on the breadboard.`;
      MB.sel = i; MB.link = '';
      return;
    }
    const i = D.nodes.findIndex(n => n.name === p.node);
    if (i < 0) return `No ${p.node} in this network.`;
    S.sel = { kind: 'node', i } as any;
  },
  'shell.tab': p => { S.ntab = String(p.tab ?? 'Overview'); },
  'shell.runs_on': p => {
    const n = MB.nodes[benchNode(p.node)];
    if (!n) return `No ${p.node} on the breadboard.`;
    const board = String(p.board ?? '');
    if (!board || board === 'here') { runHere(n); return; }
    if (!profileOf(board)) return `${board} is not a board that can be emulated.`;
    runOn(n, board);
  },
  'shell.battery': p => {
    const i = benchNode(p.node), n = MB.nodes[i];
    const sup = profileOf(n?.board)?.supply;
    if (!n || !sup) return `${p.node} is not on a board with battery slots.`;
    // Asked only for its charge or cable, the battery that is fitted stays.
    const state = p.charge_pct != null || p.console_cable != null;
    if (!state || p.cells != null || !supply(i).batt) {
      const cells = Math.max(0, Math.min(sup.slots, Number(p.cells ?? sup.slots)));
      const chem = CHEMS.find(c => c[0] === p.chemistry)?.[0] ?? 'Li-ion 18650';
      fitCells(i, Array.from({ length: sup.slots }, (_, j) => j < cells), Number(p.cell_mah ?? 3000), chem);
    }
    const batt = supply(i).batt;
    if (!batt) return;
    if (p.charge_pct != null) batt.cfg.charge = Math.max(0, Math.min(100, Number(p.charge_pct)));
    if (p.console_cable != null) batt.cfg.cableOut = p.console_cable === 'out';
  },
  'shell.link': p => {
    const a = benchNode(p.a), b = benchNode(p.b);
    if (a < 0 || b < 0 || a === b) return `Link needs two nodes on the breadboard: ${p.a} and ${p.b}?`;
    const L = ({ strong: 120, ok: 131, weak: 137 } as Record<string, number>)[String(p.band ?? 'strong').toLowerCase()];
    if (!L) { delete MB.pins[key(a, b)]; return; }
    MB.pins[key(a, b)] = { ab: L, ba: L };
  },
  'shell.wire': p => {
    const from = p.from ? benchNode(p.from) : -1, to = p.node ? benchNode(p.node) : -1;
    const w = W.list.find(w => w.type === p.instrument && w.node === from);
    if (!w) return `No ${p.instrument} ${p.from ? 'on ' + p.from : 'unwired'} to move.`;
    wireTo(w, to, p.side);
  },
  'shell.phone': p => {
    const i = benchNode(p.node);
    if (p.on === false) { if (MB.nodes[i]) MB.nodes[i].phone = undefined; return; }
    return attachPhone(i) ?? undefined;
  },
  'shell.panel': p => {
    const i = benchNode(p.node);
    if (i < 0) return `No ${p.node} on the breadboard.`;
    panelOn(i, p.charger === 'mppt' ? 'mppt' : 'own', p.watts != null ? Number(p.watts) : undefined);
  },
};

let listening = false;
export function listenShell() {
  if (listening) return;
  listening = true;
  Events.On('shell', (e: any) => {
    const a = e.data as Ask, h = handlers[a.verb];
    const why = h ? h(a.params ?? {}) : `The window does not know ${a.verb}.`;
    if (why) toast(why);
  });
  // Tell the shell what is on screen whenever that changes.
  $effect.root(() => {
    $effect(() => {
      const bench = S.lens === 'bench';
      const node = bench ? MB.nodes[MB.sel]?.name ?? '' : (S.sel.kind === 'node' ? D.nodes[(S.sel as any).i]?.name ?? '' : '');
      B.Saw({ lens: S.home ? 'start' : S.lens, node, tab: S.ntab, nodes: bench ? MB.nodes.map(n => n.name) : [],
        mode: S.mode, item: S.item, dock: S.dock, guided: S.guided, scale: UI.scale, sizes: { ...UI.sizes }, docks: arranged(), docking: docking(), layers: { ...MT.layers }, windows: null });
    });
  });
}
