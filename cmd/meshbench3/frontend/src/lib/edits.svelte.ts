// Undo, redo, duplicate and remove, for whichever bench is in front: the Edit menu,
// the right-click menus and the keys all come through here. A network's
// history is the session's, so a script's change undoes too; a Breadboard's
// drawing is the page's.
import { D, S, act, run, selectedNames, toast } from './store.svelte';
import { MB, removeNode } from './bench.svelte';
import { duplicatePart, redoBoard, redoing, undoBoard, undoing } from './benchedits.svelte';
import { fieldOpen } from './files.svelte';

const board = () => S.lens === 'bench';
export const canUndo = () => (board() ? undoing() : fieldOpen() ? D.view?.undo ?? '' : '');
export const canRedo = () => (board() ? redoing() : fieldOpen() ? D.view?.redo ?? '' : '');

export async function undo() {
  const what = canUndo();
  if (!what) return toast('There is nothing to undo');
  if (!board()) return void (await run('edit.undo'));
  undoBoard(); toast(`Undone: ${what}`, 'Redo', redo);
}
export async function redo() {
  const what = canRedo();
  if (!what) return toast('There is nothing to redo');
  if (!board()) return void (await run('edit.redo'));
  redoBoard(); toast(`Redone: ${what}`);
}

export const canCopy = () => (board() ? !!MB.nodes[MB.sel] : fieldOpen() && S.sel.kind === 'node');
export async function duplicate() {
  if (!canCopy()) return toast('Select a node to duplicate first');
  if (board()) return toast(`Added ${duplicatePart(MB.sel)}`, 'Undo', undo);
  const names = selectedNames(), r = await run('nodes.duplicate', { names: JSON.stringify(names) });
  if (r.ok) toast(names.length === 1 ? `Added ${(r.value as any).made[0]}` : `Added ${names.length} nodes`, 'Undo', undo);
}

// remove takes away what is selected, or the part of the Breadboard given.
export function remove(i = MB.sel) {
  if (!board()) return S.sel.kind === 'node' ? act('nodes.delete') : toast('Select a node to remove first');
  const name = MB.nodes[i]?.name;
  if (!name) return toast('Select a part to remove first');
  removeNode(i); toast(`Removed ${name}`, 'Undo', undo);
}

// writing is whether keys are going into text, which has an undo of its own.
const TICKS = ['checkbox', 'radio', 'range', 'button', 'color'];
export function writing(e: KeyboardEvent): boolean {
  const el = (e.target as HTMLElement).closest('input,textarea,[contenteditable]') as HTMLInputElement | null;
  return !!el && !TICKS.includes(el.type);
}
// editKey answers whether the key was one of these.
export function editKey(e: KeyboardEvent): boolean {
  if (e.altKey || writing(e)) return false;
  if (e.key === 'Delete' && !e.ctrlKey && !e.metaKey && !e.shiftKey && canCopy()) { e.preventDefault(); void remove(); return true; }
  if (!(e.ctrlKey || e.metaKey)) return false;
  const k = e.key.toLowerCase();
  if (k === 'z') void (e.shiftKey ? redo() : undo());
  else if (k === 'y' && !e.shiftKey) void redo();
  else if (k === 'd' && !e.shiftKey) void duplicate();
  else return false;
  e.preventDefault();
  return true;
}
