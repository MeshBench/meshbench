// dismiss closes a popover the way every menu on a desktop closes: Escape, or
// a press anywhere outside it. Put it on the element holding both the button
// that opens the popover and the popover itself, so a press on that button
// toggles it rather than closing and reopening it.
export function dismiss(node: HTMLElement, close: () => void) {
  let shut = close;
  const key = (e: KeyboardEvent) => { if (e.key === 'Escape') shut(); };
  const press = (e: PointerEvent) => { if (!node.contains(e.target as Node)) shut(); };
  window.addEventListener('keydown', key);
  window.addEventListener('pointerdown', press, true);
  return {
    update(c: () => void) { shut = c; },
    destroy() { window.removeEventListener('keydown', key); window.removeEventListener('pointerdown', press, true); },
  };
}
