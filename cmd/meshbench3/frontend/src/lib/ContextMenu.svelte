<script lang="ts">
  // What can be done with the thing right-clicked, wherever the map is drawn.
  import { S, act } from './store.svelte';
  import { inWindow } from './floating';
</script>

{#if S.ctx}
  <button type="button" class="ctxscrim" aria-label="Close menu" onclick={() => (S.ctx = null)} oncontextmenu={e => { e.preventDefault(); S.ctx = null; }}></button>
  <div class="ctx" use:inWindow style:left="{S.ctx.x}px" style:top="{S.ctx.y}px" role="menu">
    {#each S.ctx.items as it}<button type="button" role="menuitem" onclick={() => { const c = it; S.ctx = null; if (c.act) c.act(); else if (c.verb) act(c.verb); }}>{it.label}{#if it.verb}<code>{it.verb}</code>{/if}</button>{/each}
  </div>
{/if}

<style>
  .ctxscrim{position:fixed;inset:0;z-index:50;background:none;border:0}
  .ctx{position:fixed;z-index:51;width:260px;background:var(--s1);border:1px solid var(--line2);border-radius:min(12px,var(--round));padding:5px;box-shadow:0 20px 50px rgba(0,0,0,.6)}
  .ctx button{display:flex;flex-direction:column;align-items:flex-start;width:100%;border:0;background:none;text-align:left;padding:7px 10px;border-radius:min(7px,var(--round))}
  .ctx button:hover{background:var(--s3)}.ctx code{color:var(--faint);font-size:10.5px}
</style>
