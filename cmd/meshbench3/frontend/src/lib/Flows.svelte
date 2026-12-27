<script lang="ts">
  import { place } from './placenode.svelte';
  import { goTo } from './goto.svelte';
  import { comparable } from './fwwords';
  import LinkPanel from './LinkPanel.svelte';
  // The guided goals. Every verdict here is read back from the session after
  // the verbs ran; nothing is written in advance.
  import { D, S, openForm, home, band, weakestLink, toast, ensureReady } from './store.svelte';
  import GetHills from './GetHills.svelte';
  import CountBuildings from './CountBuildings.svelte';
  import { B } from './api';
  import { F } from './files.svelte';
  import { db } from './decibels';

  const KITS = [
    { name: 'Small', what: 'Heltec V3, 3 m pole, 22 dBm', board: 'Heltec_v3', h: 3, tx: 22 },
    { name: 'Typical', what: 'RAK4631, 6 m pole, 22 dBm', board: 'RAK4631', h: 6, tx: 22 },
    { name: 'Big', what: 'RAK4631, 12 m mast, 30 dBm', board: 'RAK4631', h: 12, tx: 30 },
  ];
  const SITE = 'New site';
  let goal = $derived(D.goals.find(g => g.id === S.flow));
  let busy = $state(false);
  let err = $state('');

  async function call(verb: string, p: Record<string, string> = {}) {
    const r = await B.Do(verb, p);
    if (!r.ok) err = r.said;
    return r;
  }

  // ---- site ----
  const site = $derived(D.nodes.findIndex(n => n.name === SITE));
  const siteLinks = $derived(site < 0 ? [] : D.links.filter(l => (l[0] === site || l[1] === site) && l[3] > 0));
  async function placeSite() {
    if (!S.ghost) return;
    busy = true; err = '';
    if (site >= 0) await call('nodes.delete', { node: SITE });
    const k = KITS[S.kit];
    const r = await call('nodes.place', { name: SITE, lat: String(S.ghost[0]), lon: String(S.ghost[1]), board: k.board, height_m: String(k.h), tx_dbm: String(k.tx) });
    busy = false;
    if (r.ok) S.step = 2;
  }

  // ---- message ----
  const comps = $derived(D.nodes.filter(n => (n.kind === 'companion' || n.kind === 'room-server') && n.version).map(n => n.name));
  let from = $state(''), to = $state(''), text = $state('Testing, can anyone hear this?');
  $effect(() => { if (!from && comps.length) { from = comps[0]; to = comps[1] ?? comps[0]; } });
  let sentAt = $state(0);
  // Past this much simulated time a flood has finished, however many relays:
  // still nothing means it is not coming.
  const waited = $derived(((D.view?.now ?? 0) - sentAt) / 1000);
  // follow opens the packet itself: who heard it, who missed it, and why.
  async function follow() {
    const sent = [...(D.view?.sends ?? [])].filter(s => s.from === from && s.at >= sentAt && s.packet);
    if (!sent.length) return toast(`${from} never transmitted it: its firmware is still waiting to send, or did not take the message.`);
    await call('packet.open', { id: String(sent[0].packet) });
    S.sel = { kind: 'none' }; goTo('explain', 'packet'); S.dock = 'Packet';
  }
  const arrived = $derived((D.comps.find(c => c.node === to)?.msgs ?? []).filter(m => !m.mine && m.text.includes(text.slice(0, 40))));
  // up has the run playing and the named nodes' firmware up. Playing even
  // when the firmware already is: a paused run carries nothing, and a message
  // sent into one waits at "0.0 s since sending" for as long as anybody looks.
  let down = $state<string[]>([]);
  // sweeping is an experiment standing in the way of a message.
  let sweeping = $state(false);
  async function stopSweep() {
    busy = true;
    await call('experiment.stop');
    for (let i = 0; i < 120 && D.view?.jobs?.length; i++) await new Promise(r => setTimeout(r, 500));
    sweeping = false;
    await send();
  }
  // again starts the ones that did not come up, and carries on once they have.
  async function again() {
    busy = true; err = '';
    for (const n of down) { await call('node.stop', { node: n }); await call('node.start', { node: n }); }
    down = []; busy = false;
    await send();
  }
  async function up(names: string[]) {
    down = []; sweeping = false;
    if (((await B.Ask('experiment.state', {})).value as any)?.running) { sweeping = true; err = 'An experiment is running, and it has the network until it finishes.'; return false; }
    const running = () => names.every(x => D.nodes.find(n => n.name === x)?.state === 'running');
    if (!S.playing) { if (!(await ensureReady(B))) return false; await call('sim.play'); }
    if (running()) return true;
    for (let i = 0; i < 180 && !running(); i++) await new Promise(r => setTimeout(r, 500));
    if (!running()) { down = names.filter(x => D.nodes.find(n => n.name === x)?.state !== 'running'); err = `${down.join(' and ')} did not start within 90 seconds.`; }
    return running();
  }
  async function send() {
    busy = true; err = '';
    if (!(await up([from, to]))) { busy = false; return; }
    for (const n of [from, to]) if (!D.comps.find(c => c.node === n)?.connected) { const r = await call('companion.connect', { node: n }); if (!r.ok) { busy = false; return; } }
    const ready = () => [from, to].every(n => D.comps.find(c => c.node === n)?.ready);
    for (let i = 0; i < 60 && !ready(); i++) { if (i % 10 === 0) for (const n of [from, to]) await B.Do('companion.refresh', { node: n }); await new Promise(r => setTimeout(r, 500)); }
    if (!ready()) { err = 'The companions did not answer within 30 seconds.'; busy = false; return; }
    err = '';
    const r = await call('companion.send', { node: from, text });
    busy = false;
    if (r.ok) { sentAt = D.view?.now ?? 0; S.step = 2; }
  }

  // ---- link ----
  const link = $derived(S.sel.kind === 'link' ? D.links[S.sel.i] : undefined);
  async function why() {
    if (!link) return;
    await call('link.pair', { a: D.nodes[link[0]].name, b: D.nodes[link[1]].name });
    S.step = 1;
  }
  // ---- compare ----
  let builds = $state<{ value: string; label: string }[]>([]);
  let bA = $state(''), bB = $state('');
  $effect(() => {
    // Every native repeater build on disk, which is what a compare's cells run.
    if (S.flow === 'compare' && !builds.length) B.Ask('firmware.library', {}).then(r => {
      builds = comparable((r.value as any)?.builds ?? []).map(v => ({ value: v, label: v }));
      bA = builds[0]?.value ?? ''; bB = builds[1]?.value ?? bA;
    });
  });
  async function startCompare() {
    busy = true; err = '';
    const sender = comps[0] ?? D.nodes[0]?.name;
    const arms = JSON.stringify([{ label: bA, repeater_version: bA }, { label: bB, repeater_version: bB }]);
    const r = await call('experiment.define', { arms, seeds: '1, 2, 3', senders: sender, run_for_ms: '90000', send_at_ms: '30000' });
    if (r.ok) { const s = await call('experiment.start'); if (s.ok) S.step = 2; }
    busy = false;
  }
  const pct = (x: any) => (typeof x === 'number' ? (x <= 1 ? x * 100 : x).toFixed(1) + '%' : '-');

  // How long is left, which the session works out from the runs it has done.
  let left = $state<number | null>(null);
  const mins = (s: number) => (s < 90 ? `${Math.max(1, Math.round(s))} seconds` : `${Math.round(s / 60)} minutes`);
  $effect(() => {
    if (S.flow !== 'compare' || S.step !== 2) return;
    const t = setInterval(async () => { left = ((await B.Ask('experiment.state', {})).value as any)?.left_s ?? null; }, 2000);
    return () => clearInterval(t);
  });

  function next() {
    err = '';
    if (S.flow === 'site' && S.step === 1) return placeSite();
    if (S.flow === 'msg' && S.step === 1) return send();
    if (S.flow === 'link' && S.step === 0) return why();
    if (S.flow === 'compare' && S.step === 1) return startCompare();
    S.step++;
  }
  // A step that does something is pressed by its name; the rest only move on.
  const DOES: Record<string, string> = { site: 'Place it', msg: 'Send', compare: 'Run both' };
  const go = $derived(S.step === 1 ? DOES[S.flow] ?? 'Next' : 'Next');
