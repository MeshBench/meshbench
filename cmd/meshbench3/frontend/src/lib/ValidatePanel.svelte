<script lang="ts">
  // The model held up against what the real network heard: fetch what was
  // received, see how far the predictions were off, and correct the model by
  // that much if it is worth it. The comparison runs by itself when the
  // fetch lands, so there are three things to press, not four.
  import { B } from './api';
  import { S, toast } from './store.svelte';
  import { poll } from './parts.svelte';
  import HeardTable from './HeardTable.svelte';

  type Res = { Matched: number; Unmatched: number; OffScenario: number; NoLink: number; Censored: number; MedianDB: number; IQRdB: number };
  type Job = { id: string; done: number; total: number; finished: boolean; failed: boolean };
  let url = $state('');
  let hours = $state('24');
  let res = $state<Res | null>(null);
  let excess = $state(0);
  let calibrated = $state(false);
  let observed = $state(0);
  let heard = $state<any[]>([]);
  let job = $state<Job | undefined>();
  type Feed = { URL: string; Following: boolean; Last: string; Next: string; History: { At: string; Matched: number; MedianDB: number }[] | null };
  let feed = $state<Feed | null>(null);
  $effect(() => poll('study', 1500, v => {
    res = v?.residuals ?? null; excess = v?.excessDb ?? 0; calibrated = !!v?.calibrated; observed = v?.observed ?? 0; heard = v?.heard ?? [];
    job = (v?.jobs ?? []).find((j: Job) => j.id === 'validate');
    if (!url && v?.import?.URL) url = v.import.URL;
    feed = v?.feed ?? null;
    queueMicrotask(toFeed);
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
  // Following pulls the last hour now and every hour after, comparing each.
  async function follow(on: boolean) {
    const r = on ? await B.Do('feed.pull', { url: url.trim() }) : await B.Do('feed.stop', {});
    if (!r.ok) toast(r.said);
  }
  const zero = (t?: string) => !t || t.startsWith('0001');
  const hm = (t: string) => new Date(t).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  const hist = $derived((feed?.History ?? []).slice(-8));
  const span = $derived(Math.max(1, ...hist.map(h => Math.abs(h.MedianDB))));
  let here = $state<HTMLElement>();
  // Only the inspector scrolls to it, scrollIntoView moving every ancestor,
  // and only once the first answer has laid out what stands above it.
  let scrolled = false;
  function toFeed() {
    if (scrolled || S.item !== 'feed' || !here) return;
    scrolled = true;
    const box = here.closest('aside');
    if (box) requestAnimationFrame(() => { box.scrollTop += here!.getBoundingClientRect().top - box.getBoundingClientRect().top - 8; });
  }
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

<section class="feed" bind:this={here}>
  <div class="head"><b>Keep it up to date</b>
    <div class="seg" role="group" aria-label="Keep it up to date"><button type="button" aria-pressed={!feed?.Following} onclick={() => follow(false)}>Off</button><button type="button" aria-pressed={!!feed?.Following} disabled={!url.trim()} onclick={() => follow(true)}>Every hour</button></div></div>
  <p class="note">{feed?.Following ? `Pulls the last hour from ${feed.URL.replace(/^https?:\/\//, '')} and compares again.` : url.trim() ? 'Pulls the last hour now and every hour after it, and compares each time, while MeshBench is open.' : 'Needs the deployment\'s address above.'}</p>
  {#if feed && (!zero(feed.Last) || !zero(feed.Next))}<p class="n">{!zero(feed.Last) ? `Last pulled ${hm(feed.Last)}` : 'Pulling now'}{hist.length ? ` · ${hist[hist.length - 1].Matched} matched` : ''}{feed.Following && !zero(feed.Next) ? ` · next at ${hm(feed.Next)}` : ''}</p>{/if}
  {#if hist.length}
    <div class="hist" role="table" aria-label="How far off the model was, each pull">
      {#each hist as h}
        <div class="hr" role="row" title="{h.Matched} matched">
          <span class="n" role="cell">{hm(h.At)}</span>
          <span class="axis" role="cell"><i class:kind={h.MedianDB > 0} style:width="{(50 * Math.abs(h.MedianDB)) / span}%"></i></span>
          <span class="v" role="cell">{Math.abs(h.MedianDB).toFixed(1)} dB {h.MedianDB > 0 ? 'too kind' : 'too harsh'}</span>
        </div>
      {/each}
    </div>
    <p class="n">Left of the line the model was too harsh, right of it too kind. Steady bars are worth a correction; ones that jump about are not yet.</p>
  {/if}
  <HeardTable rows={heard} total={observed} />
</section>

<style>
  .feed{margin-top:16px;border-top:1px solid var(--line);padding-top:12px;display:grid;gap:6px;font-size:13px;scroll-margin-top:8px}
  .head{display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap}.head b{font-weight:600}
  .seg{display:flex;background:var(--sunk);border:1px solid var(--line);border-radius:min(9px,var(--round));padding:3px;gap:2px}
  .seg button{border:0;background:none;padding:4px 10px;border-radius:min(6px,var(--round));color:var(--dim);font-size:12.5px}
  .seg button[aria-pressed=true]{background:var(--s3);color:var(--ink)}.seg button:disabled{opacity:.45}
  .n{color:var(--faint);font-size:12.5px;margin:0}
  .hist{display:grid;gap:3px}
  .hr{display:grid;grid-template-columns:3.2em minmax(0,1fr) 8.5em;gap:8px;align-items:center}
  .axis{position:relative;height:10px;background:linear-gradient(var(--line2),var(--line2)) 50% 0/1px 100% no-repeat}
  .axis i{position:absolute;top:1px;height:8px;right:50%;background:var(--relay);border-radius:3px 0 0 3px}
  .axis i.kind{right:auto;left:50%;background:var(--sig);border-radius:0 3px 3px 0}
  .v{font-variant-numeric:tabular-nums;color:var(--dim);font-size:12px;text-align:right}
  .steps{margin:0;padding-left:20px;display:flex;flex-direction:column;gap:12px;font-size:13px;list-style:decimal}
  .steps>li::marker{color:var(--dim);font-weight:600}
  .steps>li{display:flex;flex-direction:column;gap:6px}
  .row{display:flex;gap:6px;flex-wrap:wrap;align-items:center}
  .row input,.row select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 10px;color:var(--ink);font-size:13px}
  .row input{flex:1;min-width:0}
  .note{margin:0;color:var(--dim)}
  .sum{margin:0}.big{font-weight:600}
  .why{margin:0;padding-left:16px;color:var(--dim)}
</style>
