<script lang="ts">
  // How worn a board's flash is. Asked again now and then while the page is
  // open: a board erases a few times a minute at most.
  import { untrack } from 'svelte';
  import { wearWords, type Chip } from './flashwear';

  let { node, api, running = false }: { node: string; api: any; running?: boolean } = $props();
  let chips = $state<Chip[]>([]), ran = $state(0);
  $effect(() => {
    const n = node;
    if (!running) { chips = []; return; }
    let live = true;
    const look = () => api.Do('board.wear', { node: n }).then((r: any) => {
      if (live) { chips = r.ok ? r.value?.chips ?? [] : []; ran = r.value?.ran_s ?? 0; }
    });
    untrack(look);
    const t = setInterval(look, 5000);
    return () => { live = false; clearInterval(t); };
  });
</script>

{#if chips.length}
  <section data-verb="board.wear">
    <h4>Flash wear</h4>
    {#each chips as c (c.chip)}
      {@const w = wearWords(c, ran)}
      <div class="worn" title={w.detail}>
        <p><b>{c.label}</b> <span>{w.used}</span></p>
        <meter min="0" max="1" high="0.8" value={Math.min(1, c.busiest / c.rated)} aria-label="{c.label} wear">{w.used}</meter>
        <p class="note">{w.left}</p>
      </div>
    {/each}
    <p class="note tell">Flash wears out a little each time it is erased. This counts the most-used part of each chip.</p>
  </section>
{/if}

<style>
  section{display:flex;flex-direction:column;gap:6px}
  h4{margin:0;font-size:13px;font-weight:600}
  .worn{display:flex;flex-direction:column;gap:3px;font-size:12.5px}
  p{margin:0}.worn p:first-child{display:flex;justify-content:space-between;gap:8px}
  b{font-weight:600}
  meter{width:100%;height:8px}
</style>
