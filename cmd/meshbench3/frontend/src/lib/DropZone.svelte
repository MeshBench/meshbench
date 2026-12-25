<script lang="ts">
  // Where a dragged panel would land.
  import { DD } from './dockdrag.svelte';
  import { TABS } from './docklayout';
  import { panelLabel } from './panels.svelte';
</script>

{#if DD.id}
  {#if DD.rect}<div class="zone" style:left="{DD.rect.x}px" style:top="{DD.rect.y}px" style:width="{DD.rect.w}px" style:height="{DD.rect.h}px"></div>{/if}
  <div class="tab" style:left="{DD.x + 10}px" style:top="{DD.y + 8}px">{TABS.includes(DD.id) ? DD.id : panelLabel(DD.id)}</div>
{/if}

<style>
  .zone{position:fixed;z-index:70;pointer-events:none;background:color-mix(in srgb,var(--crest) 28%,transparent);border:2px solid var(--crest)}
  .tab{position:fixed;z-index:71;pointer-events:none;background:var(--s3);border:1px solid var(--crest);padding:3px 10px;font-size:13px}
</style>
