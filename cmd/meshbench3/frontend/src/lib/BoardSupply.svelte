<script lang="ts">
  // A board's own power hardware, filled in: the cells in its slots, and how a
  // panel reaches the pack - through the board's charger, through an MPPT
  // controller put between them, or, on a board with no solar input, only
  // through one. The battery and panel are the same widgets the breadboard
  // draws, so a change here is a change there.
  import { CHEMS, supply, type BNode } from './bench.svelte';
  import BatteryState from './BatteryState.svelte';
  import { P } from './power.svelte';
  import { EMU, fitCells, panelOn, type Profile } from './emu.svelte';

  let { n, i, prof }: { n: BNode; i: number; prof: Profile } = $props();
  const sup = $derived(prof.supply!);
  const sp = $derived(supply(i));
  const cells = CHEMS.filter(([c]) => !c.includes('AA'));
  const fitted = $derived<boolean[]>(sp.batt?.cfg.fitted ?? Array(sup.slots).fill(false));
  const count = $derived(fitted.filter(Boolean).length);
  // What the next cell fitted will be, while none is.
  let cell0 = $state(3000), chem0 = $state(cells[0][0]);
  const per = $derived<number>(sp.batt?.cfg.cell ?? cell0);
  const chem = $derived<string>(sp.batt?.cfg.chem ?? chem0);
  const volts = $derived((CHEMS.find(c => c[0] === chem) ?? cells[0])[1]);
  const total = $derived(sup.parallel ? count * per : (count ? per : 0));
  const avg = $derived(P.by[n.name]?.avg_ma ?? 0);
  const soc = $derived(P.by[n.name]?.soc);

  function setSlots(f: boolean[], cell = per, kind = chem) {
    cell0 = cell; chem0 = kind;
    fitCells(i, f, cell, kind);
  }
  const toggle = (s: number) => setSlots(fitted.map((v, j) => (j === s ? !v : v)));

  const addPanel = (charger: 'own' | 'mppt') => panelOn(i, charger);
  const pct = (x: number) => `${Math.round(x * 100)}%`;
</script>

