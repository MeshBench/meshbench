<script lang="ts">
  import TestBranch from './TestBranch.svelte';
  import CoreScopeDay from './CoreScopeDay.svelte';
  import CompareYear from './CompareYear.svelte';
  import BoardShelf from './BoardShelf.svelte';
  import { dismiss } from './dismiss';
  import { MB, PARTS, TEMPLATES, DEVICES, PHONE, BOARD_DEV, attachPhone, buildFor, loadTemplate, emptyBoard, pairs, key } from './bench.svelte';
  import { loadEmu, runOn, settle, images, profileOf, boardLabel } from './emu.svelte';
  import { BV, listen, sync, stateOf, bringUp } from './board.svelte';
  import { BB } from './api';
  import { applyBoard, drawing, keepDrawing, restoreDrawing } from './savedboards.svelte';
  import Device from './Device.svelte';
  import PhoneApp from './PhoneApp.svelte';
  import Widget from './Widget.svelte';
  import { W, INSTRUMENTS, SPANS, FEEDER, fed, supply, addWidget, type Gen, nearestNode, wireTo, isFlat, fmtHour, replayWindow, CHEMS, USBS, PLACES, lastArchiveDay, useCapture, setWindow, fmtRun } from './bench.svelte';
  import { P, push, read, runHour } from './power.svelte';
  import PanelAim from './PanelAim.svelte';
  import { watchStarts } from './startup.svelte';
  import { sample } from './recording.svelte';
  import Recorder from './Recorder.svelte';
  import { record as recordCompare, steps, exportCsv } from './compare.svelte';
  import { pickOpen } from './parts.svelte';
  import { floating } from './floating';
  import { open as openMenu, type View as MenuView } from './benchmenu.svelte';
  let readT = 0, reading = false;

  let gpop = $state<null | { id: number; x: number; y: number }>(null);
  let pw = $derived(gpop ? W.list.find(w => w.id === gpop!.id) : null);
  import { KCOL, toast, ensureReady } from './store.svelte';

  let svg: SVGSVGElement;
  let drag: null | { i: number; dx: number; dy: number; moved: boolean } = null;
  let wdrag: null | { id: number; dx: number; dy: number; moved: boolean; cx: number; cy: number } = null;
  // The part of the board in view. 1000 x 580 is the whole board at 100%;
  // smaller is zoomed in. Everything under the pointer is found through the
  // screen transform, so dragging and wiring stay exact at any zoom.
  const BW = 1000, BH = 580, ZMIN = 0.5, ZMAX = 4;
  let vb = $state({ x: 0, y: 0, w: BW, h: BH });
  const zoom = $derived(BW / vb.w);
  let pan = $state<null | { cx: number; cy: number; x: number; y: number; moved: boolean }>(null);
  // zoomAt scales the view by f about a board point, keeping that point still.
  function zoomAt(f: number, px = vb.x + vb.w / 2, py = vb.y + vb.h / 2) {
    const z = Math.min(ZMAX, Math.max(ZMIN, zoom * f)), w = BW / z, h = BH / z;
    vb = { x: px - ((px - vb.x) * w) / vb.w, y: py - ((py - vb.y) * h) / vb.h, w, h };
  }
  function wheel(e: WheelEvent) {
    e.preventDefault();
    const p = pt(e);
    // A pinch on a trackpad arrives as a wheel with ctrl held, in small steps.
    zoomAt(Math.exp(-e.deltaY * (e.ctrlKey ? 0.01 : 0.0015)), p.x, p.y);
  }
  // fitView shows the whole board: the usual frame where every part is in
  // it, otherwise the parts' own extent, as far out as the zoom goes.
  const PAD = 80;
  function fitView() {
    const xs = MB.nodes.map(n => n.x), ys = MB.nodes.map(n => n.y);
    if (!xs.length || (Math.min(...xs) >= PAD / 2 && Math.max(...xs) <= BW - PAD / 2 && Math.min(...ys) >= PAD / 2 && Math.max(...ys) <= BH - PAD)) { vb = { x: 0, y: 0, w: BW, h: BH }; return; }
    const x0 = Math.min(...xs) - PAD, x1 = Math.max(...xs) + PAD, y0 = Math.min(...ys) - PAD, y1 = Math.max(...ys) + PAD * 1.5;
    const z = Math.min(ZMAX, Math.max(ZMIN, Math.min(BW / (x1 - x0), BH / (y1 - y0), 1))), w = BW / z, h = BH / z;
    vb = { x: (x0 + x1) / 2 - w / 2, y: (y0 + y1) / 2 - h / 2, w, h };
  }
  // A board that arrives whole - opened, taken back after a reload, or laid
  // out from Start from - is fitted when a part is out of view, so it is
  // never opened with half its parts off the edge.
  let fittedFor = '';
  $effect(() => {
    const k = `${MB.name}|${MB.nodes.length}`;
    if (k === fittedFor) return;
    const jump = Math.abs(MB.nodes.length - Number(fittedFor.split('|')[1] ?? 0)) > 1 || fittedFor.split('|')[0] !== MB.name;
    fittedFor = k;
    if (!jump) return;
    const out = MB.nodes.some(n => n.x < vb.x || n.x > vb.x + vb.w || n.y < vb.y || n.y > vb.y + vb.h);
    if (out) fitView();
  });
  // phoneOn is the companion whose phone is open: a click on its phone, not a drag.
  let phoneOn = $state('');
  let ddrag: null | { i: number; phone: boolean; sx: number; sy: number; ox: number; oy: number } = null;
  let linking = $state<null | { from: number; x: number; y: number }>(null);
  let wiring = $state<null | { id: number; side: any; x: number; y: number }>(null);
  let partDrag = $state<null | { k: string; x: number; y: number }>(null);
  let pop = $state<null | { x: number; y: number }>(null);
  let tplOpen = $state(false), testing = $state(false);
  // The build each node runs, as the session reports it: what its process was
  // started on where a newer pin waits for the next start. The bench's usual
  // build is the one most of its firmware nodes run, so a node on another
  // stands out on the canvas.
  const viewOf = (name: string) => BV.view?.nodes?.find(x => x.name === name);
  const buildOn = (name: string) => { const v = viewOf(name) as any; return (v?.running || v?.version || '') as string; };
  const pinnedOn = (name: string) => { const v = viewOf(name) as any; return v?.running ? (v.version as string) : ''; };
  const usual = $derived.by(() => {
    const count = new Map<string, number>();
    for (const n of MB.nodes) { if (n.k === 'o') continue; const b = buildOn(n.name); if (b) count.set(b, (count.get(b) ?? 0) + 1); }
    if (count.size < 2) return '';
    return [...count.entries()].sort((a, b) => b[1] - a[1])[0][0];
  });
  let now = $state(performance.now());
  let ps = $derived(pairs());

  $effect(() => {
    let raf = 0;
    const loop = () => {
      now = performance.now();
      MB.pulses = MB.pulses.filter(p => now - p.t0 < 600);
      // One clock, the run's: the hour, the sun and the traffic all follow
      // how far the session has actually got, at whatever speed it reaches.
      W.hour = runHour();
      if (now - readT > 1000 && !reading) { readT = now; reading = true; push().then(read).then(sample).then(recordCompare).then(replayRead).then(readHeard).then(watchStarts).finally(() => (reading = false)); }
      raf = requestAnimationFrame(loop);
    };
    raf = requestAnimationFrame(loop);
    return () => cancelAnimationFrame(raf);
  });

  function pt(e: { clientX: number; clientY: number }) {
    const p = svg.createSVGPoint(); p.x = e.clientX; p.y = e.clientY;
    return p.matrixTransform(svg.getScreenCTM()!.inverse());
  }
  function down(e: PointerEvent) {
    const t = e.target as Element; const p = pt(e);
    // A link or wire started from a menu follows the pointer until this click,
    // and up() finishes it just as it finishes a drag.
    if (e.button === 2) return;
    if (linking || wiring) { svg.setPointerCapture(e.pointerId); return; }
    const h = t.closest('[data-h]') as HTMLElement | null, g = t.closest('[data-b]') as HTMLElement | null, l = t.closest('[data-bl]') as HTMLElement | null;
    const wc = t.closest('[data-wclose]') as HTMLElement | null, wg = t.closest('[data-w]') as HTMLElement | null, ws = t.closest('[data-wsock]') as HTMLElement | null;
    if (ws) { const [id, side] = ws.dataset.wsock!.split(':'); wiring = { id: +id, side, x: p.x, y: p.y }; gpop = null; pop = null; svg.setPointerCapture(e.pointerId); return; }
    if (wc) { W.list = W.list.filter(w => w.id !== +wc.dataset.wclose!); return; }
    if (wg) { const w = W.list.find(w => w.id === +wg.dataset.w!)!; wdrag = { id: w.id, dx: p.x - w.x, dy: p.y - w.y, moved: false, cx: e.clientX, cy: e.clientY }; gpop = null; pop = null; svg.setPointerCapture(e.pointerId); return; }
    const dc = t.closest('[data-devclose]') as HTMLElement | null, dv = t.closest('[data-dev]') as HTMLElement | null;
    if (dc) { const [k, ph] = dc.dataset.devclose!.split(':'), n = MB.nodes[+k]; if (ph) n.phone = undefined; else n.devOpen = false; return; }
    if (dv) { const [k, ph] = dv.dataset.dev!.split(':'), i = +k, n = MB.nodes[i], o = ph ? n.phone! : { ox: n.ox ?? 0, oy: n.oy ?? -150 }; ddrag = { i, phone: !!ph, sx: p.x, sy: p.y, ox: o.ox, oy: o.oy }; MB.sel = i; MB.link = ''; pop = null; svg.setPointerCapture(e.pointerId); return; }
    if (h) { linking = { from: +h.dataset.h!, x: p.x, y: p.y }; svg.setPointerCapture(e.pointerId); return; }
    if (g) { const i = +g.dataset.b!; drag = { i, dx: p.x - MB.nodes[i].x, dy: p.y - MB.nodes[i].y, moved: false }; MB.sel = i; MB.link = ''; pop = null; svg.setPointerCapture(e.pointerId); return; }
    if (l) { MB.link = l.dataset.bl!; MB.sel = -1; const r = svg.parentElement!.getBoundingClientRect(); pop = { x: e.clientX - r.left, y: e.clientY - r.top }; return; }
    MB.sel = -1; MB.link = ''; pop = null;
    // Empty board: a drag moves the view.
    pan = { cx: e.clientX, cy: e.clientY, x: vb.x, y: vb.y, moved: false };
    svg.setPointerCapture(e.pointerId);
  }
  function move(e: PointerEvent) {
    if (pan) {
      const k = vb.w / svg.getBoundingClientRect().width, dx = e.clientX - pan.cx, dy = e.clientY - pan.cy;
      if (Math.abs(dx) + Math.abs(dy) > 3) pan.moved = true;
      if (pan.moved) vb = { ...vb, x: pan.x - dx * k, y: pan.y - dy * k };
      return;
    }
    const p = pt(e);
    if (wdrag) { if (Math.abs(e.clientX - wdrag.cx) + Math.abs(e.clientY - wdrag.cy) > 3) wdrag.moved = true; if (wdrag.moved) { const w = W.list.find(w => w.id === wdrag!.id)!; w.x = p.x - wdrag.dx; w.y = p.y - wdrag.dy; } return; }
    if (ddrag) { const n = MB.nodes[ddrag.i], ox = ddrag.ox + p.x - ddrag.sx, oy = ddrag.oy + p.y - ddrag.sy; if (ddrag.phone) n.phone = { ox, oy }; else { n.ox = ox; n.oy = oy; } return; }
    if (drag) { const n = MB.nodes[drag.i]; n.x = Math.max(40, Math.min(960, p.x - drag.dx)); n.y = Math.max(40, Math.min(540, p.y - drag.dy)); drag.moved = true; }
    else if (linking) linking = { ...linking, x: p.x, y: p.y };
    else if (wiring) wiring = { ...wiring, x: p.x, y: p.y };
  }
  function up(e: PointerEvent) {
    if (pan) { pan = null; return; }
    if (wdrag && !wdrag.moved) { const w = W.list.find(w => w.id === wdrag!.id)!; if (['traffic', 'battery', 'solar', 'usb', 'graph', 'compare'].includes(w.type)) { const r = svg.parentElement!.getBoundingClientRect(); gpop = { id: w.id, x: e.clientX - r.left, y: e.clientY - r.top }; } wdrag = null; return; }
    if (wdrag) { wdrag = null; return; }
    if (wiring) { const p = pt(e), w = W.list.find(w => w.id === wiring!.id), wireSide = wiring.side; wiring = null; if (w) wireTo(w, nearestNode(p.x, p.y, 34), wireSide); return; }
    if (ddrag) { const p = pt(e); if (ddrag.phone && Math.hypot(p.x - ddrag.sx, p.y - ddrag.sy) < 4) phoneOn = MB.nodes[ddrag.i]?.name ?? ''; ddrag = null; return; }
    if (drag) drag = null;
    if (linking) {
      const p = pt(e); const from = linking.from; linking = null;
      const to = MB.nodes.findIndex((n, i) => i !== from && Math.hypot(n.x - p.x, n.y - p.y) < 30);
      if (to >= 0) {
        const k = key(from, to); MB.pins[k] ??= { ab: 120, ba: 120 }; MB.link = k;
        const r = svg.parentElement!.getBoundingClientRect(); pop = { x: e.clientX - r.left, y: e.clientY - r.top };
      }
    }
  }
  // Where a part added by a click goes: the nearest spot, out from the
  // middle, with room around it, so a new part never lands on another.
  function freeSpot(): { x: number; y: number } {
    const clear = (x: number, y: number) => MB.nodes.every(n => Math.hypot(n.x - x, n.y - y) > 130);
    for (let r = 0; r < 900; r += 40)
      for (let a = 0; a < 360; a += r ? Math.max(15, 2400 / r) : 360) {
        const x = 500 + r * Math.cos((a * Math.PI) / 180), y = 280 + r * 0.6 * Math.sin((a * Math.PI) / 180);
        if (clear(x, y)) return { x, y };
      }
    return { x: 500 + MB.nodes.length * 30, y: 280 };
  }
  // clearOf moves a dropped instrument off any already standing there: three
  // dropped on one spot were one pile that could not be read.
  function clearOf(p: { x: number; y: number }) {
    const taken = (q: { x: number; y: number }) => W.list.some(w => Math.abs(w.x - q.x) < 150 && Math.abs(w.y - q.y) < 90);
    for (let i = 0; i < 24 && taken(p); i++) p = { x: p.x + (i % 4 === 3 ? -480 : 160), y: p.y + (i % 4 === 3 ? 100 : 0) };
    return p;
  }
  function addPart(k: string, x?: number, y?: number, clickAdd = false) {
    if (x === undefined || y === undefined) ({ x, y } = freeSpot());
    if (k === 'phone') { const why = attachPhone(clickAdd ? MB.sel : nearestNode(x, y, 34)); if (why) toast(why); return; }
    if (INSTRUMENTS.some(i => i.id === k)) {
      // Added by a click it goes to the selected node; dropped, it is wired
      // only if it landed on one. Never to whatever happens to be nearest.
      const on = clickAdd ? MB.sel : nearestNode(x, y, 34), near = MB.nodes[on];
      const at = clearOf(on >= 0 && near ? { x: near.x + 90, y: near.y + 110 } : { x, y });
      addWidget(k, at.x, at.y, on); return;
    }
    // Any board from the shelf's full list: placed in the first role it has a
    // published build for, and its screen opened where it has one.
    if (k.startsWith(BOARD_DEV)) {
      const board = k.slice(BOARD_DEV.length), kind = ['r', 'c', 's'].find(r => images(board, r).length) ?? 'r';
      const base = boardLabel(board), count = MB.nodes.filter(n => n.dev === k).length;
      MB.nodes.push({ k: kind, x, y, name: count ? `${base} ${count + 1}` : base, build: buildFor(kind), dev: k, devOpen: !!profileOf(board)?.screen, ox: 0, oy: -150 });
      MB.sel = MB.nodes.length - 1; runOn(MB.nodes[MB.sel], board); return;
    }
    const dv = DEVICES.find(d => d.id === k);
    const kind = dv ? dv.k : k;
    const base = dv ? dv.name.replace(/^LilyGO /, '') : PARTS.find(p => p.k === k)!.name;
    const count = MB.nodes.filter(n => (dv ? n.dev === k : n.k === k && !n.dev)).length;
    MB.nodes.push({ k: kind, x, y, name: count ? `${base} ${count + 1}` : base, build: buildFor(kind), dev: dv?.id, devOpen: !!dv && dv.id !== 'p1', ox: 0, oy: -150 });
    MB.sel = MB.nodes.length - 1;
    // A real board from the shelf is that board, emulated, not a picture of it.
    if (dv?.board) runOn(MB.nodes[MB.sel], dv.board);
  }
  function partDown(e: PointerEvent, k: string) { partDrag = { k, x: e.clientX, y: e.clientY }; (e.currentTarget as Element).setPointerCapture(e.pointerId); }
  function partMove(e: PointerEvent) { if (partDrag) partDrag = { ...partDrag, x: e.clientX, y: e.clientY }; }
  function partUp(e: PointerEvent) {
    if (!partDrag) return; const k = partDrag.k; partDrag = null;
    const r = svg.getBoundingClientRect();
    if (e.clientX > r.left && e.clientX < r.right && e.clientY > r.top && e.clientY < r.bottom) { const p = pt(e); addPart(k, p.x, p.y); }
    else addPart(k, undefined, undefined, true);
  }
  // The right-click menus, lent the view's own actions.
  let at = { x: 0, y: 0 };
  const menu: MenuView = {
    link: from => { const n = MB.nodes[from]; linking = { from, x: n.x, y: n.y }; toast('Click the node to link it to.'); },
    wire: w => { wiring = { id: w.id, side: undefined, x: w.x, y: w.y }; toast('Click the node to wire it to.'); },
    addPart: (k, x, y) => addPart(k, x, y),
    openLink: k => { MB.link = k; MB.sel = -1; pop = { ...at }; },
    openWidget: w => (gpop = { id: w.id, ...at }),
    templates: () => (tplOpen = true),
  };
  function context(e: MouseEvent) {
    const r = svg.parentElement!.getBoundingClientRect();
    at = { x: e.clientX - r.left, y: e.clientY - r.top };
    openMenu(e, menu, pt(e));
  }
  // replayRead takes the real count of frames flown into each loaded generator.
  async function replayRead() {
    // Play from the top bar flies the chosen day too, not only the
    // generator's own button.
    if (BV.view?.playing && BV.view.nodes?.some(n => n.name === FEEDER))
      for (const g of Object.values(W.gen)) if (g.file && !g.loaded && !g.said) {
        const r = await BB.Do('replay.frames', { node: FEEDER, file: g.file, ...replayWindow(g) });
        if (r.ok) { g.loaded = true; g.on = true; g.total = (r.value as any)?.total ?? 0; } else g.said = r.said;
      }
    const gs = Object.values(W.gen).filter(g => g.loaded);
    if (!gs.length) return;
    const r = await BB.Do('replay.status', {});
    const v = r.value as any;
    if (r.ok) for (const g of gs) Object.assign(g, { sent: v?.sent ?? g.sent, total: v?.total ?? g.total, day: v?.day, hours: v?.hours, kinds: v?.kinds });
  }
  // readHeard takes the frames that reached each node a signal scope is on.
  async function readHeard() {
    for (const w of W.list) {
      const n = w.type === 'scope' && w.node >= 0 ? MB.nodes[w.node] : undefined;
      if (!n) continue;
      const r = await BB.Do('node.heard', { node: n.name });
      if (r.ok) W.heard[n.name] = (r.value as any)?.frames ?? [];
    }
  }
  // chooseCapture picks the recorded day a generator flies.
  // playDay loads the capture onto the feeder once the board has it, and plays.
  async function playDay(g: Gen) {
    g.said = '';
    if (g.file && !g.loaded) {
      for (let t = 0; t < 20000 && !BV.view?.nodes?.some(n => n.name === FEEDER); t += 400) await new Promise(r => setTimeout(r, 400));
      const r = await BB.Do('replay.frames', { node: FEEDER, file: g.file, ...replayWindow(g) });
      if (!r.ok) { g.said = r.said; return; }
      g.loaded = true; g.total = (r.value as any)?.total ?? 0;
    }
    if (!BV.view?.playing) { if (!(await ensureReady(BB))) return; await BB.Do('sim.play', {}); }
    g.on = true;
  }
  function setBand(b: string) {
    const L = { Strong: 120, OK: 131, Weak: 137 }[b];
    if (b === 'None') { delete MB.pins[MB.link]; MB.link = ''; pop = null; return; }
    MB.pins[MB.link] = { ab: L!, ba: L! };
  }
  // cleared empties the bench, or puts a template on it, and offers what was
  // there back: neither asks first, so either can be taken back.
  function cleared(what: string, change: () => void) {
    const before = MB.nodes.length || W.list.length ? drawing() : '';
    change(); tplOpen = false;
    if (before) toast(what, 'Undo', () => applyBoard(JSON.parse(before)));
  }
  $effect(() => { listen(); loadEmu(); });
  // Every change to the board is sent to its session once the hand stops.
  // A reloaded page takes back the drawing the bridge kept before it syncs.
  restoreDrawing();
  $effect(() => { sync(); });
  $effect(() => { keepDrawing(drawing()); });
  // Counted over the parts on the bench, not over what the session last had:
  // a cleared bench was still showing the last one's count.
  const real = $derived(MB.nodes.filter(n => n.k !== 'o'));
  let curLink = $derived(MB.link ? (() => { const [i, j] = MB.link.split('-').map(Number); const p = MB.pins[MB.link]; return p ? { i, j, p, ab: p.ab, ba: p.ba } : null; })() : null);
  const BC: Record<string, string> = { Strong: '#8B6CFF', OK: '#6b5bb0', Weak: '#4a4370' };
