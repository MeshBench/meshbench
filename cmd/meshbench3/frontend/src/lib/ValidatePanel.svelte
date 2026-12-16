<script lang="ts">
  // The model held up against what the real network heard: fetch what was
  // received, see how far the predictions were off, and correct the model by
  // that much if it is worth it. The comparison runs by itself when the
  // fetch lands, so there are three things to press, not four.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { poll } from './parts.svelte';

  type Res = { Matched: number; Unmatched: number; OffScenario: number; NoLink: number; Censored: number; MedianDB: number; IQRdB: number };
  type Job = { id: string; done: number; total: number; finished: boolean; failed: boolean };
  let url = $state('');
  let hours = $state('24');
  let res = $state<Res | null>(null);
  let excess = $state(0);
  let calibrated = $state(false);
  let observed = $state(0);
  let job = $state<Job | undefined>();
  $effect(() => poll('study', 1500, v => {
    res = v?.residuals ?? null; excess = v?.excessDb ?? 0; calibrated = !!v?.calibrated; observed = v?.observed ?? 0;
    job = (v?.jobs ?? []).find((j: Job) => j.id === 'validate');
    if (!url && v?.import?.URL) url = v.import.URL;
  }));
  const busy = $derived(!!job && !job.finished);
  // The median says which way the model is wrong; the spread says how much
  // one number can fix. The correction is the extra loss plus the median, and
  // the extra loss cannot go below none, so a model already at none that is
  // too harsh cannot be made kinder this way. Under half a decibel is noise.
  const target = $derived(res ? Math.max(0, excess + res.MedianDB) : excess);
  const worth = $derived(!!res && res.Matched >= 10 && Math.abs(target - excess) >= 0.5);

  async function fetchHeard(e: Event) {
    e.preventDefault();
    const r = await B.Do('validate.fetch', { ...(url.trim() ? { url: url.trim() } : {}), hours });
    if (!r.ok) toast(r.said);
  }
  async function correct() { toast((await B.Do('validate.calibrate', {})).said); }
  async function undo() { toast((await B.Do('validate.uncalibrate', {})).said); }
</script>

<ol class="steps">
  <li>
    <b>Fetch what was heard</b>
    <form class="row" onsubmit={fetchHeard}>
      <input bind:value={url} placeholder="https://corescope.example.net" aria-label="The CoreScope deployment's address" />
      <select bind:value={hours} aria-label="How far back"><option value="6">6 hours</option><option value="24">a day</option><option value="168">a week</option></select>
      <button type="submit" class="btn" disabled={busy}>{busy ? 'Fetching…' : 'Fetch'}</button>
    </form>
    <p class="note">Every reception the real network reported, with its signal-to-noise, for the nodes loaded here.{#if job?.failed} The last fetch failed; the status line says why.{/if}</p>
  </li>
  <li>
    <b>Compare</b>
    {#if res}
      <p class="sum">Predictions were <span class="big">{Math.abs(res.MedianDB).toFixed(1)} dB {res.MedianDB > 0 ? 'too kind' : 'too harsh'}</span> on the middle link, give or take {(res.IQRdB / 2).toFixed(1)} dB.</p>
      <ul class="why">
        <li>{res.Matched} receptions matched a link here{res.Censored ? `, ${res.Censored} of them past what the radio can report and left out of the fit` : ''}</li>
        {#if res.OffScenario}<li>{res.OffScenario} heard by or from a node not loaded here</li>{/if}
        {#if res.NoLink}<li>{res.NoLink} between nodes whose link is not measured yet</li>{/if}
      </ul>
    {:else}<p class="note">{observed ? `${observed} receptions fetched; comparing…` : 'Fetch first.'}</p>{/if}
  </li>
  <li>
    <b>Correct</b>
    <p class="note">The model runs with {excess.toFixed(1)} dB of extra loss on every link, {calibrated ? 'fitted to real receptions' : 'the default guess, not a measurement'}.</p>
    <div class="row">
      <button type="button" class="btn pri" disabled={!worth} onclick={correct}>{worth ? `Correct it: ${target.toFixed(1)} dB of extra loss` : 'Correct the model by what was measured'}</button>
      {#if calibrated}<button type="button" class="btn" onclick={undo}>Back to the default</button>{/if}
    </div>
    {#if res && !worth}<p class="note">{res.Matched < 10 ? 'Too few matched receptions to correct on.' : excess === 0 && res.MedianDB < 0 ? 'The model already adds no extra loss, so it cannot be made kinder this way: the gap is elsewhere, in the terrain, antennas or heights.' : 'Off by less than half a decibel: nothing worth correcting.'}</p>{/if}
  </li>
</ol>

<style>
  .steps{margin:0;padding-left:20px;display:flex;flex-direction:column;gap:12px;font-size:13px;list-style:decimal}
  .steps>li::marker{color:var(--dim);font-weight:600}
  .steps>li{display:flex;flex-direction:column;gap:6px}
  .row{display:flex;gap:6px;flex-wrap:wrap;align-items:center}
  .row input,.row select{background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:6px 10px;color:var(--ink);font-size:13px}
  .row input{flex:1;min-width:0}
  .note{margin:0;color:var(--dim)}
  .sum{margin:0}.big{font-weight:600}
  .why{margin:0;padding-left:16px;color:var(--dim)}
</style>
