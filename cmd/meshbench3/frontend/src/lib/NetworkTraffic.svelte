<script lang="ts">
  // The real network's own packets, carried by the nodes imported from it.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import Act from './Act.svelte';
  import Fix from './Fix.svelte';
  import Prop from './Prop.svelte';

  let { url }: { url: string } = $props();
  type Traffic = { url: string; hours: number; total: number; sent: number; nodes: number; per_hour: number; reading: boolean; failed: string };
  let t = $state<Traffic | null>(null), hours = $state('6');
  async function read() { const r = await B.Do('traffic.status', {}); if (r.ok) t = r.value as Traffic; }
  $effect(() => { read(); const k = setInterval(read, 1500); return () => clearInterval(k); });
  async function go() { const r = await B.Do('traffic.fetch', { ...(url ? { url } : {}), hours }); if (!r.ok) toast(r.said); read(); }
  async function stop() { const r = await B.Do('traffic.stop', {}); if (!r.ok) toast(r.said); read(); }
  const from = $derived(url || t?.url || '');
</script>

<h4>Traffic</h4>
{#if !D.nodes.length || !from}<Fix status="Needs a site" why="Look at a site and import it first. Until then the network carries only its own adverts." />
{:else}
  <Prop name="How much"><select bind:value={hours} aria-label="How much real traffic" title="It plays at the pace it was heard, so an hour of it lasts an hour of the run."><option value="1">The last hour</option><option value="6">The last 6 hours</option><option value="24">The last day</option></select></Prop>
  {#if t?.total}
    <Prop name="Packets" tip="Packets that reached the {t.nodes} repeaters here that carried any.">{t.sent.toLocaleString()} of {t.total.toLocaleString()}</Prop>
    <Prop name="An hour" tip="About how many reach this network each hour.">{Math.round(t.per_hour).toLocaleString()}</Prop>
  {/if}
  <div class="btns">
    <Act icon="play" word={t?.reading ? 'Reading…' : t?.total ? 'Read again' : 'Use real traffic'} tip="Carries the packets the real network carried, starting now. Read and apply the regions first, or repeaters drop what is meant for one." verb="traffic.fetch" disabled={!!t?.reading} onclick={go} />
    {#if t?.reading || t?.total}<Act icon="stop" word="Stop" tip="Back to a network that carries only its own adverts." verb="traffic.stop" onclick={stop} />{/if}
  </div>
  {#if t?.failed}<Fix status="Reading failed" why={t.failed} />{:else if t && !t.reading && t.url && !t.total}<Fix status="Nothing to carry" why="None of the packets in that time passed through a repeater here." />{/if}
{/if}
