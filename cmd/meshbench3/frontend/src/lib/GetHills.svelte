<script lang="ts">
  // The ground missing under the coverage on the map: what it would cost, and
  // one button that fetches it and has the coverage drawn again.
  import { MT } from './maptool.svelte';
  import { D, run } from './store.svelte';
  import { B } from './api';
  let { small = false }: { small?: boolean } = $props();
  let mb = $state(0), allowed = $state(true);
  const busy = $derived((D.view?.jobs ?? []).some(j => /fetching terrain/.test(j)));
  $effect(() => {
    if (!MT.coverage || busy) return;
    B.Ask('coverage.fetch_ground', { estimate: true }).then(r => {
      const v = r?.ok ? (r.value as { to_fetch: number; bytes_rough: number; allowed?: boolean }) : null;
      mb = v?.to_fetch ? Math.max(1, Math.round(v.bytes_rough / 2 ** 20)) : 0; allowed = v?.allowed ?? true;
    });
  });
  async function get() { if (!allowed) await run('terrain.allow', { on: 'true' }); await run('coverage.fetch_ground'); }
</script>

{#if mb && MT.coverage}<button type="button" class:btn={!small} class:small disabled={busy} data-verb="coverage.fetch_ground" title="Download the ground missing under this coverage, then draw it again" onclick={get}>{busy ? 'Getting the hills…' : `Get the hills (${mb} MB)`}</button>{/if}

<style>.small{border:0;background:none;color:var(--ink);font:inherit;padding:0 6px;margin-left:6px;cursor:pointer;text-decoration:underline;white-space:nowrap}.small:disabled{color:var(--faint);text-decoration:none;cursor:default}</style>
