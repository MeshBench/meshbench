<script lang="ts">
  // The panel under the map: its tabs, what the run counts so far, and one tab
  // at a time. Alone, the tabs fill a window of their own.
  import { S } from './store.svelte';
  import { FR } from './frontrun.svelte';
  import { missed, words } from './events';
  import { TABS } from './docklayout';
  import { menuFor } from './panels.svelte';
  import DockBody from './DockBody.svelte';
  import DockTools from './DockTools.svelte';
  import PanelHead from './PanelHead.svelte';

  let { alone = false }: { alone?: boolean } = $props();
  const counts = $derived(Object.entries(FR.view?.counts ?? {}).filter(([, n]) => n));
</script>

<section class="dock" class:alone>
  <PanelHead tabs={TABS.map(t => ({ id: t, label: t }))} on={S.dock} pick={t => (S.dock = t)} menu={() => menuFor(S.dock).slice(0, alone ? 1 : 2)}>
    <span class="cnts">{#each counts as [k, n]}<span class="cnt" class:bad={missed(k)}>{words(k)} {n}</span>{/each}</span>
    <DockTools />
  </PanelHead>
  <DockBody tab={S.dock} />
</section>

<style>
  .dock{height:var(--dock);max-height:60vh;background:var(--s1);display:flex;flex-direction:column;min-height:0}
  .dock.alone{height:100%;max-height:none}
  .cnts{flex:0 1 auto;min-width:0;display:flex;align-items:center;overflow-x:auto;scrollbar-width:none;white-space:nowrap}
  .cnt{flex:none;font:12px var(--mono);color:var(--dim);margin-left:10px}.cnt.bad{color:var(--warn)}
</style>
