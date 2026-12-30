<script lang="ts">
  // What a node on the map stands under and which way it points. Everything
  // here is a parameter nodes.antenna takes and node.antenna answers with.
  import { untrack } from 'svelte';
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import Group from './Group.svelte';
  import Prop from './Prop.svelte';
  import Num from './Num.svelte';
  import Self from './AntennaProps.svelte';

  // receive is the separate antenna a node listens on, in a group of its own.
  let { node, receive = false }: { node: string; receive?: boolean } = $props();
  const end = $derived(receive ? { receive: true } : {});
  type Ant = { pattern: string; gain_dbi_peak: number; beamwidth_deg: number; front_to_back_db: number; bearing_deg: number; downtilt_deg: number; polarisation: string; feedline_db: number; height_m: number; separate: boolean };
  const SORTS: [string, string][] = [['isotropic', 'Isotropic'], ['dipole', 'Dipole'], ['collinear', 'Collinear'], ['yagi', 'Yagi']];
  let ant = $state<Ant | null>(null), first: Ant | null = null, changed = $state(false);
  async function read(fresh = false) {
    const r = await B.Do('node.antenna', { node, ...end });
    ant = r.ok ? (r.value as Ant) : null;
    if (fresh) { first = ant; changed = false; }
  }
  const named = $derived(node);
  // Read again as it goes, for what undo, a script or another panel changes.
  $effect(() => { void named; untrack(() => { void read(true); }); const t = setInterval(() => { void read(); }, 3000); return () => clearInterval(t); });
  async function set(p: Partial<Ant>) {
    const r = await B.Do('nodes.antenna', { node, ...end, ...p });
    toast(r.said);
    if (r.ok) changed = true;
    await read();
  }
  async function aim(el: HTMLSelectElement) {
    const at = el.value;
    el.value = '';
    const r = await B.Do('node.aim', { node, ...end, at });
    toast(r.said);
    if (r.ok) changed = true;
    await read();
  }
  async function reset() {
    if (!first?.pattern) return;
    const { pattern, gain_dbi_peak, beamwidth_deg, front_to_back_db, bearing_deg, downtilt_deg, polarisation, feedline_db, height_m } = first;
    await set({ pattern, gain_dbi_peak, beamwidth_deg, front_to_back_db, bearing_deg, downtilt_deg, polarisation, feedline_db, height_m });
    changed = false;
  }
  const NUMS: { k: keyof Ant; name: string; unit: string; step: number; min: number; max: number; places: number; tip: string; yagi?: boolean }[] = [
    { k: 'gain_dbi_peak', name: 'Gain', unit: 'dBi', step: 0.5, min: 0, max: 30, places: 2, tip: 'The headline gain, in the direction it is strongest.' },
    { k: 'bearing_deg', name: 'Points to', unit: '°', step: 1, min: 0, max: 359, places: 0, tip: 'The compass bearing it faces, nought at north.', yagi: true },
    { k: 'beamwidth_deg', name: 'Beamwidth', unit: '°', step: 1, min: 1, max: 180, places: 0, tip: 'How wide its beam is across the ground, at half power.', yagi: true },
    { k: 'front_to_back_db', name: 'Front to back', unit: 'dB', step: 0.5, min: 0, max: 60, places: 1, tip: 'How much weaker it is behind than in front.', yagi: true },
    { k: 'downtilt_deg', name: 'Tilt down', unit: '°', step: 1, min: -90, max: 90, places: 0, tip: 'How far the beam is tilted below the horizon.' },
    { k: 'feedline_db', name: 'Cable loss', unit: 'dB', step: 0.1, min: 0, max: 30, places: 2, tip: 'What the cable between the radio and the antenna loses.' },
    { k: 'height_m', name: 'Height', unit: 'm', step: 1, min: 0, max: 1000, places: 1, tip: 'How high the antenna stands above the ground. Raising it measures the links again.' },
  ];
  const shown = $derived(NUMS.filter(x => (receive && x.k === 'height_m' ? false : x.yagi ? ant?.pattern === 'yagi' : x.k !== 'gain_dbi_peak' || ant?.pattern === 'collinear' || ant?.pattern === 'yagi')));
</script>

<Group id={receive ? 'Receive antenna' : 'Antenna'} says={SORTS.find(x => x[0] === ant?.pattern)?.[1] ?? ''} reset={changed ? reset : undefined}>
  <Prop name="Type"><select aria-label="Antenna" data-verb="nodes.antenna" title="How it spreads its signal. Isotropic is the same every way; a Yagi has one strong direction." value={ant?.pattern ?? ''} onchange={e => set({ pattern: e.currentTarget.value })}>{#if !ant?.pattern}<option value="">None set</option>{/if}{#each SORTS as [k, l]}<option value={k}>{l}</option>{/each}</select></Prop>
  {#if ant?.pattern}
    {#key node}{#each shown as x (x.k)}<Prop name={x.name}><Num label={x.name} value={ant[x.k] as number} unit={x.unit} step={x.step} min={x.min} max={x.max} places={x.places} tip={x.tip} verb="nodes.antenna" params={v => ({ node, ...end, [x.k]: v })} onset={v => set({ [x.k]: v })} /></Prop>{/each}{/key}
    <Prop name="Polarisation"><select aria-label="Polarisation" data-verb="nodes.antenna" title="Two antennas that differ lose signal between them." value={ant.polarisation} onchange={e => set({ polarisation: e.currentTarget.value })}>{#each ['vertical', 'horizontal', 'circular'] as p}<option value={p}>{p[0].toUpperCase() + p.slice(1)}</option>{/each}</select></Prop>
    <Prop name="Aim at"><select aria-label="Aim at" data-verb="node.aim" title="Turns it towards another node, and says how strong it is that way." value="" onchange={e => { void aim(e.currentTarget); }}><option value="" disabled>Choose…</option>{#each D.nodes.filter(x => x.name !== node) as x (x.name)}<option value={x.name}>{x.name}</option>{/each}</select></Prop>
    {#if !receive}<Prop name="Listens on"><select aria-label="Listens on" data-verb="nodes.antenna" title="A separate antenna can point another way, or be a different sort. It stands at the same height." value={ant.separate ? 'own' : 'same'} onchange={e => set({ separate: e.currentTarget.value === 'own' })}><option value="same">This one</option><option value="own">A separate one</option></select></Prop>{/if}
  {/if}
</Group>
{#if !receive && ant?.separate}<Self {node} receive />{/if}
