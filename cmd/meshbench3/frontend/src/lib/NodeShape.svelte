<script lang="ts">
  // What a node on the map is called and what it stands under. The Breadboard
  // has had a name field from the start; here it goes through node.rename, which
  // carries the name to everything that finds a node by it.
  import { B } from './api';
  import { D, S, toast } from './store.svelte';

  let { node }: { node: string } = $props();
  type Ant = { pattern: string; gain_dbi_peak: number; beamwidth_deg: number; bearing_deg: number };
  const SORTS: [string, string][] = [['isotropic', 'Isotropic, the same every way'], ['dipole', 'Dipole'], ['collinear', 'Collinear (omni)'], ['yagi', 'Yagi (directional)']];
  let name = $state(''), ant = $state<Ant | null>(null);
  async function read() {
    const r = await B.Do('node.antenna', { node });
    ant = r.ok ? (r.value as Ant) : null;
  }
  $effect(() => { name = node; read(); });

  async function rename() {
    const to = name.trim();
    if (!to || to === node) { name = node; return; }
    const at = D.nodes.findIndex(n => n.name === node), r = await B.Do('node.rename', { node, to });
    toast(r.said);
    if (!r.ok) name = node; else if (at >= 0) S.sel = { kind: 'node', i: at };
  }
  async function set(p: Record<string, string>) {
    const r = await B.Do('nodes.antenna', { node, ...p });
    toast(r.said);
    await read();
  }
</script>

<div class="shape">
  <label>Name<input bind:value={name} onblur={rename} onkeydown={e => { if (e.key === 'Enter') e.currentTarget.blur(); if (e.key === 'Escape') { name = node; e.stopPropagation(); } }} /></label>
  <label>Antenna<select value={ant?.pattern ?? ''} onchange={e => set({ pattern: e.currentTarget.value })}>{#if !ant?.pattern}<option value="">None set</option>{/if}{#each SORTS as [k, l]}<option value={k}>{l}</option>{/each}</select></label>
  {#if ant?.pattern === 'collinear' || ant?.pattern === 'yagi'}
    <label>Gain, dBi<input type="number" step="0.5" value={ant.gain_dbi_peak} onchange={e => set({ gain_dbi_peak: e.currentTarget.value })} /></label>
  {/if}
  {#if ant?.pattern === 'yagi'}
    <label>Points to, degrees<input type="number" min="0" max="359" value={ant.bearing_deg} onchange={e => set({ bearing_deg: e.currentTarget.value })} /></label>
  {/if}
</div>

<style>
  .shape{display:grid;grid-template-columns:1fr 1fr;gap:8px}
  label{display:flex;flex-direction:column;gap:4px;font-size:12.5px;color:var(--dim);min-width:0}
  input,select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px;min-height:min(34px,var(--row));color:var(--ink);font-size:min(13.5px,var(--ctl));min-width:0;width:100%}
</style>
