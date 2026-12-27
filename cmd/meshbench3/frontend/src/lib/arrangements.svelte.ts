// The arrangements kept by name: what is open, where it is docked, the sizes
// and the windows beside this one. Kept from whichever mode is in front, so
// going back to one lands there.
import { B } from './api';
import { toast } from './store.svelte';
import { F } from './files.svelte';

export const AR = $state({ names: [] as string[] });
export async function listArrangements() {
  const r = await B.Ask('view.list', {});
  AR.names = ((r.value as any)?.views ?? []) as string[];
}
async function act(verb: string, name: string) {
  const r = await B.Do(verb, { name });
  if (!r.ok) toast(r.said);
  await listArrangements();
  return r.ok;
}
export const keep = async (name: string) => { if (await act('view.save', name)) toast(`Kept this arrangement as ${name}`); };
export const goBackTo = (name: string) => act('view.load', name);
export const forget = (name: string) => act('view.delete', name);

export function keepThis() {
  F.ask = { kind: 'name', title: 'Keep this arrangement', value: '', yes: 'Keep',
    note: 'What is open and where, the sizes, and the windows beside this one. The same name again replaces it.', then: keep };
}