</script>

{#if goal}
  <header><small>Step {S.step + 1} of {goal.steps.length}</small><h3>{goal.title}</h3></header>
  <div class="pad">
    <ol class="steps">{#each goal.steps as s, i}<li class:done={i < S.step} class:on={i === S.step}>{s}</li>{/each}</ol>
    {#if S.flow === 'site'}
      {#if S.step === 0}
        <div class="ask">{S.ghost ? `Placed at ${S.ghost[0].toFixed(4)}, ${S.ghost[1].toFixed(4)}. Click again to move it.` : 'Click anywhere on the map.'}</div>
      {:else if S.step === 1}
        <div class="kits">{#each KITS as k, i}<button type="button" class="kit" aria-pressed={S.kit === i} onclick={() => (S.kit = i)}><b>{k.name}</b><span>{k.what}</span></button>{/each}</div>
        <button type="button" class="lnk" onclick={() => openForm('nodes.place')}>Something else: any board, height and power</button>
      {:else if S.step === 2}
        {#if site < 0}<p class="note">Placing…</p>
        {:else}
          <div class="verdict" class:bad={!siteLinks.length}><b>{siteLinks.length ? `It hears ${siteLinks.length} ${siteLinks.length === 1 ? 'node' : 'nodes'}` : 'It hears nobody from here'}</b>
            {siteLinks.filter(l => l[3] > 10).length} strongly, {siteLinks.filter(l => l[3] <= 10).length} with little to spare. Both directions have to close for a link to count.{#if D.view?.ground !== 'terrain'} <b class="bare">{D.view?.ground === 'partial' ? 'Some of the hills are not here yet, so parts of this may do worse.' : 'Worked out over flat ground: hills are not here yet, so this is the most it could be.'}</b>{/if}</div>
          <GetHills />
          <CountBuildings />
          {#if D.view?.ground === 'bare-earth'}<button type="button" class="btn" onclick={() => call('terrain.allow', { on: 'true' })}>Use the real hills</button>{/if}
          <button type="button" class="btn" onclick={() => call('coverage.compute', { node: SITE })}>Show the ground it covers</button>
          <button type="button" class="lnk" onclick={() => { S.sel = { kind: 'node', i: site }; S.flow = ''; }}>Open it as a node</button>
        {/if}
      {:else}
        <div class="btns"><button type="button" class="btn pri" onclick={home}>Keep it</button><button type="button" class="btn" onclick={async () => { await call('nodes.delete', { node: SITE }); S.ghost = null; S.step = 0; }}>Remove it and try another spot</button></div>
      {/if}
    {:else if S.flow === 'msg'}
      {#if !comps.length}<p class="note">This network has no companions, and a message needs one to be sent from and one to arrive at.</p><button type="button" class="btn" onclick={() => place('companion')}>Add a companion</button>
      {:else if S.step === 0}
        <label class="fld">From<select bind:value={from}>{#each comps as c}<option>{c}</option>{/each}</select></label>
        <label class="fld">Watch it arrive at<select bind:value={to}>{#each comps as c}<option>{c}</option>{/each}</select></label>
      {:else if S.step === 1}
        <label class="fld">Message, on the public channel<input bind:value={text} /></label>
        <p class="note">This brings the firmware up and plays the clock if it is not already running.</p>
      {:else}
        {#if arrived.length}
          <div class="verdict"><b>Arrived at {to}{arrived[0].hops > 0 ? ` over ${arrived[0].hops} ${arrived[0].hops === 1 ? 'hop' : 'hops'}` : ''}.</b> {arrived[0].snr ? `Received at ${arrived[0].snr} dB SNR.` : 'The node reports no hop count or SNR for channel messages.'} The relays it crossed lit up on the map.</div>
        {:else if waited > 60}
          <div class="verdict bad"><b>It did not reach {to}.</b> A minute has passed since it was sent, and a flood is over in a few seconds. Every relay it did reach is on the map.</div>
          <button type="button" class="btn pri" onclick={follow}>Show where it stopped</button>
        {:else}
          <div class="verdict bad"><b>Not at {to} yet.</b> Watch the map: each relay lights the link it crossed. Simulated time since sending: {waited.toFixed(1)} s.</div>
        {/if}
        <button type="button" class="btn" onclick={send}>Send it again</button>
      {/if}
    {:else if S.flow === 'link'}
      {#if !link}<div class="ask">Click a line on the map. Two nodes that cannot hear each other have no line: pick them here instead.</div>
        <LinkPanel />
      {:else if S.step === 0}
        <div class="ask">The link between <b>{D.nodes[link[0]].name}</b> and <b>{D.nodes[link[1]].name}</b>{S.sel.kind === 'link' && S.sel.i === weakestLink() ? ', the weakest one that still works' : ''}. Click another line to change.</div>
        <details class="other"><summary>Two nodes with no line between them</summary><LinkPanel /></details>
      {:else}
        <div class="verdict" class:bad={link[3] < 3}><b>{link[3] > 10 ? 'They hear each other well both ways.' : link[3] > 0 ? 'They only just hear each other.' : 'At least one direction does not close.'}</b>
          {D.nodes[link[1]].name} hears {D.nodes[link[0]].name} with {link[4]} dB to spare; the other way it is {link[5]} dB. {band(link[3])}.</div>
        {#each D.view?.budgets ?? [] as bd, i}<details open={i === 0}><summary>{bd.From ?? 'One way'} to {bd.To ?? 'the other'}</summary><dl class="kv">{#each bd.Terms ?? [] as t}<dt>{t.Name}</dt><dd>{t.DB > 0 ? '+' : ''}{db(t.DB)} dB</dd>{/each}<dt><b>To spare</b></dt><dd><b>{db(bd.MarginDB)} dB</b></dd></dl></details>{/each}
        <button type="button" class="lnk" onclick={() => { goTo('explain', 'linkb'); }}>Open the link tools</button>
      {/if}
    {:else if S.flow === 'compare'}
      {#if S.step === 0}
        <label class="fld">Build A<select bind:value={bA}>{#each builds as b}<option value={b.value}>{b.label}</option>{/each}</select></label>
        <label class="fld">Build B<select bind:value={bB}>{#each builds as b}<option value={b.value}>{b.label}</option>{/each}</select></label>
        {#if !builds.length}<p class="note">No repeater builds in your library yet.</p><button type="button" class="btn" onclick={() => Object.assign(F, { look: true, system: 'firmware' })}>Get two builds</button>{:else if builds.length < 2}<p class="note">You have one repeater build. A comparison needs a second.</p><button type="button" class="btn" onclick={() => Object.assign(F, { look: true, system: 'firmware' })}>Get another release</button>{:else if bA === bB}<p class="note">Pick two different builds: one build against itself has no difference to find.</p>{/if}
      {:else if S.step === 1}
        <div class="ask">One flood from {comps[0] ?? 'the first node'}, 90 seconds a run, three seeds each. Each run is its own engine, so nothing else on the map changes.</div>
      {:else}
        {@const ex = D.view?.exp}
        {#if ex?.arms?.length}
          <table class="t"><thead><tr><th></th><th>Runs</th><th>Delivered</th><th>Sent</th><th>Airtime</th></tr></thead>
            <tbody>{#each ex.arms as a}<tr><td>{a.Arm}</td><td>{a.Runs}{a.Failed ? ` (${a.Failed} failed)` : ''}</td><td>{pct(a.Delivered)}</td><td>{a.TX?.toFixed?.(0) ?? '-'}</td><td>{a.AirtimeMs ? (a.AirtimeMs / 1000).toFixed(1) + ' s' : '-'}</td></tr>{/each}</tbody></table>
        {:else}<p class="note">Running: {ex?.cells ?? 0} of 6 runs finished{left != null ? `, about ${mins(left)} left` : '. How long it will take shows once the first is done'}.</p>{/if}
        {#if ex?.verdict}<div class="verdict"><b>{ex.verdict}</b></div>{:else if ex?.warning}<p class="note">{ex.warning}</p>{/if}
        <button type="button" class="lnk" onclick={() => { goTo('compare', 'exp'); }}>Open the full results</button>
      {/if}
    {/if}
    {#if err}<p class="err">{err}</p>{/if}
    {#if err && sweeping}<div class="btns"><button type="button" class="btn pri" disabled={busy} onclick={stopSweep}>Stop the experiment</button></div>{/if}
    {#if err && down.length}<div class="btns"><button type="button" class="btn pri" disabled={busy} onclick={again}>Start {down.length > 1 ? 'them' : 'it'} again</button><button type="button" class="btn" onclick={() => { S.flow = ''; S.home = false; S.guided = false; S.sel = { kind: 'node', i: D.nodes.findIndex(n => n.name === down[0]) }; S.ntab = 'Overview'; }}>Show me why</button></div>{/if}
    <div class="btns nav">
      {#if S.step > 0}<button type="button" class="btn" onclick={() => S.step--}>Back</button>{/if}
      {#if S.step < goal.steps.length - 1}
        <button type="button" class="btn pri" disabled={busy || (S.flow === 'site' && S.step === 0 && !S.ghost) || (S.flow === 'link' && !link) || (S.flow === 'msg' && !comps.length) || (S.flow === 'compare' && S.step === 0 && (!bA || bA === bB))} onclick={next}>{busy ? (S.flow === 'msg' ? 'Starting the firmware…' : 'Working…') : go}</button>
      {:else}<button type="button" class="btn pri" onclick={home}>Done</button>{/if}
      <button type="button" class="btn ghost" onclick={home}>Start over</button>
    </div>
  </div>
{/if}

<style>
  header{padding:14px 16px 10px;border-bottom:1px solid var(--line)}
  header small{color:var(--faint);font-size:12.5px}
  header h3{font-size:19px;margin:2px 0 6px}
  .pad{padding:14px 16px;display:flex;flex-direction:column;gap:12px}
  .steps{margin:0;padding:0;list-style:none;counter-reset:s}
  .steps li{display:grid;grid-template-columns:26px 1fr;gap:10px;padding:8px 0;border-bottom:1px solid var(--line);color:var(--dim);font-size:min(13.5px,var(--ctl));counter-increment:s}
  .steps li::before{content:counter(s);width:24px;height:24px;border-radius:50%;border:1px solid var(--line);display:grid;place-items:center;font-size:12px}
  .steps li.on{color:var(--ink)}.steps li.on::before{background:var(--ink);color:var(--bg);border-color:var(--ink)}
  .steps li.done::before{content:"✓";color:var(--pass)}
  .ask{background:var(--sunk);border:1px dashed var(--line2);border-radius:min(10px,var(--round));padding:10px 12px}
  .kits{display:grid;gap:6px}
  .kit{display:flex;flex-direction:column;text-align:left;border:1px solid var(--line);background:var(--s2);border-radius:min(10px,var(--round));padding:10px 12px}
  .kit[aria-pressed=true]{border-color:var(--crest);background:var(--s3)}
  .kit b{font-weight:600}.kit span{color:var(--dim);font-size:12.5px}
  .verdict{border-radius:min(10px,var(--round));padding:12px 14px;font-size:min(14px,var(--ctl));line-height:1.5;background:var(--s2);border:1px solid var(--line);border-left:4px solid var(--pass)}
  .verdict.bad{border-left-color:var(--warn)}.verdict b{display:block}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;text-align:left}
  .fld{display:flex;flex-direction:column;gap:4px;color:var(--dim);font-size:13px}
  .fld input,.fld select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:8px 10px;font-size:min(14px,var(--ctl));min-height:min(38px,var(--row));color:var(--ink)}
  .kv{display:grid;grid-template-columns:auto 1fr;gap:4px 14px;font-size:12.5px;margin:6px 0 0}
  .kv dt{color:var(--dim)}.kv dd{margin:0;text-align:right;font-family:var(--mono);font-size:12px}
  .t{width:100%;border-collapse:collapse;font-size:13px}.t th{color:var(--dim);font-weight:500;text-align:right}.t td{text-align:right;padding:4px 0;border-top:1px solid var(--line);font-family:var(--mono);font-size:12px}.t td:first-child,.t th:first-child{text-align:left}
  .err{margin:0;color:var(--warn);font-size:13px}
  .bare{color:var(--warn);font-weight:500}
  details summary{cursor:pointer;color:var(--crest)}
</style>
