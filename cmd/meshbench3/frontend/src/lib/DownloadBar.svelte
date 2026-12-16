<script lang="ts">
  // How far one firmware download has got, from its job: a bar in kB while it
  // runs, and the reason with a retry when it stops short.
  import { DL, kB, type Dl } from './downloads.svelte';

  let { k, retry }: { k: string; retry?: () => void } = $props();
  const d: Dl | undefined = $derived(DL[k]);
  // A job opens as 0 of 1 until the file's size is known: that is the time
  // spent finding it in the release, not a 1 kB download.
  const sized = $derived(!!d && d.total > 1);
  const pct = $derived(d && sized ? Math.min(100, Math.round((100 * d.done) / d.total)) : 0);
</script>

{#if d && !d.finished}
  <div class="dl" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow={sized ? pct : undefined} aria-label="Download">
    <div class="track"><div class="fill" class:wait={!sized} style:width={sized ? `${pct}%` : '30%'}></div></div>
    <small>{sized ? `${kB(d.done)} of ${kB(d.total)}` : 'Finding it in the release…'}</small>
  </div>
{:else if d?.failed}
  <div class="dl bad" role="alert">
    <small>Download failed: {d.what.replace(/^download failed:\s*/, '')}</small>
    {#if retry}<button type="button" class="btn" onclick={retry}>Try again</button>{/if}
  </div>
{/if}

<style>
  .dl { display: flex; flex-direction: column; gap: 4px; }
  .track { height: 6px; border-radius: 3px; background: var(--line); overflow: hidden; }
  .fill { height: 100%; background: var(--relay); transition: width .3s; }
  .fill.wait { animation: slide 1.2s ease-in-out infinite; }
  @keyframes slide { from { transform: translateX(-100%); } to { transform: translateX(340%); } }
  small { color: var(--dim); font-variant-numeric: tabular-nums; }
  .bad small { color: var(--fail); }
  .bad { gap: 6px; align-items: flex-start; }
  @media (prefers-reduced-motion: reduce) { .fill.wait { animation: none; } }
</style>
