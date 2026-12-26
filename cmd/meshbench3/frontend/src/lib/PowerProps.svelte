<script lang="ts">
  // What powers a node on the map, as node.power sets and answers it.
  import { untrack } from 'svelte';
  import { B } from './api';
  import { toast } from './store.svelte';
  import Prop from './Prop.svelte';
  import Num from './Num.svelte';
  import PowerDraw from './PowerDraw.svelte';

  // changed counts what was set here, so a year already run can be run again.
  let { node, changed = $bindable(0) }: { node: string; changed?: number } = $props();
  let p = $state<any>(null);
  const named = $derived(node);
  async function ask(set: Record<string, unknown> = {}) {
    const r = await B.Do('node.power', { node, ...set });
    if (!r.ok) return toast(r.said);
    p = r.value;
    if (Object.keys(set).length) changed++;
  }
  $effect(() => { void named; untrack(() => { p = null; void ask(); }); const t = setInterval(() => { void ask(); }, 3000); return () => clearInterval(t); });
  const CHEMS: [string, string][] = [['li-ion', 'Li-ion'], ['lifepo4', 'LiFePO4'], ['alkaline', 'Alkaline']];
</script>

{#if p}
  <Prop name="Battery"><select aria-label="Battery" data-verb="node.power" title="What the cells are, which sets the voltage they give and when they are empty." value={p.battery.chemistry} onchange={e => ask({ battery: e.currentTarget.value })}>{#each CHEMS as [k, l]}<option value={k}>{l}</option>{/each}</select></Prop>
  {#key node}
    <Prop name="Capacity"><Num label="Capacity" value={p.battery.capacity_mah} unit="mAh" step={100} min={0} places={0} tip="Nought is no battery: it runs only while its panel or USB covers what it draws." verb="node.power" params={v => ({ node, capacity_mah: v })} onset={(v: number) => ask({ capacity_mah: v })} /></Prop>
    <Prop name="Cells"><Num label="Cells" value={p.battery.cells} step={1} min={1} max={24} places={0} tip="Cells in series, which sets the voltage of the pack." verb="node.power" params={v => ({ node, cells: v })} onset={(v: number) => ask({ cells: v })} /></Prop>
    <Prop name="Panel"><Num label="Panel" value={p.panel.w} unit="W" step={1} min={0} places={1} tip="The label on the solar panel. Nought is no panel." verb="node.power" params={v => ({ node, panel_w: v })} onset={(v: number) => ask({ panel_w: v })} /></Prop>
    {#if p.panel.w > 0}
      <Prop name="Panel faces"><Num label="Panel faces" value={p.panel.facing_deg} unit="°" step={5} min={0} max={359} places={0} tip="The compass bearing the panel faces: 180 is south." verb="node.power" params={v => ({ node, facing_deg: v })} onset={(v: number) => ask({ facing_deg: v })} /></Prop>
      <Prop name="Panel tilt"><Num label="Panel tilt" value={p.panel.tilt_deg} unit="°" step={5} min={0} max={90} places={0} tip="Nought lies flat, 90 stands upright." verb="node.power" params={v => ({ node, tilt_deg: v })} onset={(v: number) => ask({ tilt_deg: v })} /></Prop>
    {/if}
  {/key}
  <Prop name="Charge"><span>{(p.soc * 100).toFixed(1)}%</span></Prop>
  <Prop name="Average draw"><span>{p.avg_ma.toFixed(1)} mA</span></Prop>
  {#if p.measured_by === 'hardware'}<PowerDraw {p} />{/if}
{/if}
