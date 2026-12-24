<script lang="ts">
  // The Field's bottom dock: what the run has done, from the session's own
  // event log. Nothing here is drawn from anything but that log.
  import { D, S, run, toast } from './store.svelte';
  import { B } from './api';
  import NodesTable from './NodesTable.svelte';
  import Scoreboard from './Scoreboard.svelte';
  import TestResults from './TestResults.svelte';
  import DockTools from './DockTools.svelte';

  // Alone, the tabs fill a window of their own.
  let { alone = false }: { alone?: boolean } = $props();
  const TABS = ['Timeline', 'Events', 'Packet', 'Log', 'Nodes', 'Scoreboard', 'Checks'];
  // A reception that failed, whichever spelling it arrives in: the event log
  // says half-duplex, the run's counts HalfDuplex.
  const MISSES = new Set(['halfduplex', 'interference', 'collision', 'receiverbusy', 'floor', 'unclassified']);
  const missed = (c: string) => MISSES.has((c ?? '').toLowerCase().replace(/-/g, ''));
  const words = (c: string) => c.replace(/([a-z])([A-Z])/g, (_, a, b) => `${a} ${b.toLowerCase()}`);
  const evs = $derived(D.events ?? []);
  // Bars are every transmission in the session's tail; receptions come only
  // with the last couple of hundred events, so their ticks cover the recent
  // end and the note says from when.
  const sends = $derived(D.view?.sends ?? []);
  const starts = $derived([sends[0]?.at, evs[0]?.at].filter((x): x is number => x != null));
  const t0 = $derived(starts.length ? Math.min(...starts) : 0);
  const t1 = $derived(Math.max(sends[sends.length - 1]?.at ?? 0, evs[evs.length - 1]?.at ?? 0, t0 + 1));
  // The busiest nodes in the window get a lane; a lane per node would be
  // fifty-eight rows of mostly nothing.
  const lanes = $derived.by(() => {
    const c: Record<string, number> = {};
    for (const e of sends) if (e.from) c[e.from] = (c[e.from] ?? 0) + 1;
    return Object.entries(c).sort((a, b) => b[1] - a[1]).slice(0, 8).map(x => x[0]);
  });
  const x = (at: number) => (((at - t0) / (t1 - t0)) * 100).toFixed(2) + '%';
  const fmt = (ms: number) => { const s = ms / 1000; return `${String(Math.floor(s / 60)).padStart(2, '0')}:${(s % 60).toFixed(2).padStart(5, '0')}`; };
  const pk = $derived(D.view?.packet);
  function open(id: number) { if (id) { run('packet.open', { id: String(id) }); S.dock = 'Packet'; } }
  // Events can be held still to read while the run goes on, and searched by
  // node, outcome or detail; held, the list says how many have come since.
  let q = $state('');
  let held = $state<typeof evs | null>(null);
  let heldTotal = 0;
  const shownEvs = $derived.by(() => {
    const t = q.trim().toLowerCase(), src = held ?? evs;
    const list = t ? src.filter(e => `${e.from} ${e.to ?? ''} ${e.class} ${e.detail ?? ''}`.toLowerCase().includes(t)) : src;
    return [...list].reverse().slice(0, 150);
  });
  const since = $derived(held ? Math.max(0, (D.view?.eventTotal ?? evs.length) - heldTotal) : 0);
  function hold() { if (held) { held = null; return; } held = [...evs]; heldTotal = D.view?.eventTotal ?? evs.length; }
  async function logFolder() {
    const r = await B.Do('log.path', {}), p = (r.value as any)?.path;
    toast(p ? (await B.ShowFolder(p)).said : r.said);
  }
  const counts = $derived(Object.entries(D.view?.counts ?? {}).filter(([, n]) => n));
</script>

