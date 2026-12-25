<script lang="ts">
  // One edge of the window when panels can be docked: its groups in a row,
  // each a set of tabs that can be dragged out or added to.
  import { layout, openDocked } from './docks.svelte';
  import type { Zone } from './docklayout';
  import { dragTab } from './dockdrag.svelte';
  import { menuFor, panelLabel, panelTip } from './panels.svelte';
  import { TABS } from './docklayout';
  import PanelHead from './PanelHead.svelte';
  import PanelBody from './PanelBody.svelte';

  let { zone }: { zone: Zone } = $props();
  const groups = $derived(layout()[zone]);
  const label = (id: string) => (TABS.includes(id) ? id : panelLabel(id));
</script>

<div class="zone {zone === 'left' ? 'rail' : zone === 'right' ? 'insp' : 'dock'}" class:row={zone === 'bottom'}>
  {#each groups as g, at (g.tabs.join('|'))}
    <section data-zone={zone} data-at={at}>
      <PanelHead tabs={g.tabs.map(id => ({ id, label: label(id), tip: TABS.includes(id) ? '' : panelTip(id) }))} on={g.on} pick={openDocked} menu={() => menuFor(g.on)} drag={dragTab} />
      {#key g.on}<PanelBody id={g.on} />{/key}
    </section>
  {/each}
</div>

<style>
  .zone{display:flex;flex-direction:column;gap:4px;min-height:0;background:var(--bg)}
  .zone.row{flex-direction:row;height:var(--dock);max-height:60vh}
  section{flex:1;min-height:0;display:flex;flex-direction:column;background:var(--s1)}
</style>
