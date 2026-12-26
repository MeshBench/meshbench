<script lang="ts">
  import type { Power } from './power.svelte';

  // Where one node's current goes. Measured from the emulated hardware when its
  // board reports it - the radio's time in each state and the CPU's executed
  // instructions, priced at datasheet currents - and otherwise said plainly to
  // be an estimate from airtime, so the two are never mistaken for each other.
  let { p }: { p?: Power } = $props();

  const rows = $derived.by(() => {
    const d = p?.draw;
    if (!d) return [];
    const r: [string, number, string][] = [
      ['Radio listening', d.radio_rx_ma, 'Receiving or checking the channel'],
      ['Radio sending', d.radio_tx_ma, 'Transmitting, at the power it was sent at'],
      ['Radio resting', d.radio_rest_ma, 'Asleep or in standby, and waking up'],
    ];
    if (d.cpu_priced) {
      r.push([`Processor working`, d.cpu_run_ma, `Running instructions ${(d.cpu_share * 100).toFixed(1)}% of the time`]);
      r.push(['Processor asleep', d.cpu_sleep_ma, 'Halted, waiting for something to happen']);
    }
    r.push(['Rest of the board', d.board_ma, "The board's own standing draw"]);
    return r;
  });
  const top = $derived(Math.max(0.001, ...rows.map(r => r[1])));
  const fmt = (ma: number) => (ma >= 1 ? ma.toFixed(1) : ma >= 0.01 ? ma.toFixed(2) : '<0.01') + ' mA';
</script>

{#if p}
  <section class="draw" aria-label="Where the current goes">
    <h4>Where the current goes</h4>
    {#if p.measured_by === 'hardware' && p.draw}
      <ul>
        {#each rows as [label, ma, tip] (label)}
          <li title={tip}>
            <span>{label}</span>
            <i aria-hidden="true"><b style:width="{(ma / top) * 100}%"></b></i>
            <em>{fmt(ma)}</em>
          </li>
        {/each}
      </ul>
      <p class="how tell">
        Measured from the emulated hardware: how long the radio spent in each state and how much the processor
        worked{p.draw.mcu ? ` (${p.draw.mcu})` : ''}, at datasheet currents. Radio on its
        {p.draw.regulator === 'dcdc' ? 'DC-DC' : 'LDO'} regulator.{p.draw.cpu_priced ? '' : ' This processor has no datasheet figures here yet, so it is left out.'}
      </p>
    {:else}
      <p class="how tell">
        Estimated from time on air with a typical board's currents. An emulated nRF52 board measures it from its own
        hardware after half a minute of running.
      </p>
    {/if}
  </section>
{/if}

<style>
  .draw{display:flex;flex-direction:column;gap:6px}
  h4{margin:0;font-size:13px;font-weight:600}
  ul{margin:0;padding:0;list-style:none;display:flex;flex-direction:column;gap:5px}
  li{display:grid;grid-template-columns:120px 1fr 64px;gap:8px;align-items:center;font-size:12.5px;cursor:default}
  li span{color:var(--dim)}
  li i{height:8px;background:var(--sunk);border-radius:min(4px,var(--round));overflow:hidden;display:block}
  li i b{display:block;height:100%;background:var(--crest);border-radius:0 4px 4px 0;min-width:2px}
  li em{font:400 12px var(--mono);font-style:normal;text-align:right;color:var(--ink)}
  li:hover span{color:var(--ink)}
  .how{margin:0;color:var(--dim);font-size:12px;line-height:1.45}
</style>
