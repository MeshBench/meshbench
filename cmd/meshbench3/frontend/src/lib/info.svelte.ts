// The Info box's one source: whatever the pointer or the keyboard is on says
// what it is, in its own title or in the note written beside it. Full keeps
// those notes off the panel and shows them here.
export const INFO = $state({ name: '', text: '' });

const clean = (s: string | null | undefined) => (s ?? '').replace(/\s+/g, ' ').trim();

// nameOf is what a control calls itself.
function nameOf(el: Element): string {
  const row = el.closest('.set')?.querySelector(':scope > div > b');
  if (row) return clean(row.textContent);
  const label = el.closest('label') ?? (el.id ? document.querySelector(`label[for="${CSS.escape(el.id)}"]`) : null);
  const own = el.getAttribute('aria-label') ?? (label ? clean([...label.childNodes].filter(n => n.nodeType === 3).map(n => n.textContent).join(' ')) || label.getAttribute('title') : '');
  // A button of two lines is called by its first.
  return clean(own || (el.matches('button,a,summary,[role=button]') ? (el.querySelector(':scope > b') ?? el).textContent : '')).slice(0, 60);
}

// noteOf is the note nearest a control: its own row's, then its section's.
function noteOf(el: Element, root: Element): string {
  for (let p: Element | null = el; p && root.contains(p); p = p.parentElement) {
    const n = p.querySelector(':scope > .tell, :scope > * > .tell');
    if (n) return clean(n.textContent);
    if (p === root) break;
  }
  return '';
}

// about reads one control. Nothing to say answers nothing, and the box keeps
// what it had.
export function about(from: EventTarget | null, root: Element): { name: string; text: string } | null {
  const el = (from as Element | null)?.closest?.('[data-info],[title],button,input,select,textarea,summary,[role=slider],label,.set');
  if (!el || !root.contains(el)) return null;
  const said = clean(el.getAttribute('data-info') ?? el.getAttribute('title') ?? el.closest('[data-info],[title]')?.getAttribute('title'));
  const name = nameOf(el), text = said || noteOf(el, root);
  if (!text && !name) return null;
  return { name: name === text ? '' : name, text };
}

// watch keeps INFO on whatever is pointed at or focused inside a node. Put it
// on the part whose controls the box beside it describes.
export function watch(node: HTMLElement) {
  const on = (e: Event) => { const a = about(e.target, node); if (a) Object.assign(INFO, a); };
  const off = () => Object.assign(INFO, { name: '', text: '' });
  node.addEventListener('pointerover', on); node.addEventListener('focusin', on); node.addEventListener('pointerleave', off);
  return { destroy() { node.removeEventListener('pointerover', on); node.removeEventListener('focusin', on); node.removeEventListener('pointerleave', off); } };
}
