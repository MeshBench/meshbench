<script lang="ts">
  // Everything a node reports about itself, read from the session each second.
  import { groupReadings, readingText, type Reading } from './readings';

  let { node, api }: { node: string; api: any } = $props();
  let rows = $state.raw<Reading[]>([]), said = $state('');
  $effect(() => {
    const at = node; let off = false;
    rows = [];
    const read = async () => {
      const r = await api.Do('node.channels', { node: at });
      if (off) return;
      rows = r.ok ? r.value?.channels ?? [] : []; said = r.ok ? '' : r.said;
    };
    read();
    const t = setInterval(read, 1000);
    return () => { off = true; clearInterval(t); };
  });
  const groups = $derived(groupReadings(rows, node));
</script>

{#if groups.length}
  <div class="cols">
    {#each groups as g (g.name)}
      <section><h4>{g.name}</h4><dl>{#each g.rows as r (r.id + r.label + r.note)}<dt title={r.note}>{r.label}</dt><dd>{readingText(r)}</dd>{/each}</dl></section>
    {/each}
  </div>
{:else}<p class="note">{said || 'It reports once it is running.'}</p>{/if}

<style>
  .cols{columns:210px;column-gap:26px}
  section{break-inside:avoid;margin-bottom:14px}
  h4{margin:0 0 4px;font:600 13px var(--body)}
  dl{display:grid;grid-template-columns:1fr auto;gap:3px 12px;margin:0;font-size:12.5px}
  dt{color:var(--dim)}dd{margin:0;text-align:right;font:12px var(--mono);font-variant-numeric:tabular-nums}
  .note{margin:0}
</style>
