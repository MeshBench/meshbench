<script lang="ts">
  // Who is attached to this node's endpoints now, with Drop beside each. An
  // endpoint nobody holds says so, which is how a phone that failed to
  // connect becomes obvious.
  import { toast } from './store.svelte';
  import { poll } from './parts.svelte';
  import { B } from './api';

  let { node }: { node: string } = $props();
  let eps = $state<any[]>([]);
  const KIND: Record<string, string> = { ble: 'Bluetooth', tcp: 'TCP', serial: 'Serial', pty: 'Serial' };

  $effect(() => {
    node;
    // An app comes and goes without saying, so the session is asked who holds
    // the endpoints for as long as this is open.
    const ask = () => B.Do('bench.refresh', {});
    ask();
    const t = setInterval(ask, 2000);
    const stop = poll('endpoints', 2000, v => (eps = (v?.apps ?? []).filter((e: any) => e.Node === node)));
    return () => { clearInterval(t); stop(); };
  });
  async function drop() {
    const r = await B.Do('bench.drop', { node });
    toast(r.ok ? `Dropped the apps on ${node}` : r.said);
  }
</script>

{#if eps.length}
  <section>
    <h4>Connected now</h4>
    {#each eps as e}
      <div class="ep" class:on={e.Attached}><i></i><span>{KIND[e.Kind] ?? e.Kind} {e.Addr}</span><em>{e.Kind === 'ble' ? (e.Attached ? 'a phone is connected' : 'advertised, no phone connected yet') : e.Attached ? 'an app is attached' : 'open, nobody attached'}</em></div>
    {/each}
    {#if eps.some(e => e.Attached)}<button type="button" class="btn ghost" onclick={drop}>Drop them</button>{/if}
    <p class="note tell">A dropped app can reconnect; to stop that, stop serving.</p>
  </section>
{/if}

<style>
  section{display:flex;flex-direction:column;gap:6px}
  h4{margin:0;font-size:13px;font-weight:600}
  .ep{display:grid;grid-template-columns:10px 1fr auto;gap:8px;align-items:center;font-size:13px}
  .ep i{width:8px;height:8px;border-radius:50%;border:1.5px solid var(--faint)}.ep.on i{background:var(--pass);border-color:transparent}
  .ep span{font-family:var(--mono);font-size:12px;overflow-wrap:anywhere}.ep em{font-style:normal;color:var(--dim);font-size:12px}
  .note{margin:0}
</style>