<section class="bs">
  <div class="hd"><h4>Battery</h4><span class="dim">{sup.slots > 1 ? `${sup.slots} slots, ${sup.parallel ? 'in parallel' : 'in series'}` : 'one connector'} · {sup.holder}</span></div>
  <div class="slots">
    {#each fitted as on, s}
      <button type="button" class="slot" class:on aria-pressed={on} aria-label="Slot {s + 1}, {on ? 'fitted' : 'empty'}" onclick={() => toggle(s)}><small>{sup.slots > 1 ? `Slot ${s + 1}` : 'Pack'}</small><b>{on ? `${per} mAh` : 'empty'}</b></button>
    {/each}
  </div>
  <div class="two">
    <label class="fld">Cell type<select value={chem} onchange={e => setSlots(fitted, per, (e.target as HTMLSelectElement).value)}>{#each cells as [c]}<option>{c}</option>{/each}</select></label>
    <label class="fld">mAh per cell<input type="number" min="100" step="100" value={per} onchange={e => { const v = +(e.target as HTMLInputElement).value; if (v > 0) setSlots(fitted, v); }} /></label>
  </div>
  <div class="tot"><span>{count ? `${count} of ${sup.slots} × ${per} mAh` : 'No cells fitted'}</span><b>{total.toLocaleString('en-GB')} mAh · {(total * volts / 1000).toFixed(1)} Wh</b></div>
  {#if total && soc != null}<p class="dim">This run has used {((1 - soc) * total).toFixed(1)} mAh so far: {(soc * 100).toFixed(soc > 0.99 && soc < 1 ? 2 : 1)}% left, {P.by[n.name]?.volts?.toFixed(2)} V at the pack.</p>{/if}
  {#if sp.batt}<BatteryState w={sp.batt} now={soc} />{/if}
</section>

<section class="bs">
  <h4>Charging from the sun</h4>
  {#if sp.solar}
    <div class="row" role="radiogroup" aria-label="Charger">
      {#if sup.solar}<button type="button" role="radio" class="ch" aria-checked={sp.solar.cfg.charger !== 'mppt'} onclick={() => (sp.solar!.cfg.charger = 'own')}><b>The board's own charger</b><small>As built, {pct(prof.charge_efficiency || 0.75)} of the panel's output reaches the pack.</small></button>{/if}
      <button type="button" role="radio" class="ch" aria-checked={sp.solar.cfg.charger === 'mppt' || !sup.solar} onclick={() => (sp.solar!.cfg.charger = 'mppt')}><b>{sup.solar ? 'Add an MPPT controller' : 'An external MPPT controller'}</b><small>Between the panel and the battery, {pct(EMU.mppt)}: more on dull days.</small></button>
    </div>
    <label class="fld w">Panel, watts<input type="number" min="0" step="1" bind:value={sp.solar.cfg.watts} /></label>
    {#if sup.solar && sp.solar.cfg.watts > 0}<p class="dim">The board's input takes up to {sup.solar_max_v} V, so use a panel made for 5 V USB charging.</p>{/if}
  {:else if sup.solar}
    <button type="button" class="btn" onclick={() => addPanel('own')}>Add a panel</button>
  {:else}
    <p class="note">This board charges from USB only, so a panel cannot be wired to it directly.</p>
    <button type="button" class="btn" onclick={() => addPanel('mppt')}>Add a panel through an external charge controller</button>
  {/if}
</section>

<section class="bs">
  <h4>What it gives you</h4>
  <p class="plain">{!total ? (sup.solar && supply(i).solar ? 'No cells fitted: it runs only while the panel covers what it draws, so it goes off at night.' : 'No cells fitted: it runs only while something else powers it.') : avg > 0 ? `With no sun at all, about ${Math.round(total / avg / 24)} days from full to the cut-off, at the ${avg.toFixed(1)} mA it has averaged this run.` : 'Press Play: once it has run, this says how many days the pack lasts with no sun.'}</p>
</section>

<style>
  .bs{display:flex;flex-direction:column;gap:8px;border-top:1px solid var(--line);padding-top:10px}
  .bs:first-child{border-top:0;padding-top:0}
  h4{font:600 13px var(--body);color:var(--dim);margin:0}
  .hd{display:flex;justify-content:space-between;align-items:baseline;gap:8px;flex-wrap:wrap}
  .dim{color:var(--dim);font-size:12px;margin:0}
  .slots{display:flex;gap:6px;flex-wrap:wrap}
  .slot{display:flex;flex-direction:column;align-items:flex-start;gap:1px;width:84px;min-height:48px;padding:6px 9px;border-radius:min(9px,var(--round));border:1.5px dashed var(--line2);background:var(--sunk);color:var(--ink)}
  .slot.on{border-style:solid;border-color:var(--pass);background:var(--s3)}
  .slot small{font-size:11px;color:var(--dim)}.slot b{font-size:12px;font-weight:500}
  .two{display:grid;grid-template-columns:1fr 1fr;gap:8px}
  .fld{display:flex;flex-direction:column;gap:4px;color:var(--dim);font-size:13px}
  .fld.w{max-width:140px}
  .fld input,.fld select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:7px 9px;font-size:min(14px,var(--ctl));min-height:min(36px,var(--row));color:var(--ink);width:100%;box-sizing:border-box}
  .tot{display:flex;justify-content:space-between;gap:8px;flex-wrap:wrap;background:var(--s2);border:1px solid var(--line);border-radius:min(9px,var(--round));padding:8px 10px;font-size:13px;color:var(--dim)}
  .tot b{font:400 13px var(--mono);color:var(--ink)}
  .row{display:flex;flex-direction:column;gap:6px}
  .ch{display:flex;flex-direction:column;gap:2px;text-align:left;padding:8px 10px;border-radius:min(9px,var(--round));border:1.5px solid var(--line);background:var(--s2);color:var(--ink);min-height:min(44px,var(--row))}
  .ch[aria-checked=true]{border-color:var(--crest);background:var(--s3)}
  .ch b{font-weight:600;font-size:13px}.ch small{color:var(--dim);font-size:12px}
  .note,.plain{margin:0;font-size:13px;color:var(--dim);line-height:1.45}
  .plain{color:var(--ink)}
</style>
