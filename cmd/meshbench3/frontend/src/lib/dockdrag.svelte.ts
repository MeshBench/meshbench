// Dragging a panel by its tab: which group or edge it is over, and where it
// would land. The highlight follows this; nothing moves until it is let go.
import { DK, dropped, layout } from './docks.svelte';
import { aim, type Drop, type Zone } from './docklayout';
import { dragged } from './hand';

type Rect = { x: number; y: number; w: number; h: number };
export const DD = $state({ id: '', x: 0, y: 0, rect: null as Rect | null });

const EDGE = 90;
function under(x: number, y: number): { drop: Drop; rect: Rect } | null {
  const el = document.elementFromPoint(x, y), g = el?.closest('[data-zone]') as HTMLElement | null;
  if (g) {
    const zone = g.dataset.zone as Zone, at = Number(g.dataset.at), r = g.getBoundingClientRect();
    const drop = aim(zone, at, (x - r.left) / r.width, (y - r.top) / r.height), after = drop.at > at;
    if (drop.how === 'into') return { drop, rect: { x: r.left, y: r.top, w: r.width, h: r.height } };
    if (zone === 'bottom') return { drop, rect: { x: after ? r.right - r.width / 4 : r.left, y: r.top, w: r.width / 4, h: r.height } };
    return { drop, rect: { x: r.left, y: after ? r.bottom - r.height / 4 : r.top, w: r.width, h: r.height / 4 } };
  }
  const st = el?.closest('.stage') as HTMLElement | null;
  if (!st) return null;
  const r = st.getBoundingClientRect(), near = [['left', x - r.left], ['right', r.right - x], ['bottom', r.bottom - y]] as [Zone, number][];
  const [zone, d] = near.reduce((a, b) => (b[1] < a[1] ? b : a));
  if (d > EDGE) return null;
  const drop: Drop = { zone, at: zone === 'right' ? 0 : layout()[zone].length, how: 'new' };
  return { drop, rect: zone === 'bottom' ? { x: r.left, y: r.bottom - EDGE, w: r.width, h: EDGE } : { x: zone === 'left' ? r.left : r.right - EDGE, y: r.top, w: EDGE, h: r.height } };
}

export function dragTab(id: string, from: PointerEvent) {
  let drop: Drop | null = null;
  const move = (e: PointerEvent) => {
    if (!DD.id && !dragged(from, e)) return;
    const u = under(e.clientX, e.clientY);
    drop = u?.drop ?? null;
    Object.assign(DD, { id, x: e.clientX, y: e.clientY, rect: u?.rect ?? null });
  };
  const end = () => {
    window.removeEventListener('pointermove', move); window.removeEventListener('pointerup', up);
    window.removeEventListener('pointercancel', end); window.removeEventListener('keydown', esc, true);
    Object.assign(DD, { id: '', rect: null });
  };
  const up = () => { const was = DD.id; end(); if (was && drop && DK.on) dropped(was, drop); };
  const esc = (e: KeyboardEvent) => { if (e.key === 'Escape') { e.stopPropagation(); end(); } };
  window.addEventListener('pointermove', move); window.addEventListener('pointerup', up);
  window.addEventListener('pointercancel', end); window.addEventListener('keydown', esc, true);
}