</script>

<!-- Escape closes whatever the board has open, as it closes every other dialog. -->
<svelte:window onkeydown={e => { if (e.key === 'Escape') { phoneOn = ''; pop = null; gpop = null; tplOpen = false; linking = null; wiring = null; } }} />
<div class="bench">
  <aside class="tray" aria-label="Parts">
    <h4>Parts</h4>
    <p class="note">Drag onto the bench, or click to add</p>
    {#each PARTS as p}
      <button type="button" class="part" onpointerdown={e => partDown(e, p.k)} onpointermove={partMove} onpointerup={partUp}>
        <svg width="28" height="28" viewBox="-14 -14 28 28" aria-hidden="true"><circle r="13" fill="#13111D" stroke="#3a3456" />
          {#if p.k === 'c'}<rect x="-5" y="-5" width="10" height="10" rx="2" fill={KCOL.c} />{:else if p.k === 's'}<path d="M0 -6L6 0L0 6L-6 0Z" fill={KCOL.s} />{:else if p.k === 'o'}<circle r="5" fill="none" stroke={KCOL.o} stroke-width="2" />{:else}<circle r="5.5" fill={KCOL.r} />{/if}</svg>
        <span><b>{p.name}</b><small>{p.what}</small></span>
      </button>
    {/each}
    <BoardShelf down={partDown} move={partMove} up={partUp} />
    <h4 style="margin-top:14px">Instruments</h4>
    <p class="note">Drop near a node to wire it up</p>
    <div class="insts">
      {#each INSTRUMENTS as d}
        <button type="button" class="inst" title={d.what} onpointerdown={e => partDown(e, d.id)} onpointermove={partMove} onpointerup={partUp}>
          <i style:background={d.wire}></i>{d.name}
        </button>
      {/each}
    </div>
    <h4 style="margin-top:14px">Links</h4>
    <ul class="legend">
      <li><i style="background:#8B6CFF;height:3px"></i>Strong</li>
      <li><i style="background:#6b5bb0;height:2px"></i>OK</li>
      <li><i style="border-top:2px dashed #4a4370"></i>Weak, loses some</li>
    </ul>
    <p class="note">Nodes hear only who they are linked to. Drag from a node's small handle to another node to link them, and from an instrument's socket to the node it powers or measures.</p>
  </aside>

  <div class="canvas">
    <div class="top">
      <div class="tpl" use:dismiss={() => (tplOpen = false)}>
        <button type="button" class="btn" onclick={() => (tplOpen = !tplOpen)} aria-expanded={tplOpen}>Start from ▾</button>
        {#if tplOpen}
          <div class="menu">
            {#each Object.entries(TEMPLATES) as [id, t]}
              <button type="button" onclick={() => cleared(`${t.label} is on the bench`, () => { loadTemplate(id); settle(); })}><b>{t.label}</b><small>{t.what}</small></button>
            {/each}
            <button type="button" onclick={() => { testing = true; tplOpen = false; }}><b>Test a branch or PR…</b><small>Fetch somebody's MeshCore change, build it and put it on the repeaters</small></button>
            <button type="button" onclick={() => cleared('The bench is clear', emptyBoard)}>{#if MB.nodes.length || W.list.length}<b>Clear the bench</b><small>Take every part and instrument off; the bench stays open</small>{:else}<b>Empty bench</b><small>Start with nothing</small>{/if}</button>
          </div>
        {/if}
      </div>
      <span class="clockc" title="The time of day the run has reached: the sun, the traffic and the batteries all follow it, at the speed set in the top bar">Run time <b>{fmtHour(W.hour)}</b> UTC</span>
      <span class="sp"></span>
      <span class="note" title={BV.said}>{BV.syncing ? 'Updating the board…' : real.length ? `${real.filter(n => stateOf(n.name) === 'running').length} of ${real.length} running real firmware` : ''}</span>
    </div>
    <svg bind:this={svg} viewBox="{vb.x} {vb.y} {vb.w} {vb.h}" preserveAspectRatio="xMidYMid meet" role="application" aria-label="Breadboard" class:panning={!!pan}
      onpointerdown={down} onpointermove={move} onpointerup={up} oncontextmenu={context} onwheel={wheel}>
      <defs><pattern id="dots" width="28" height="28" patternUnits="userSpaceOnUse"><circle cx="1" cy="1" r="1" fill="#1f1c2e" /></pattern></defs>
      <rect x="-3000" y="-3000" width="7000" height="6580" fill="url(#dots)" />
      {#each ps as l}
        {@const a = MB.nodes[l.i]}{@const b = MB.nodes[l.j]}
        {#if l.band === 'None'}
          <line x1={a.x} y1={a.y} x2={b.x} y2={b.y} stroke="#E23D4E" stroke-width="1.5" stroke-dasharray="2 6" opacity=".7" />
        {:else}
          <line x1={a.x} y1={a.y} x2={b.x} y2={b.y} stroke={MB.link === l.key ? '#FF7A3D' : BC[l.band]} stroke-width={l.band === 'Strong' ? 3 : 2} stroke-dasharray={l.band === 'Weak' ? '5 4' : undefined} />
        {/if}
        <line x1={a.x} y1={a.y} x2={b.x} y2={b.y} stroke="transparent" stroke-width="16" data-bl={l.key} style="cursor:pointer" />
      {/each}
      <!-- The labels after every line, and clickable themselves: a line crossing
           under one was picked in place of the link it names. -->
      {#each ps.filter(l => l.band !== 'None') as l}
        {@const a = MB.nodes[l.i]}{@const b = MB.nodes[l.j]}
        <g transform="translate({(a.x + b.x) / 2},{(a.y + b.y) / 2})" data-bl={l.key} style="cursor:pointer">
          <rect x="-30" y="-11" width="60" height="22" rx="11" fill="#13111D" stroke="#2C2840" />
          <text y="4" font-size="11" text-anchor="middle" fill="#F2EFF9">{l.band}</text>
        </g>
      {/each}
      {#each MB.pulses as p}
        {@const a = MB.nodes[p.a]}{@const b = MB.nodes[p.b]}{@const f = Math.min(1, (now - p.t0) / 550)}
        {#if a && b}<line x1={a.x} y1={a.y} x2={a.x + (b.x - a.x) * f} y2={a.y + (b.y - a.y) * f} stroke="#FF7A3D" stroke-width="3.5" /><circle cx={a.x + (b.x - a.x) * f} cy={a.y + (b.y - a.y) * f} r="6" fill="#FF7A3D" />{/if}
      {/each}
      {#each W.list as w (w.id)}<Widget {w} {now} />{/each}
      {#each MB.nodes as n, i}{#if n.dev && n.devOpen}<Device {n} {i} {now} />{/if}{#if n.phone}<Device {n} {i} phone />{/if}{/each}
      {#each MB.nodes as n, i}
        {@const off = isFlat(i) || stateOf(n.name) === 'stopped'}
        <g data-b={i} style="cursor:grab" opacity={off ? 0.45 : 1}>
          {#if MB.sel === i}<circle cx={n.x} cy={n.y} r="29" fill="none" stroke="#FF7A3D" stroke-width="2" />{/if}
          <circle cx={n.x} cy={n.y} r="23" fill="#13111D" stroke="#3a3456" stroke-width="1.5" />
          {#if n.k === 'c'}<rect x={n.x - 7} y={n.y - 7} width="14" height="14" rx="3" fill={KCOL.c} />{:else if n.k === 's'}<path d="M{n.x} {n.y - 9}L{n.x + 9} {n.y}L{n.x} {n.y + 9}L{n.x - 9} {n.y}Z" fill={KCOL.s} />{:else if n.k === 'o'}<circle cx={n.x} cy={n.y} r="7" fill="none" stroke={KCOL.o} stroke-width="2.5" />{:else}<circle cx={n.x} cy={n.y} r="8" fill={KCOL.r} />{/if}
          <text x={n.x} y={n.y + 41} text-anchor="middle" font-size="13" fill="#F2EFF9">{n.name}</text>
          {#if n.k !== 'o' && buildOn(n.name)}
            {@const b = buildOn(n.name)}{@const odd = !!usual && b !== usual}
            <text x={n.x} y={n.y + 56} text-anchor="middle" font-size="10.5" font-family="var(--mono)" fill={odd ? '#FFB84D' : '#8A84A3'}>{odd ? '◆ ' : ''}{b.length > 22 ? b.slice(0, 21) + '…' : b}<title>{odd ? `${n.name} runs ${b}; the rest of the bench mostly runs ${usual}` : `${n.name} runs ${b}`}{pinnedOn(n.name) ? `, and starts ${pinnedOn(n.name)} next time` : ''}</title></text>
          {/if}
        </g>
        {#if off}<text x={n.x} y={n.y - 32} text-anchor="middle" font-size="11.5" font-weight="600" fill="#FF5C6C">{!isFlat(i) ? 'off: stopped, or out of power' : supply(i).batt ? 'battery flat' : 'no power: no sun, no battery'}</text>{/if}
        <circle cx={n.x + 19} cy={n.y - 19} r="7.5" fill="#24212F" stroke="#7C5CFF" data-h={i} style="cursor:crosshair"><title>Drag to another node to link them</title></circle>
      {/each}
      {#if wiring}{@const w = W.list.find(x => x.id === wiring!.id)}{#if w}<line x1={w.x} y1={w.y} x2={wiring.x} y2={wiring.y} stroke="#F2B705" stroke-width="2" stroke-dasharray="5 4" pointer-events="none" />{/if}{/if}
      {#if linking}{@const a = MB.nodes[linking.from]}<line x1={a.x} y1={a.y} x2={linking.x} y2={linking.y} stroke="#C3B0FF" stroke-width="2" stroke-dasharray="5 4" pointer-events="none" />{/if}
      {#if !MB.nodes.length}<text x="500" y="290" text-anchor="middle" fill="#6A6480" font-size="16">Drag a part from the left, or pick Start from</text>{/if}
    </svg>
    <div class="zoomer" role="group" aria-label="Zoom">
      <button type="button" aria-label="Zoom out" title="Zoom out" onclick={() => zoomAt(1 / 1.25)} disabled={zoom <= ZMIN}>−</button>
      <button type="button" class="pct" title="Show the whole board" onclick={fitView}>{Math.round(zoom * 100)}%</button>
      <button type="button" aria-label="Zoom in" title="Zoom in (or scroll over the board; drag empty board to move around)" onclick={() => zoomAt(1.25)} disabled={zoom >= ZMAX}>+</button>
    </div>
    {#if pop && curLink}
      <div class="pop" use:floating style:left="{Math.max(8, pop.x - 130)}px" style:top="{pop.y > 330 ? Math.max(8, pop.y - 400) : pop.y + 14}px">
        <h5>{MB.nodes[curLink.i].name} and {MB.nodes[curLink.j].name}</h5>
        <div class="bands">{#each ['Strong', 'OK', 'Weak'] as bb}<button type="button" aria-pressed={bb === pairs().find(x => x.key === MB.link)?.band} onclick={() => setBand(bb)}>{bb}</button>{/each}</div>
        {#each [[curLink.i, curLink.j, curLink.ab, 'ab'], [curLink.j, curLink.i, curLink.ba, 'ba']] as [from, to, loss, dir]}
          {@const m = 140 - (loss as number)}
          <div class="dir">
            <label for="sl-{dir}">{MB.nodes[to as number].name} hears {MB.nodes[from as number].name}</label>
            <div class="read"><b>{22 - (loss as number)} dBm</b><span class:neg={m <= 0}>{m > 0 ? `${m} dB to spare` : m === 0 ? 'right at the limit' : `${-m} dB too weak`}</span></div>
            <input id="sl-{dir}" type="range" min="-25" max="40" value={m} aria-valuetext="{m} dB margin"
              oninput={e => { const L = 140 - +(e.currentTarget as HTMLInputElement).value; MB.pins[MB.link] = dir === 'ab' ? { ab: L, ba: curLink!.ba } : { ab: curLink!.ab, ba: L }; }} />
            <div class="ends"><span>weaker</span><span>stronger</span></div>
          </div>
        {/each}
        <p class="why">Received signal in dBm: closer to zero is stronger. "To spare" is how far above what the radio can still decode.</p>
        <div class="btns" style="margin-top:8px">
          <button type="button" class="btn" onclick={() => setBand('None')}>Remove link</button>
          <button type="button" class="btn ghost" onclick={() => (pop = null)}>Done</button>
        </div>
      </div>
    {/if}
    {#if phoneOn && MB.nodes.some(n => n.name === phoneOn && n.phone)}<PhoneApp node={phoneOn} onclose={() => (phoneOn = '')} />{/if}
  </div>
  {#if gpop && pw && pw.type !== 'traffic'}
    <div class="pop gpop" class:wide={pw.type === 'graph'} use:floating style:left="{pw.type === 'graph' ? 12 : Math.max(8, Math.min(gpop.x - 140, 700))}px" style:top="{pw.type === 'graph' ? 12 : gpop.y > 330 ? Math.max(8, gpop.y - 330) : gpop.y + 14}px">
      {#if pw.type === 'battery'}
        <h5>Battery{pw.node >= 0 ? ' on ' + MB.nodes[pw.node].name : ''}</h5>
        <label class="gl">Kind<select bind:value={pw.cfg.chem}>{#each CHEMS as [c, v]}<option value={c}>{c}, {v} V</option>{/each}</select></label>
        <label class="gl">Capacity, mAh<input type="number" min="100" max="100000" step="100" bind:value={pw.cfg.mah} /></label>
        <div class="btns quick">{#each [1000, 2000, 3000, 6000, 10000] as m}<button type="button" class="chip" aria-pressed={pw.cfg.mah === m} onclick={() => (pw!.cfg.mah = m)}>{m >= 1000 ? m / 1000 + 'k' : m}</button>{/each}</div>
        {#if pw.node >= 0}{@const pv = P.by[MB.nodes[pw.node].name]}
          <p class="why">{pv ? `${(pv.soc * 100).toFixed(0)}% now. It starts the run full; the session drains it by the firmware's own airtime and charges it from the panel and USB. At its cut-off the node's firmware stops, and starts again at 20%.` : 'Starts the run full.'}</p>{/if}
        <div class="btns" style="margin-top:10px"><button type="button" class="btn" onclick={() => { W.list = W.list.filter(w => w.id !== pw!.id); gpop = null; }}>Remove the battery</button><button type="button" class="btn ghost" onclick={() => (gpop = null)}>Done</button></div>
      {:else if pw.type === 'solar'}
        <h5>Solar panel{pw.node >= 0 ? ' on ' + MB.nodes[pw.node].name : ''}</h5>
        {@const pv = pw.node >= 0 ? P.by[MB.nodes[pw.node].name] : undefined}
        <label class="gl">Panel, watts<input type="number" min="0.5" max="100" step="0.5" bind:value={pw.cfg.watts} /></label>
        <PanelAim bind:facing={pw.cfg.facing} bind:tilt={pw.cfg.tilt} lat={(PLACES.find(x => x[0] === pw!.cfg.area) ?? PLACES[0])[1]} />
        <label class="gl">Where it stands<select bind:value={pw.cfg.area}>{#each PLACES as [a]}<option>{a}</option>{/each}</select></label>
        <label class="gl">The day the run starts<input type="date" max={lastArchiveDay()} bind:value={pw.cfg.day} /></label>
        <p class="why">{!pv ? 'Wire it to a node with a battery to see it run.' : pv.weather === 'measured' ? `That day's measured hourly sunshine at ${pw.cfg.area.split(',')[0]}, from Open-Meteo, kept on this machine.` : pv.weather === 'fetching' ? 'Fetching that year of measured sunshine…' : `No measured sunshine yet (${pv.weather.replace(/^stated months: ?/, '')}), so the usual Scottish month is used.`}
          {pv ? ` At ${fmtHour(W.hour)}: ${pv.harvest_w.toFixed(2)} W.` : ''}</p>
        <div class="btns" style="margin-top:10px"><button type="button" class="btn" onclick={() => { W.list = W.list.filter(w => w.id !== pw!.id); gpop = null; }}>Remove the panel</button><button type="button" class="btn ghost" onclick={() => (gpop = null)}>Done</button></div>
      {:else if pw.type === 'graph'}
        <Recorder w={pw} close={() => (gpop = null)} />
      {:else if pw.type === 'compare'}
        {@const st = steps(pw)}
        {@const got = (W.cmp[pw.id] ?? []).length}
        <h5>Comparison of {fed(pw).map(i => MB.nodes[i].name).join(' and ') || 'nothing yet'}</h5>
        <ol class="steps">{#each st as x}<li class:done={x.done}><span>{x.done ? '✓' : '·'}</span><div>{x.text}{#if !x.done && x.why}<small>{x.why}</small>{/if}</div></li>{/each}</ol>
        <p class="why">Each repeater's average current comes from its emulated hardware: the radio's time in each state and the processor's work. mAh drawn is that average over the run so far, whatever the panel put back. {got ? `${got} readings kept.` : 'Readings start when the run plays.'}</p>
        <CompareYear names={fed(pw).map(i => MB.nodes[i].name)} />
        <div class="btns" style="margin-top:10px"><button type="button" class="btn pri" disabled={!got} onclick={() => exportCsv(pw!)}>Save as CSV…</button><button type="button" class="btn" disabled={!got} onclick={() => (W.cmp[pw!.id] = [])}>Clear</button><button type="button" class="btn ghost" onclick={() => (gpop = null)}>Done</button></div>
      {:else}
        <h5>USB power{pw.node >= 0 ? ' into ' + MB.nodes[pw.node].name : ''}</h5>
        <label class="gl">From<select bind:value={pw.cfg.src}>{#each USBS as u}<option>{u}</option>{/each}</select></label>
        <p class="why">While plugged in the node never runs flat, and charges its battery if it has one.</p>
        <div class="btns" style="margin-top:10px"><button type="button" class="btn" onclick={() => { W.list = W.list.filter(w => w.id !== pw!.id); gpop = null; }}>Unplug</button><button type="button" class="btn ghost" onclick={() => (gpop = null)}>Done</button></div>
      {/if}
    </div>
  {/if}
  {#if gpop && W.gen[gpop.id]}
    {@const g = W.gen[gpop.id]}
    {@const gw = W.list.find(w => w.id === gpop!.id)}
    <div class="pop gpop" use:floating style:left="{Math.max(8, Math.min(gpop.x - 140, 700))}px" style:top="{gpop.y > 330 ? Math.max(8, gpop.y - 380) : gpop.y + 14}px">
      <h5>Traffic generator</h5>
      <div class="gl">Recorded capture<div class="cap"><span title={g.file}>{g.file ? g.file.split('/').pop() : 'None chosen'}</span><button type="button" class="btn" onclick={async () => { const p = await pickOpen('A recorded day of frames', '*.csv'); if (p) useCapture(g, p); }}>Choose a CSV…</button></div></div>
      <CoreScopeDay picked={p => useCapture(g, p)} />
      <p class="why">{g.file ? `Every frame in it is flown for real, bytes unaltered, at the moment it was heard, to ${gw ? fed(gw).map(i => MB.nodes[i].name).join(' and ') || 'no repeater yet' : ''}. Each wired repeater gets the same frame at the same instant; drag the socket to another to add it, or to a wired one to take it off.` : 'Without a capture the bars are only a picture of a busy day, and nothing reaches the firmware. A CSV with timestamp and raw_packet columns, like openHop\'s repeater.db export, is flown for real.'}</p>
      {#if g.file}
        <div class="win">
          <label class="gl">From<input type="time" value={g.from ?? '00:00'} onchange={e => setWindow(g, 'from', (e.target as HTMLInputElement).value)} /></label>
          <label class="gl">To<input type="time" value={g.to ?? '23:59'} onchange={e => setWindow(g, 'to', (e.target as HTMLInputElement).value)} /></label>
        </div>
        <p class="why">The part of the day to fly, in UTC. The run starts at From, and the sun, the batteries and the clock start there with it.{g.loaded ? ' A change takes effect when you play from the start again.' : ''}</p>
      {/if}
      {#if g.said}<p class="why" style="color:#E23D4E">{g.said}</p>{/if}
      <div class="btns" style="margin-top:8px"><button type="button" class="btn pri" onclick={() => (g.on ? (g.on = false) : playDay(g))}>{g.on ? 'Pause the picture' : 'Play the day'}</button><button type="button" class="btn ghost" onclick={() => (gpop = null)}>Done</button></div>
    </div>
  {/if}
  {#if partDrag}<div class="ghostpart" style:left="{partDrag.x}px" style:top="{partDrag.y}px">{[...PARTS.map(p => [p.k, p.name]), ...[PHONE, ...DEVICES].map(d => [d.id, d.name]), ...INSTRUMENTS.map(d => [d.id, d.name])].find(x => x[0] === partDrag!.k)?.[1] ?? partDrag.k.slice(BOARD_DEV.length).replace(/_/g, ' ')}</div>{/if}
</div>
{#if testing}<TestBranch onclose={() => (testing = false)} />{/if}

<style>
  .bench{position:absolute;inset:0;display:grid;grid-template-columns:210px minmax(0,1fr);background:#07060c}
  .tray{border-right:1px solid var(--line);background:var(--s1);padding:12px;overflow:auto}
  .tray :global(h4){font:600 12.5px var(--body);color:var(--faint);margin:0 0 4px}
  .tray :global(.part){display:flex;gap:10px;align-items:center;width:100%;text-align:left;border:1px solid var(--line);background:var(--s2);border-radius:10px;padding:8px;margin-top:6px;touch-action:none;cursor:grab}
  .tray :global(.part:hover){border-color:var(--crest)}
  .tray :global(.dpart){padding:6px 8px}
  .insts{display:flex;flex-wrap:wrap;gap:4px;margin-top:4px}
  .inst{display:inline-flex;align-items:center;gap:6px;border:1px solid var(--line);background:var(--s2);border-radius:999px;padding:4px 10px;font-size:12.5px;touch-action:none;cursor:grab}
  .inst:hover{border-color:var(--crest)}
  .inst i{width:10px;height:3px;border-radius:2px}
  .tray :global(.part span){display:flex;flex-direction:column;line-height:1.25}.tray :global(.part b){font-weight:600;font-size:13.5px}.tray :global(.part small){color:var(--dim);font-size:11.5px}
  .legend{list-style:none;margin:6px 0;padding:0;font-size:12.5px;color:var(--dim)}
  .legend li{display:flex;align-items:center;gap:8px;margin:5px 0}
  .legend i{display:inline-block;width:26px}
  .canvas{position:relative;display:grid;grid-template-rows:auto minmax(0,1fr)}
  .top{display:flex;align-items:center;gap:8px;padding:10px 12px;border-bottom:1px solid #15131f}
  .sp{flex:1}
  .tpl{position:relative}
  .menu{position:absolute;top:40px;left:0;z-index:5;width:280px;background:var(--s1);border:1px solid var(--line2);border-radius:12px;padding:6px;box-shadow:0 20px 50px rgba(0,0,0,.5)}
  .menu button{display:flex;flex-direction:column;width:100%;text-align:left;border:0;background:none;padding:8px 10px;border-radius:8px}
  .menu button:hover{background:var(--s3)}.menu b{font-weight:600}.menu small{color:var(--dim)}
  .canvas>svg{width:100%;height:100%;display:block;touch-action:none}
  .canvas>svg.panning{cursor:grabbing}
  .zoomer{position:absolute;right:12px;bottom:12px;display:flex;align-items:center;gap:2px;background:var(--s1);border:1px solid var(--line);border-radius:10px;padding:3px;z-index:3}
  .zoomer button{border:0;background:none;color:var(--ink);min-width:30px;height:28px;border-radius:7px;font-size:15px;cursor:pointer}
  .zoomer button:hover{background:var(--s2, #1f1c2e)}
  .zoomer .pct{font-size:12px;font-family:'JetBrains Mono',monospace;min-width:48px}
  .pop :global(h5){cursor:move}
  .pop{position:absolute;z-index:6;width:270px;background:var(--s1);border:1px solid var(--line2);border-radius:12px;padding:12px;box-shadow:0 20px 50px rgba(0,0,0,.5);font-size:13px}
  .pop h5{margin:0 0 8px;font:600 14px var(--body)}
  .bands{display:grid;grid-template-columns:repeat(auto-fit,minmax(0,1fr));gap:4px;margin-bottom:8px}
  .bands button{border:1px solid var(--line);background:var(--s2);border-radius:7px;font-size:12px;padding:6px 0}
  .bands button[aria-pressed=true]{border-color:var(--crest)}
  .pop label{display:flex;justify-content:space-between;color:var(--dim);margin-top:4px}.pop label b{color:var(--ink);font-family:var(--mono);font-weight:400;font-size:12px}
  .pop input{width:100%;accent-color:var(--crest)}
  .dir{margin-top:8px}
  .dir label{color:var(--dim);margin:0}
  .read{display:flex;justify-content:space-between;align-items:baseline}
  .read b{font:600 15px var(--mono)}
  .read span{font-size:12px;color:var(--pass)}.read span.neg{color:var(--fail)}
  .ends{display:flex;justify-content:space-between;font-size:11px;color:var(--faint);margin-top:-2px}
  .why{margin:8px 0 0;font-size:11.5px;color:var(--faint);line-height:1.4}
  .gpop{width:300px}
  .gpop.wide{width:auto;right:12px;bottom:12px;display:flex}
  .steps{list-style:none;margin:6px 0 0;padding:0;display:flex;flex-direction:column;gap:5px;font-size:12.5px}.steps li{display:flex;gap:8px;color:var(--ink)}.steps li.done{color:var(--dim)}.steps li span{width:12px;color:#F2B705}.steps li.done span{color:#2EBD6B}.steps small{display:block;color:var(--dim);font-size:11.5px}
  .cap{display:flex;gap:8px;align-items:center;justify-content:space-between;margin-top:4px}.cap span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-family:'JetBrains Mono',monospace;font-size:12px}
  .win{display:flex;gap:10px}.win .gl{flex:1}
  .gl{display:flex;flex-direction:column;gap:3px;margin-top:8px;color:var(--dim);font-size:12.5px}
  .gl input{background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:6px 8px;color:var(--ink);font-size:14px}
  .quick{margin-top:6px;gap:4px}.quick .chip[aria-pressed=true]{border-color:var(--crest);color:var(--ink)}
  .clockc{font:12.5px var(--mono);color:var(--dim);display:flex;align-items:center;gap:8px}
  .gl select{background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:6px 8px;color:var(--ink);font-size:13.5px}
  .ghostpart{position:fixed;z-index:50;pointer-events:none;transform:translate(-50%,-50%);background:var(--ink);color:var(--bg);border-radius:999px;padding:4px 12px;font-weight:600;font-size:13px}
</style>
