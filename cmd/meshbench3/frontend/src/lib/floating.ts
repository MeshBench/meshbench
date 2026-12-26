import { within } from './hand';

// floating keeps a popover inside the board it floats over and lets it be
// dragged by its title. Kept inside because a popover opened near the bottom
// of a short window ran off it with no way to reach the rest; draggable
// because one opened over the thing being changed hides that thing.
export function floating(el: HTMLElement) {
  const box = () => el.offsetParent?.getBoundingClientRect();
  const fit = () => {
    const b = box();
    if (!b) return;
    el.style.maxHeight = `${b.height - 16}px`;
    el.style.overflowY = 'auto';
    const left = Math.max(8, Math.min(el.offsetLeft, b.width - el.offsetWidth - 8));
    const top = Math.max(8, Math.min(el.offsetTop, b.height - el.offsetHeight - 8));
    el.style.left = `${left}px`; el.style.top = `${top}px`;
  };
  let from: null | { x: number; y: number; l: number; t: number } = null;
  const down = (e: PointerEvent) => {
    if (!(e.target as Element).closest('h5')) return;
    from = { x: e.clientX, y: e.clientY, l: el.offsetLeft, t: el.offsetTop };
    el.setPointerCapture(e.pointerId); e.preventDefault();
  };
  const move = (e: PointerEvent) => {
    if (!from) return;
    el.style.left = `${from.l + e.clientX - from.x}px`; el.style.top = `${from.t + e.clientY - from.y}px`;
  };
  const up = () => { if (from) { from = null; fit(); } };
  el.addEventListener('pointerdown', down); el.addEventListener('pointermove', move); el.addEventListener('pointerup', up);
  const ro = new ResizeObserver(fit);
  ro.observe(el);
  if (el.offsetParent) ro.observe(el.offsetParent);
  requestAnimationFrame(fit);
  return { destroy: () => ro.disconnect() };
}

// inWindow puts a menu opened at the pointer wholly inside the window, by its
// own measured size, and lets it scroll where the window is shorter than it.
export function inWindow(el: HTMLElement) {
  el.style.maxHeight = `${innerHeight - 16}px`; el.style.overflowY = 'auto';
  el.style.left = `${within(el.offsetLeft, 8, innerWidth - el.offsetWidth - 8)}px`;
  el.style.top = `${within(el.offsetTop, 8, innerHeight - el.offsetHeight - 8)}px`;
}

// beside puts a menu against the button that opened it: under it, or over it
// where there is no room below, and always inside the window.
export function beside(el: HTMLElement, by: HTMLElement | null | undefined) {
  const at = by ?? (el.parentElement!.querySelector('[aria-expanded=true]') as HTMLElement | null) ?? el.parentElement!;
  const put = () => {
    // The text size scales what a rectangle reports, not what a style sets.
    const k = Number((document.documentElement.style as unknown as { zoom: string }).zoom) || 1;
    const b = at.getBoundingClientRect(), W = innerWidth / k, H = innerHeight / k, top = b.top / k, low = b.bottom / k;
    const over = low + el.offsetHeight + 8 > H && top > H - low;
    el.style.position = 'fixed'; el.style.right = 'auto'; el.style.bottom = 'auto'; el.style.overflowY = 'auto';
    el.style.maxHeight = `${Math.max(120, (over ? top : H - low) - 12)}px`;
    el.style.left = `${within(b.left / k, 6, W - el.offsetWidth - 6)}px`;
    el.style.top = `${over ? Math.max(6, top - el.offsetHeight - 3) : low + 3}px`;
  };
  put();
  const ro = new ResizeObserver(put); ro.observe(el);
  return { destroy: () => ro.disconnect() };
}