<section class="dock" class:alone>
  <div class="dtabs">
    {#each TABS as t}<button type="button" aria-pressed={S.dock === t} onclick={() => (S.dock = t)}>{t}</button>{/each}
    <span class="cnts">{#each counts as [k, n]}<span class="cnt" class:bad={missed(k)}>{words(k)} {n}</span>{/each}</span>
    <DockTools />
    {#if !alone}<button type="button" class="pop" title="Open {S.dock} in a window of its own" aria-label="Open {S.dock} in its own window" onclick={async () => toast((await B.OpenDock(S.dock)).said)}>⧉</button>{/if}
  </div>
  <div class="dbody">
    {#if S.dock === 'Timeline'}
      {#if !evs.length && !sends.length}<p class="note">{S.playing ? 'Playing, and nobody has transmitted yet.' : 'Nothing has happened yet. Press Play.'}</p>{/if}
      {#each lanes as name}
        <div class="lane"><span title={name}>{name}</span><div>
          {#each [...sends.filter(e => e.from === name), ...evs.filter(e => e.to === name && e.class !== 'sent')] as e}
            {#if e.class === 'sent' && e.from === name}<button type="button" class="tx" style:left={x(e.at)} title="{fmt(e.at)} sent" onclick={() => open(e.packet)} aria-label="Sent at {fmt(e.at)}"></button>
            {:else if e.to === name}<button type="button" class="rx" class:miss={missed(e.class)} style:left={x(e.at)} title="{fmt(e.at)} from {e.from}: {e.class}{e.snr ? `, ${e.snr} dB SNR` : ''}" onclick={() => open(e.packet)} aria-label="{e.class} from {e.from}"></button>{/if}
          {/each}
        </div></div>
      {/each}
      {#if evs.length || sends.length}<p class="note axis">{fmt(t0)} to {fmt(t1)} · bars are transmissions; ticks are receptions{evs.length ? ` from ${fmt(evs[0].at)}` : ''}, red where one failed. Click one to open the packet.</p>{/if}
    {:else if S.dock === 'Events'}
      <div class="evbar"><input bind:value={q} placeholder="Search events: a node, collision, flood…" aria-label="Search events" /><button type="button" class="btn ghost" aria-pressed={!!held} onclick={hold}>{held ? `Paused${since ? ` · ${since} new` : ''} · follow again` : 'Following · pause'}</button></div>
      {#each shownEvs as e}
        <button type="button" class="ev" class:miss={missed(e.class)} onclick={() => open(e.packet)}><code>{fmt(e.at)}</code><span>{e.from}{e.to ? ` → ${e.to}` : ''}</span><span class="dim">{e.class}{e.snr ? `, ${e.snr} dB` : ''}{e.detail ? ` · ${e.detail}` : ''}</span></button>
      {:else}<p class="note">{q.trim() ? 'No event matches.' : 'No events yet.'}</p>{/each}
    {:else if S.dock === 'Packet'}
      {#if pk}
        <div class="pk">
          <dl class="kv"><dt>From</dt><dd>{pk.Origin}</dd><dt>Kind</dt><dd>{pk.PayloadType} · {pk.RouteType}</dd><dt>Path</dt><dd>{(pk.Path ?? []).join(' → ') || 'direct'}</dd><dt>Heard</dt><dd>{pk.Heard} heard, {pk.Missed} missed</dd><dt>Copies on air</dt><dd>{pk.Transmissions} reaching {pk.Reached}</dd></dl>
          <div class="fields">{#each pk.PayloadFields ?? [] as f}<div><b>{f.Name}</b><span>{f.Decoded || f.Value}</span></div>{/each}{#if pk.Readable}<div><b>Text</b><span>{pk.Readable}</span></div>{/if}</div>
          <div class="btns"><button type="button" class="btn" onclick={() => run('packet.open', { id: String(pk.ID), seek: '-1' })}>Previous</button><button type="button" class="btn" onclick={() => run('packet.open', { id: String(pk.ID), seek: '1' })}>Next</button><button type="button" class="btn ghost" onclick={() => run('packet.close')}>Close</button></div>
        </div>
      {:else}<p class="note">Click a transmission on the Timeline or in Events to open it here.</p>{/if}
    {:else if S.dock === 'Nodes'}
      <NodesTable />
    {:else if S.dock === 'Scoreboard'}
      <Scoreboard />
    {:else if S.dock === 'Checks'}
      <TestResults results={D.view?.results ?? []} api={B} />
    {:else}
      <div class="evbar"><span class="note">The last few lines, newest first. The full log is a file.</span><button type="button" class="btn ghost" onclick={logFolder}>Show the file</button></div>
      {#each [...(D.log ?? [])].reverse() as l}<div class="log">{l}</div>{:else}<p class="note">The session has said nothing yet.</p>{/each}
    {/if}
  </div>
</section>

<style>
  .dock.alone{height:100%;max-height:none;border-top:0}
  .dtabs .pop{margin-left:4px;font-size:15px;line-height:1}
  .dock{height:var(--dock);max-height:60vh;border-top:1px solid var(--line);background:var(--s1);display:grid;grid-template-rows:auto minmax(0,1fr)}
  .dtabs{display:flex;gap:2px;align-items:center;padding:2px 10px 0;border-bottom:1px solid var(--line)}
  /* A window of its own can be narrow: the tools drop to a line of their own. */
  .dock.alone .dtabs{flex-wrap:wrap}
  .dtabs :global(button){flex:none;white-space:nowrap}
  .dtabs button{border:0;background:none;color:var(--dim);padding:6px 10px;font-size:13px;border-bottom:2px solid transparent}
  .dtabs button[aria-pressed=true]{color:var(--ink);border-bottom-color:var(--crest)}
  .cnts{flex:1;min-width:0;display:flex;overflow-x:auto;scrollbar-width:none;white-space:nowrap}.cnts>:first-child{margin-left:auto}
  .cnt{flex:none;font:12px var(--mono);color:var(--dim);margin-left:10px}.cnt.bad{color:var(--warn)}
  .dbody{overflow:auto;padding:6px 12px;position:relative}
  .lane{display:grid;grid-template-columns:150px 1fr;align-items:center;height:16px;font-size:12px}
  .lane span{color:var(--dim);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;padding-right:8px}
  .lane>div{position:relative;height:100%;border-bottom:1px solid var(--line)}
  .tx,.rx{position:absolute;top:3px;height:10px;border:0;padding:0;cursor:pointer}
  .tx{z-index:1;width:6px;background:#FF7A3D;border-radius:2px}
  .rx{width:2px;background:#8B6CFF}.rx.miss{background:var(--warn)}
  .axis{margin:4px 0 0 150px}
  .ev{display:grid;grid-template-columns:80px 260px 1fr;gap:10px;width:100%;text-align:left;border:0;background:none;padding:2px 0;font-size:12.5px;color:var(--ink)}
  .ev:hover{background:var(--s2)}.ev.miss .dim{color:var(--warn)}
  .ev code{color:var(--faint)}
  .pk{display:grid;grid-template-columns:minmax(260px,1fr) 2fr auto;gap:16px;align-items:start}
  .kv{display:grid;grid-template-columns:auto 1fr;gap:2px 12px;font-size:12.5px;margin:0}.kv dt{color:var(--dim)}.kv dd{margin:0;font-family:var(--mono);font-size:12px}
  .fields{display:grid;grid-template-columns:repeat(auto-fill,minmax(180px,1fr));gap:4px 12px;font-size:12px}.fields div{display:flex;flex-direction:column}.fields b{color:var(--dim);font-weight:500}.fields span{font-family:var(--mono);overflow-wrap:anywhere}
  .btns{display:flex;flex-direction:column;gap:4px}
  .log{font:12px/1.5 var(--mono);color:var(--dim)}
  .evbar{display:flex;gap:6px;position:sticky;top:-6px;background:var(--s1);padding:2px 0 4px;z-index:1}
  .evbar input{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:4px 10px;font-size:12.5px;color:var(--ink)}
</style>
