<script lang="ts">
  // One property: its name on the left and its value on the right.
  import type { Snippet } from 'svelte';
  let { name, tip = '', children }: { name: string; tip?: string; children: Snippet } = $props();
</script>

<div class="prop" title={tip || undefined}><span>{name}</span><div>{@render children()}</div></div>

<style>
  .prop{display:flex;align-items:center;gap:10px;min-height:26px;font-size:13px;margin:calc(var(--gap) * -.5) 0}
  .prop>span{color:var(--dim);flex:none}
  .prop>div{margin-left:auto;display:flex;align-items:center;gap:8px;font:12.5px var(--mono);text-align:right;overflow-wrap:anywhere}
  .prop :global(select),.prop :global(input:not([type=checkbox])){border:1px solid transparent;background:none;color:var(--crest);font:12.5px var(--mono);text-align:right;padding:2px 0 !important;min-height:24px;border-radius:var(--round);max-width:210px}
  .prop :global(select){padding-right:14px !important;background-position:right 1px center !important}
  .prop :global(select:hover),.prop :global(input:not([type=checkbox]):hover),.prop :global(input:not([type=checkbox]):focus){background:var(--sunk);border-color:var(--line2)}
  .prop :global(select option){background:var(--s1);color:var(--ink)}
  .prop :global(input[type=checkbox]){accent-color:var(--crest)}
</style>
