<script lang="ts">
  // The top of every panel in Full: a tab for each thing it holds, and the
  // panel's own menu at the right.
  import type { Snippet } from 'svelte';
  import MenuButton from './MenuButton.svelte';
  import type { Item } from './menus';
  export type Tab = { id: string; label: string; tip?: string };
  let { tabs, on, pick, menu, label = 'Panel menu', drag, children }: { tabs: Tab[]; on: string; pick: (id: string) => void; menu: () => Item[]; label?: string; drag?: (id: string, e: PointerEvent) => void; children?: Snippet } = $props();
</script>

<div class="ph">
  <div class="tabs" role="tablist">
    {#each tabs as t (t.id)}<button type="button" role="tab" aria-selected={on === t.id} class:drag={!!drag} title={t.tip ?? ''} onclick={() => pick(t.id)} onpointerdown={e => { if (e.button === 0) drag?.(t.id, e); }}>{t.label}</button>{/each}
  </div>
  {@render children?.()}
  <MenuButton items={menu} {label} tip="Help, script commands, and this panel in a window of its own" cls="pm">≡</MenuButton>
</div>

<style>
  .ph{flex:none;display:flex;align-items:stretch;height:30px;border-bottom:1px solid var(--line);background:var(--sunk)}
  .tabs{flex:1;display:flex;min-width:0;overflow-x:auto;scrollbar-width:none}
  .tabs button{flex:0 1 auto;min-width:56px;max-width:220px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;border:0;border-right:1px solid var(--line);background:none;color:var(--dim);padding:0 12px;font-size:13px;outline-offset:-2px}
  .tabs button:hover{color:var(--ink)}
  .tabs button[aria-selected=true]{color:var(--ink);background:var(--s1);box-shadow:inset 0 -2px 0 var(--crest)}
  .drag{touch-action:none}
  .ph :global(.pm){border:0;background:none;color:var(--dim);width:32px;font-size:16px;line-height:1}
  .ph :global(.pm:hover),.ph :global(.pm[aria-expanded=true]){color:var(--ink);background:var(--s2)}
</style>
