// Right-clicking a control: put it back, the script line that does the same,
// and the manual. A control names its command in data-verb, or stands in
// something that does; what it can be put back to is registered by the control
// itself.
import { B } from './api';
import { S, selectedNames, toast } from './store.svelte';
import { line } from './python';
import { manual } from './panels.svelte';
import { itemOf, pageOf } from './tools';

type Said = { reset?: () => void; params?: () => Record<string, unknown> };
const SAYS = new WeakMap<Element, Said>();
// says is an action for a control that knows its own values.
export function says(el: Element, s: Said) { SAYS.set(el, s); return { update(n: Said) { SAYS.set(el, n); } }; }

// script writes the line for a command, with what is selected and set now
// filled in the way its form would.
async function script(verb: string, given?: Record<string, unknown>) {
  let call = given;
  if (!call) {
    const fs = await B.Form(verb, { selected: selectedNames(), mode: S.mode });
    call = Object.fromEntries(fs.filter(f => f.value && f.source !== 'example').map(f => [f.name, f.type === 'number' ? Number(f.value) : f.type === 'bool' ? f.value === 'true' : f.type === 'array' ? f.value.split(', ') : f.value]));
  }
  const text = line({ verb, params: Object.keys(call).length > 0, call });
  await navigator.clipboard.writeText(text);
  toast(`Copied ${text}`);
}

export function controlMenu(root: HTMLElement, panel: string) {
  let id = panel;
  // A box somebody is typing in keeps its own menu, to paste from. The press
  // itself puts the cursor in it, so what counts is where the cursor was before.
  let typing: Element | null = null;
  const before = () => { typing = document.activeElement; };
  const open = (e: MouseEvent) => {
    const el = (e.target as Element).closest('button,input,select,textarea,summary,label,[role=slider],[data-verb]');
    if (!el || !root.contains(el) || (el.matches('input:not([type=checkbox]):not([type=radio]),textarea') && typing === el)) return;
    e.preventDefault(); e.stopPropagation();
    const own = el.closest('[data-verb]'), verb = own?.getAttribute('data-verb') ?? '';
    let said: Said | undefined;
    for (let p: Element | null = el; p && p !== root && !said; p = p.parentElement) said = SAYS.get(p);
    S.ctx = { x: e.clientX, y: e.clientY, items: [
      ...(said?.reset ? [{ label: 'Reset', act: said.reset }] : []),
      ...(verb ? [{ label: 'Copy as script line', act: () => { void script(verb, said?.params?.()); } }] : []),
      { label: 'Show in manual', act: () => { void manual(pageOf(id === 'props' ? 'node' : itemOf(id))); } },
    ] };
  };
  root.addEventListener('pointerdown', before, true); root.addEventListener('keydown', before, true);
  root.addEventListener('contextmenu', open);
  return { update(p: string) { id = p; }, destroy() { root.removeEventListener('pointerdown', before, true); root.removeEventListener('keydown', before, true); root.removeEventListener('contextmenu', open); } };
}
