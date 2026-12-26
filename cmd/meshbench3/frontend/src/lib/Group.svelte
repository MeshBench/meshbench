<script lang="ts">
  // One fold of a property list: its name, a word on how it stands while it is
  // shut, and a Reset once something in it has been changed.
  import type { Snippet } from 'svelte';
  import { ABOUT, G, fold } from './groups.svelte';
  import { S } from './store.svelte';

  let { id, name = id, says = '', reset, extra, children }: { id: string; name?: string; says?: string; reset?: () => unknown; extra?: Snippet; children: Snippet } = $props();
  const open = $derived(!!G.open[id]);
  let el = $state<HTMLElement>();
  // Asked for from the map, a menu or a script: opened and brought into view.
  let was = '';
  $effect(() => {
    const want = S.ntab;
    if (want === id && was !== want && was !== '') { if (!G.open[id]) fold(id, true); el?.scrollIntoView({ block: 'nearest' }); }
    was = want || 'none';
  });
</script>

<section class="group" bind:this={el}>
  <div class="head"><button type="button" class="fold" aria-label={!open && says ? `${name}, ${says}` : name} aria-expanded={open} title={ABOUT[id]} onclick={() => fold(id, !open)}><i aria-hidden="true"></i><b>{name}</b>{#if !open && says}<span>{says}</span>{/if}</button>{@render extra?.()}{#if reset}<button type="button" class="reset" title="Put this group back to what it was when you opened it" onclick={() => reset()}>Reset</button>{/if}</div>
  {#if open}<div class="rows">{@render children()}</div>{/if}
</section>

<style>
  .group{border-bottom:1px solid var(--line)}
  .head{display:flex;align-items:center;min-height:30px;gap:8px;padding-right:11px}
  .fold{flex:1;display:flex;align-items:center;gap:7px;border:0;background:none;padding:0 0 0 9px;min-height:30px;text-align:left;font-size:13px}
  .fold:hover{background:var(--s2)}
  b{font-weight:600}.fold span{margin-left:auto;color:var(--faint);font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
  i{border:4px solid transparent;border-left:6px solid var(--dim);width:0;height:0;margin-left:2px;flex:none}[aria-expanded=true] i{transform:rotate(90deg) translate(1px,2px)}
  .reset{border:0;background:none;color:var(--crest);font-size:12px;padding:4px 0}
  .rows{padding:2px 11px 10px 26px;display:flex;flex-direction:column;gap:var(--gap)}
</style>
