<script lang="ts">
  // One tab from under the map: what the run has done, from the session's own
  // event log. Nothing here is drawn from anything but that log.
  import { S, toast } from './store.svelte';
  import { B } from './api';
  import { FR } from './frontrun.svelte';
  import { beside, missed, opened, sender, stampMs as fmt } from './events';
  import Act from './Act.svelte';
  import Fix from './Fix.svelte';
  import NextStep from './NextStep.svelte';
  import NodesTable from './NodesTable.svelte';
  import Scoreboard from './Scoreboard.svelte';
  import TestResults from './TestResults.svelte';
  import Timeline from './Timeline.svelte';

  let { tab }: { tab: string } = $props();
  const evs = $derived(FR.events);
  const pk = $derived(opened(FR.view?.packet) as any);
  function open(id: number) { if (id) { FR.do('packet.open', { id: String(id) }); S.dock = 'Packet'; } }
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
  const since = $derived(held ? Math.max(0, (FR.view?.eventTotal ?? evs.length) - heldTotal) : 0);
  function hold() { if (held) { held = null; return; } held = [...evs]; heldTotal = FR.view?.eventTotal ?? evs.length; }
  async function logFolder() {
    const r = await FR.api.Do('log.path', {}), p = (r.value as any)?.path;
    toast(p ? (await B.ShowFolder(p)).said : r.said);
  }
</script>

{#if tab === 'Timeline'}<Timeline {open} />
{:else}
<div class="dbody">
    {#if tab === 'Events'}
      <div class="evbar"><input bind:value={q} placeholder="Search events: a node, collision, flood…" aria-label="Search events" /><Act icon={held ? 'play' : 'pause'} word={held ? 'Follow' : 'Hold'} pressed={!!held} tip="Hold the list still to read it while the run goes on" onclick={hold} />{#if since}<span class="note">{since} new</span>{/if}</div>
      {#each shownEvs as e}
        <button type="button" class="ev" class:miss={missed(e.class)} onclick={() => open(e.packet)}><code>{fmt(e.at)}</code><span>{e.from}{e.to ? ` → ${e.to}` : ''}</span><span class="dim" title={e.detail || e.class}>{e.class}{e.snr ? `, ${e.snr} dB` : ''}{e.detail ? ` · ${e.detail}` : ''}</span></button>
      {:else}{#if q.trim()}<p class="note">No event matches.</p>{:else}<NextStep status="No events yet" once="Every transmission and reception is listed as it happens. A quiet network can take a few minutes to send its first." />{/if}{/each}
    {:else if tab === 'Packet'}
      {#if pk}
        <div class="pk">
          <dl class="kv"><dt>From</dt><dd>{pk.Origin}{sender(pk) === pk.Origin ? '' : `, relaying ${sender(pk)}`}</dd><dt>Kind</dt><dd>{pk.PayloadType} · {pk.RouteType}</dd><dt>Path</dt><dd>{(pk.Path ?? []).join(' → ') || 'direct'}</dd><dt>Heard</dt><dd>{pk.Heard} heard, {pk.Missed} missed</dd><dt>Copies on air</dt><dd>{pk.Transmissions} reaching {pk.Reached}</dd></dl>
          <div class="fields">{#each pk.PayloadFields ?? [] as f}<div><b>{f.Name}</b><span>{f.Decoded || f.Value}</span></div>{/each}{#if pk.Readable}<div><b>Text</b><span>{pk.Readable}</span></div>{/if}</div>
          <div class="btns"><Act icon="undo" word="Previous" verb="packet.open" onclick={() => FR.do('packet.open', beside(pk.ID, -1))} /><Act icon="step" word="Next" verb="packet.open" onclick={() => FR.do('packet.open', beside(pk.ID, 1))} /><Act icon="close" word="Close" verb="packet.close" onclick={() => FR.do('packet.close')} /></div>
        </div>
      {:else if !evs.length}<NextStep status="No packet to open" />
      {:else}<Fix status="No packet open" why="Click a transmission on the Timeline or in Events to open it here." />{/if}
    {:else if tab === 'Nodes'}
      <NodesTable />
    {:else if tab === 'Scoreboard'}
      <Scoreboard />
    {:else if tab === 'Checks'}
      <TestResults results={FR.view?.results ?? []} api={FR.api} />
    {:else}
      <div class="evbar"><span class="sp"></span><Act icon="project" word="File" tip="Only the last few lines are here, newest first. The full log is a file: this shows it." verb="log.path" onclick={logFolder} /></div>
      {#each [...FR.log].reverse() as l}<div class="log">{l}</div>{:else}<p class="note">The session has said nothing yet.</p>{/each}
    {/if}
  </div>
{/if}

<style>
  .ev{display:grid;grid-template-columns:80px 260px 1fr;gap:10px;width:100%;text-align:left;border:0;background:none;padding:2px 0;font-size:12.5px;color:var(--ink)}
  .ev:hover{background:var(--s2)}.ev.miss .dim{color:var(--warn)}
  .ev code{color:var(--faint)}
  .pk{display:grid;grid-template-columns:minmax(260px,1fr) 2fr auto;gap:16px;align-items:start}
  .kv{display:grid;grid-template-columns:auto 1fr;gap:2px 12px;font-size:12.5px;margin:0}.kv dt{color:var(--dim)}.kv dd{margin:0;font-family:var(--mono);font-size:12px}
  .fields{display:grid;grid-template-columns:repeat(auto-fill,minmax(180px,1fr));gap:4px 12px;font-size:12px}.fields div{display:flex;flex-direction:column}.fields b{color:var(--dim);font-weight:500}.fields span{font-family:var(--mono);overflow-wrap:anywhere}
  .btns{display:flex;flex-direction:column;gap:4px}
  .log{font:12px/1.5 var(--mono);color:var(--dim)}
  .evbar{display:flex;gap:6px;position:sticky;top:-6px;background:var(--s1);padding:2px 0 4px;z-index:1}
  .evbar input{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:4px 10px;font-size:12.5px;color:var(--ink)}
  .dbody{flex:1;min-height:0;overflow:auto;padding:6px 11px;position:relative;container-type:inline-size}.sp{flex:1}
  /* Docked in a column beside the map there is room for a line, not a table. */
  @container (max-width:560px){
    .ev{grid-template-columns:66px 1fr;gap:0 8px;padding:4px 0}.ev .dim{grid-column:2;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
    .pk{grid-template-columns:1fr}.btns{flex-direction:row}
  }
</style>
