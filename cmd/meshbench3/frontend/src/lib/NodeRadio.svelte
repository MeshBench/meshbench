<script lang="ts">
  // A node's radio twice over: what the network gives it, and what its
  // chip and firmware say it is set to. The node answers when
  // the engine steps, so a paused run is told that and offered one step.
  import Fix from './Fix.svelte';
  import { S } from './store.svelte';
  type Radio = { freq_mhz: number; bandwidth_hz: number; spreading_factor: number; coding_rate: number; tx_dbm: number };
  type Answer = { node: string; assumed: Radio; reported: Radio | null; note?: string; differences?: string[] };
  let { node, api, playing, adoptable = false, companion = false }: { node: string; api: { Do: (v: string, p: any) => Promise<{ ok: boolean; said: string; value?: any }> }; playing: boolean; adoptable?: boolean; companion?: boolean } = $props();
  let r = $state<Answer | null>(null), said = $state(''), asking = $state(false);

  async function ask() {
    asking = true; said = '';
    for (let i = 0; i < 8; i++) {
      const x = await api.Do('node.radio', { node });
      if (!x.ok) { said = x.said; break; }
      r = x.value as Answer;
      if (r.reported || !playing) break;
      await new Promise(res => setTimeout(res, 700));
    }
    asking = false;
  }
  async function stepThenAsk() {
    const x = await api.Do('sim.step', {});
    if (!x.ok) { said = x.said; return; }
    await ask();
  }
  // The model taking the node's word for it. The engine is rebuilt on the new
  // numbers, so the run goes back to its start, which is said beside the button.
  async function adopt() {
    const x = await api.Do('node.radio_adopt', { node });
    said = x.ok ? '' : x.said;
    if (x.ok) await ask();
  }
  let asked = '';
  $effect(() => { if (node !== asked) { asked = node; r = null; ask(); } });

  // The model keeps the coding rate as LoRa's 1-4 index; the CLI gives the
  // denominator. Both are shown as the 4/x a person recognises.
  const cr = (c: number) => `4/${c <= 4 ? c + 4 : c}`;
  const rows = $derived(r ? [
    ['Frequency', `${r.assumed.freq_mhz.toFixed(3)} MHz`, r.reported ? `${r.reported.freq_mhz.toFixed(3)} MHz` : ''],
    ['Bandwidth', `${(r.assumed.bandwidth_hz / 1000).toFixed(1)} kHz`, r.reported ? `${(r.reported.bandwidth_hz / 1000).toFixed(1)} kHz` : ''],
    ['Spreading factor', `SF${r.assumed.spreading_factor}`, r.reported ? `SF${r.reported.spreading_factor}` : ''],
    ['Coding rate', cr(r.assumed.coding_rate), r.reported ? cr(r.reported.coding_rate) : ''],
    ['Transmit power', `${r.assumed.tx_dbm} dBm`, r.reported ? `${r.reported.tx_dbm} dBm` : ''],
  ] : []);
</script>

{#if said}<p class="err" role="alert">{said}</p>{/if}
{#if r}
  <table>
    <thead><tr><th></th><th>The network</th><th>The node says</th></tr></thead>
    <tbody>{#each rows as [k, m, n]}<tr class:off={n && n !== m}><th scope="row">{k}</th><td>{m}</td><td>{n || '—'}</td></tr>{/each}</tbody>
  </table>
  {#if r.reported}
    <p class="note">{r.differences?.length ? 'The node is set differently from the network. The run uses what its radio is set to.' : 'The node is on the network\'s settings.'}</p>
    {#if r.differences?.length && adoptable}<button type="button" class="btn" onclick={adopt}>Use the node's settings</button><p class="note tell">Measures every link again, and takes the run back to its start.</p>
    {:else if companion && r.differences?.length}<p class="note">Open this node's chat in Messages, and the network can take the node's settings.</p>{/if}
  {:else if asking}
    <p class="note">Asking the node over its console…</p>
  {:else if !playing}
    {#if S.guided}<p class="note">The node answers over its console when the run moves. It is paused, so only the network's settings are shown.</p>
    <button type="button" class="btn" onclick={stepThenAsk}>Step once and ask the node</button>
    {:else}<Fix status="Paused, so it can't answer" why="The node answers over its console when the run moves. This steps the run once and asks it." icon="step" word="Ask" verb="sim.step" go={stepThenAsk} />{/if}
  {:else}
    <p class="note">The node has not answered yet.</p>
  {/if}
{:else if asking}<p class="note">Asking the node…</p>{/if}
{#if r?.reported || (r && playing && !asking)}<button type="button" class="btn ghost" onclick={ask}>Ask again</button>{/if}

<style>
  table { width: 100%; border-collapse: collapse; font-size: 13px; margin: 4px 0 6px; }
  th, td { text-align: right; padding: 3px 0; } th:first-child { text-align: left; color: var(--dim); font-weight: 400; }
  thead th { color: var(--dim); font-weight: 500; font-size: 12px; }
  tr.off td:last-child { color: var(--warn); }
  .err { color: var(--fail); font-size: 12.5px; }
</style>
