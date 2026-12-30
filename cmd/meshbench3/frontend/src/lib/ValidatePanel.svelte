<script lang="ts">
  // The model held up against what the real network heard: fetch what was
  // received, see how far the predictions were off, and correct the model by
  // that much if it is worth it. The comparison runs by itself when the
  // fetch lands, so there are three things to press, not four.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { poll } from './parts.svelte';
  import HeardTable from './HeardTable.svelte';
  import Act from './Act.svelte';
  import LinkCheck from './LinkCheck.svelte';
  import Fix from './Fix.svelte';
  import Prop from './Prop.svelte';

  // Opened to watch the hourly pull, it starts at that part of the panel.
  let { feed: toHourly = false }: { feed?: boolean } = $props();

  type Res = { Matched: number; Unmatched: number; OffScenario: number; NoLink: number; Censored: number; MedianDB: number; IQRdB: number; Check?: any };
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
  let hourly = $state<Feed | null>(null);
  $effect(() => poll('study', 1500, v => {
    res = v?.residuals ?? null; excess = v?.excessDb ?? 0; calibrated = !!v?.calibrated; observed = v?.observed ?? 0; heard = v?.heard ?? [];
    job = (v?.jobs ?? []).find((j: Job) => j.id === 'validate');
    if (!url && v?.import?.URL) url = v.import.URL;
    hourly = v?.feed ?? null;
    queueMicrotask(toFeed);
  }));
  const busy = $derived(!!job && !job.finished);
  // The median says which way the model is wrong; the spread says how much
  // one number can fix. The correction is the extra loss plus the median, and
  // the extra loss cannot go below none, so a model already at none that is
  // too harsh cannot be made kinder this way. Under half a decibel is noise.
  const target = $derived(res ? Math.max(0, excess + res.MedianDB) : excess);
  const whyNot = $derived(!res ? '' : res.Matched < 10 ? 'Too few matched receptions to correct on.' : excess === 0 && res.MedianDB < 0 ? 'It already adds no extra loss, so the gap is elsewhere: the terrain, antennas or heights.' : 'Off by less than half a decibel: nothing worth correcting.');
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
  const hist = $derived((hourly?.History ?? []).slice(-8));
  const span = $derived(Math.max(1, ...hist.map(h => Math.abs(h.MedianDB))));
  let here = $state<HTMLElement>();
  // Only the inspector scrolls to it, scrollIntoView moving every ancestor,
  // and only once the first answer has laid out what stands above it.
  let scrolled = false;
  function toFeed() {
    if (scrolled || !toHourly || !here) return;
    scrolled = true;
    const box = here.closest('.body');
    if (box) requestAnimationFrame(() => { box.scrollTop += here!.getBoundingClientRect().top - box.getBoundingClientRect().top - 8; });
  }
  async function undo() { toast((await B.Do('validate.uncalibrate', {})).said); }
</script>

<form class="line" onsubmit={fetchHeard}>
  <input bind:value={url} placeholder="https://corescope.example.net" aria-label="CoreScope address" title="Every reception the real network reported, with its signal-to-noise, for the nodes loaded here." />
  <select bind:value={hours} aria-label="How far back" title="How far back to read."><option value="6">6 hours</option><option value="24">A day</option><option value="168">A week</option></select>
  <button type="submit" class="btn" data-verb="validate.fetch" title="Fetches what was heard and compares it with the model." disabled={busy}>{busy ? 'Fetching…' : 'Fetch'}</button>
</form>
{#if job?.failed}<Fix status="The last fetch failed" why="The status line along the bottom says why." />{/if}
{#if res}
  <table class="sum" aria-label="How the model compares">
    <tbody>
      <tr title="On the middle link, give or take {(res.IQRdB / 2).toFixed(1)} dB."><td><b>The model is</b></td><td><b>{Math.abs(res.MedianDB).toFixed(1)} dB {res.MedianDB > 0 ? 'too kind' : 'too harsh'}</b></td></tr>
      <tr title="Half the links are within this much of the middle one."><td>Give or take</td><td>{(res.IQRdB / 2).toFixed(1)} dB</td></tr>
      <tr title="Receptions between two nodes whose link is measured here."><td>Matched</td><td>{res.Matched}</td></tr>
      <tr title="Stronger or weaker than a radio can report, so left out of the fit."><td>Past what a radio reports</td><td>{res.Censored}</td></tr>
      <tr title="Heard by or from a node that is not loaded here."><td>Not loaded here</td><td>{res.OffScenario}</td></tr>
      <tr title="Between nodes whose link is not measured yet."><td>No link yet</td><td>{res.NoLink}</td></tr>
    </tbody>
  </table>
{:else}<p class="none" role="status">{observed ? `${observed} receptions fetched; comparing…` : 'Nothing fetched yet'}</p>{/if}
<Prop name="Extra loss" tip="Added to every link: {calibrated ? 'fitted to real receptions' : 'the default guess, not a measurement'}.">{excess.toFixed(1)} dB{calibrated ? ', fitted' : ', default'}</Prop>
<div class="btns">
  <Act icon="ok" word={worth ? `Correct to ${target.toFixed(1)} dB` : 'Correct'} pri tip={!res ? 'Fetch first: there is nothing to correct by yet.' : worth ? 'Sets the extra loss on every link to what was measured.' : whyNot} verb="validate.calibrate" disabled={!worth} onclick={correct} />
  {#if calibrated}<Act icon="undo" word="Default" tip="Back to the extra loss the model starts with." verb="validate.uncalibrate" onclick={undo} />{/if}
</div>
{#if res && !worth}<p class="n" role="status">{whyNot}</p>{/if}
{#if res?.Check}<LinkCheck check={res.Check} {excess} />{/if}

<section class="feed" bind:this={here}>
  <div class="head"><b>Every hour</b>
    <div class="seg" role="group" aria-label="Pull every hour"><button type="button" aria-pressed={!hourly?.Following} onclick={() => follow(false)}>Off</button><button type="button" aria-pressed={!!hourly?.Following} disabled={!url.trim()} onclick={() => follow(true)}>On</button></div></div>
  <p class="tell">{hourly?.Following ? `Pulls the last hour from ${hourly.URL.replace(/^https?:\/\//, '')} and compares again.` : url.trim() ? 'Pulls the last hour now and every hour after it, and compares each time, while MeshBench is open.' : 'Needs the deployment\'s address above.'}</p>
  {#if hourly && (!zero(hourly.Last) || !zero(hourly.Next))}<p class="n">{!zero(hourly.Last) ? `Last pulled ${hm(hourly.Last)}` : 'Pulling now'}{hist.length ? ` · ${hist[hist.length - 1].Matched} matched` : ''}{hourly.Following && !zero(hourly.Next) ? ` · next at ${hm(hourly.Next)}` : ''}</p>{/if}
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
    <p class="n tell">Left of the line the model was too harsh, right of it too kind. Steady bars are worth a correction; ones that jump about are not yet.</p>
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
  .line{display:flex;gap:6px}.line input{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:var(--round)}.line select{background:var(--sunk);border:1px solid var(--line);border-radius:var(--round)}
  .sum{width:100%;border-collapse:collapse;font-size:13px}.sum td{padding:4px 0;border-bottom:1px solid var(--line);color:var(--dim)}.sum td:last-child{text-align:right;font:12.5px var(--mono);color:var(--ink)}.sum b{font-weight:600;color:var(--ink)}
  .none{margin:0;padding:14px 0;text-align:center;color:var(--faint);border:1px dashed var(--line2);border-radius:var(--round)}
</style>
