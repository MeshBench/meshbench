<script lang="ts">
  // Bringing a real network in from CoreScope, in the order somebody would do
  // it: where it is, how much of it, what it would bring, then bring it. The
  // regions come last because they are read from the network's own traffic,
  // which only means something once its nodes are the ones loaded.
  import { B } from './api';
  import { S, toast } from './store.svelte';
  import { poll } from './parts.svelte';

  type Imp = { URL: string; Records: number; Nodes: number; SkippedNoPosition: number; SkippedOutside: number; Uncertain: number };
  type Job = { id: string; what: string; done: number; total: number; finished: boolean; failed: boolean };
  let url = $state('');
  let imp = $state<Imp | null>(null);
  let jobs = $state<Job[]>([]);
  let fetching = $state(false);
  let strategy = $state('replace-all');
  let hours = $state('168');
  let committed = $state(false);
  $effect(() => poll('study', 1500, v => { imp = v?.import ?? null; jobs = v?.jobs ?? []; if (!url && imp?.URL) url = imp.URL; }));
  const infer = $derived(jobs.find(j => j.id === 'infer'));

  async function preview(e: Event) {
    e.preventDefault();
    if (!url.trim()) return;
    fetching = true; committed = false;
    const r = await B.Do('import.fetch', { url: url.trim() });
    fetching = false;
    if (!r.ok) toast(r.said);
  }
  async function commit() {
    const r = await B.Do('import.commit', { strategy });
    toast(r.said); committed = r.ok;
  }
  async function readRegions() { toast((await B.Do('infer.run', { hours })).said); }
  async function applyRegions() { toast((await B.Do('infer.apply', {})).said); }
</script>

<ol class="steps">
  <li>
    <b>Where the network is</b>
    <form class="row" onsubmit={preview}>
      <input bind:value={url} placeholder="https://corescope.example.net" aria-label="The CoreScope deployment's address" />
      <button type="submit" class="btn" disabled={fetching || !url.trim()}>{fetching ? 'Reading…' : 'Look'}</button>
    </form>
    <p class="note">The address of a CoreScope site, as you would open it in a browser. Reading it changes nothing here.</p>
  </li>
  <li>
    <b>How much of it</b>
    <p class="note">Only the nodes inside the study area are kept, with its margin around them. <button type="button" class="lnk" onclick={() => (S.item = 'area')}>Set the study area</button> first to keep less than all of it.</p>
  </li>
  <li>
    <b>What it would bring</b>
    {#if imp}
      <p class="sum"><span class="big">{imp.Nodes}</span> of {imp.Records} nodes, from {imp.URL}</p>
      <ul class="why">
        {#if imp.SkippedNoPosition}<li>{imp.SkippedNoPosition} left out: no position given</li>{/if}
        {#if imp.SkippedOutside}<li>{imp.SkippedOutside} left out: outside the study area</li>{/if}
        {#if imp.Uncertain}<li>{imp.Uncertain} with a rough position, which their results will say</li>{/if}
      </ul>
    {:else}<p class="note">Look at a network first.</p>{/if}
  </li>
  <li>
    <b>Bring them in</b>
    <div class="row">
      <label><input type="radio" bind:group={strategy} value="replace-all" /> In place of what is here</label>
      <label><input type="radio" bind:group={strategy} value="add" /> Beside it</label>
    </div>
    <button type="button" class="btn pri" disabled={!imp?.Nodes} onclick={commit}>Bring {imp?.Nodes ?? 0} nodes in</button>
    {#if committed}<p class="note">Links between them are being measured over the real ground; that takes a while for a big network.</p>{/if}
  </li>
  <li>
    <b>Their regions, from real traffic</b>
    <div class="row">
      <select bind:value={hours} aria-label="How much traffic to read"><option value="24">the last day</option><option value="168">the last week</option><option value="720">the last 30 days</option></select>
      <button type="button" class="btn" disabled={!imp || (infer && !infer.finished)} onclick={readRegions}>{infer && !infer.finished ? 'Reading traffic…' : 'Read regions'}</button>
      <button type="button" class="btn" disabled={!infer?.finished || infer.failed} onclick={applyRegions}>Apply them</button>
    </div>
    <p class="note">Which regions each node forwards, as seen in what it actually relayed. Applying sets each node's default scope too.</p>
  </li>
</ol>

<style>
  .steps{margin:0;padding-left:20px;display:flex;flex-direction:column;gap:12px;font-size:13px;list-style:decimal}
  .steps>li::marker{color:var(--dim);font-weight:600}
  .steps>li{display:flex;flex-direction:column;gap:6px}
  .row{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
  .row input:not([type=radio]),.row select{flex:1;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 10px;color:var(--ink);font-size:13px}
  .note{margin:0;color:var(--dim)}
  .sum{margin:0}.big{font-size:20px;font-weight:600}
  .why{margin:0;padding-left:16px;color:var(--dim)}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;font-size:inherit}
</style>
