<script lang="ts">
  // One node panel for every kind of bench: a node on a Field map and a node
  // on a Breadboard are the same real firmware, so they get the same tabs,
  // each answered by the session the node lives in.
  import { S, D, act, toast } from './store.svelte';
  import { B, BB } from './api';
  import { BV } from './board.svelte';
  import WhoRelayed from './WhoRelayed.svelte';
  import ChangeBuild from './ChangeBuild.svelte';
  import PowerYear from './PowerYear.svelte';
  import NodeShape from './NodeShape.svelte';
  import EmitterProps from './EmitterProps.svelte';
  import CrashNote from './CrashNote.svelte';
  import NodeUnsaved from './NodeUnsaved.svelte';
  import NodeMessages from './NodeMessages.svelte';
  import NodeRadioPage from './NodeRadioPage.svelte';
  import NodeConsole from './NodeConsole.svelte';
  import NodeConnect from './NodeConnect.svelte';
  import NodeDevicePage from './NodeDevicePage.svelte';
  import { advert, typeAt, type Info } from './nodeinfo';
  import { wipe } from './wipe';

  let { n, onsend, bench = false, children, power, onstartup, named = $bindable(undefined) }: {
    named?: string;
    n: Info; bench?: boolean; onstartup?: (lines: string[]) => void; onsend: (text: string, channel: string) => Promise<string>; children?: any; power?: any;
  } = $props();

  const solo = new URLSearchParams(location.search).has('show');
  // An observer or an emitter never has firmware, so there is none to wait for.
  const mute = $derived(n.k === 'o' || n.k === 'e');
  const api = $derived(bench ? BB : B);
  const comp = $derived((bench ? BV.comps : D.comps).find(c => c.node === n.name));
  // Slots a node holds but never named are empty, and listing eight of them
  // hides the one that matters; only named ones are offered, by slot.
  const chans = $derived((comp?.channels ?? []).map((c, i) => ({ i, c })).filter(x => (x.c && !/^channel \d+$/i.test(x.c)) || x.i === 0).map(x => ({ i: x.i, c: x.c || 'Public' })));

  // doit runs a verb in this node's session and says what came of it. Verbs
  // that need more than the node open the form, which is the Field's: a
  // Breadboard node has everything its verbs need on the board itself.
  async function doit(verb: string, params: Record<string, string>) {
    const r = await api.Do(verb, params);
    toast(r.said);
    return r;
  }
  function more(verb: string, params: Record<string, string>) { if (bench) doit(verb, params); else act(verb, params); }

  // The node Change build was opened from, while its window is up.
  let changing = $state('');
  let text = $state('');
  let to = $state('0');
  let last = $state('');
  // A result belongs to the node it was sent from.
  $effect(() => { n.name; last = ''; });
  const holds = $derived(n.k === 'c' || n.k === 's');
  const tabs = $derived(['Overview', ...(holds ? ['Messages'] : []), 'Radio', 'Console', 'Power', 'Connect', 'Device', 'More']);
  $effect(() => { if (!tabs.includes(S.ntab)) S.ntab = 'Overview'; });

  async function send(e: Event) {
    e.preventDefault();
    const t = text.trim();
    if (!t) return;
    text = ''; last = 'Sending…';
    last = await onsend(t, to);
  }
  const label = (v: string) => v.replace(/^[a-z]+\./, '').replace(/_/g, ' ').replace(/^./, c => c.toUpperCase());
</script>

<nav class="tabs">{#each tabs as t}<button type="button" aria-pressed={S.ntab === t} onclick={() => (S.ntab = t)}>{t}</button>{/each}</nav>
<div class="pad">
  {#if S.ntab === 'Overview'}
    {@render children?.()}
    {#if !bench}<NodeShape node={n.name} />{#if n.k === 'e'}<EmitterProps node={n.name} />{/if}{/if}
    <NodeUnsaved {n} {bench} {onstartup} />
    {#if n.crash}<CrashNote node={n.name} build={`${n.version}${n.board ? ` for ${n.board}` : ''}`} crash={n.crash} {api} />{/if}
    <p class="plain">Hears {n.hears} {n.hears === 1 ? 'node' : 'nodes'}{n.hears ? `, ${n.strong} of them strongly` : ''}. {mute ? 'It runs no firmware of its own.' : n.state ? `Firmware ${n.state}.` : 'No firmware running yet: press Play.'}</p>
    {#if n.state === 'stopped'}<p class="plain" role="status">{n.why ? `${n.name} stopped by itself: ${n.why}.` : `${n.name} is off, so it is not on the air.`} <button type="button" class="btn" onclick={() => doit('node.start', { node: n.name, wait: 'false' })}>Start {n.name}</button></p>{/if}
    {#if holds}
      <form class="send" onsubmit={send}>
        <div class="row"><select bind:value={to} aria-label="Channel">{#each chans.length ? chans : [{ i: 0, c: 'Public' }] as x}<option value={String(x.i)}>{x.c}</option>{/each}</select></div>
        <div class="row">
          <input bind:value={text} placeholder="Send a message from {n.name}…" aria-label="Message to send" />
          <button type="submit" class="btn" disabled={!text.trim()}>Send</button>
        </div>
        {#if last}<p class="result">{last}</p>{/if}
      </form>
    {/if}
    <dl class="kv"><dt>Board</dt><dd>{n.board || '-'}</dd><dt>Build</dt><dd>{n.version || '-'}{#if n.flashed}<br /><span class="plain">flashed over USB since: it runs that until you choose another build</span>{/if}{#if n.running}<br /><span class="plain">still running {n.running}: the new build starts next time it does. <button type="button" class="btn" onclick={async () => { await doit('node.stop', { node: n.name }); await doit('node.start', { node: n.name, wait: 'false' }); }}>Restart now</button></span>{/if}</dd>{#if !bench}<dt>Antenna height</dt><dd>{n.height} m</dd>{/if}<dt>Regions</dt><dd>{n.regions.join(' ') || '-'}{#if n.state === 'running' && n.k !== 'c' && n.k !== 'o'} <button type="button" class="lnk" title="Ask the node which regions it holds now, for one changed at its console" onclick={() => doit('node.regions', { node: n.name })}>Ask it</button>{/if}</dd></dl>
    <div class="btns">
      {#if !bench}<button type="button" class="btn" onclick={() => act('coverage.compute', { node: n.name })}>Coverage from here</button>{/if}
      {#if mute}<!-- nothing to send with -->{:else if holds}<button type="button" class="btn" onclick={() => advert(bench, n.name, true)}>Send an advert</button>
      {:else}<button type="button" class="btn" onclick={() => doit('console.type', { node: n.name, command: 'advert' })}>Send an advert</button>{/if}
      {#if !bench && !mute}<button type="button" class="btn" onclick={() => (changing = n.name)}>Change build</button>{/if}
    </div>
    {#if !mute}<h4 class="sub">Who relayed it</h4>
    <WhoRelayed {api} node={n.name} />{/if}
  {:else if S.ntab === 'Messages'}
    <NodeMessages {n} {bench} {onsend} />
  {:else if S.ntab === 'Radio'}
    <NodeRadioPage {n} {bench} />
  {:else if S.ntab === 'Console'}
    <NodeConsole {n} {bench} {onstartup} />
  {:else if S.ntab === 'Power'}
    {@render power?.()}
    {#if !bench}<PowerYear node={n.name} />{/if}
  {:else if S.ntab === 'Connect'}
    <NodeConnect {n} {bench} />
  {:else if S.ntab === 'Device'}
    <NodeDevicePage {n} {bench} />
  {:else}
    <div class="vlist">{#if !solo}<button type="button" onclick={() => (bench ? B.OpenBenchNode(n.name, 'node') : B.OpenWindow(n.name, 'node'))}>Open in its own window<code>for a second screen</code></button>{/if}{#each ['node.stop', 'node.start', 'node.wipe', 'node.debug', 'nodes.delete'] as v}<button type="button" onclick={() => (v === 'node.wipe' ? wipe(bench, n.name, n.state === 'running') : more(v, { node: n.name }))}>{label(v)}<code>{v}</code></button>{/each}{#each [['Card in the slot', 'node.card', 'Device'], ['What it is told at boot', 'node.provisioning', 'Device'], ['Waterfall and SDR', 'waterfall.capture', 'Radio']] as [t, v, to]}<button type="button" onclick={() => (S.ntab = to)}>{t}<code>{v}</code></button>{/each}</div>
  {/if}
</div>

{#if changing}<ChangeBuild node={changing} unsaved={n.unsaved ?? []} onclose={() => (changing = '')} onsave={async () => { await typeAt(bench, n.name, 'region save'); }} />{/if}

<style>
  .sub{font:600 13px var(--body);color:var(--dim);margin:14px 0 2px}
  .tabs{display:flex;gap:2px;padding:4px 10px 0;border-bottom:1px solid var(--line);flex-wrap:wrap;row-gap:0;flex-shrink:0;position:sticky;top:0;z-index:2;background:var(--s1)}
  .tabs button{flex:none;border:0;background:none;color:var(--dim);padding:7px 9px;font-size:13px;border-bottom:2px solid transparent}
  .tabs button[aria-pressed=true]{color:var(--ink);border-bottom-color:var(--crest)}
  .pad{padding:14px 16px;display:flex;flex-direction:column;gap:12px}
  .plain{margin:0;font-size:min(14px,var(--ctl))}
  .kv{display:grid;grid-template-columns:auto 1fr;gap:4px 14px;font-size:13px;margin:0}
  .kv dt{color:var(--dim)}
  .kv dd{margin:0;text-align:right;font-family:var(--mono);font-size:12px}
  .send{display:flex;flex-direction:column;gap:6px;background:var(--s2);border:1px solid var(--line);border-radius:min(10px,var(--round));padding:8px}
  .row{display:flex;gap:6px}
  .send input,.send select{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:7px 10px;font-size:min(14px,var(--ctl));min-height:min(36px,var(--row));color:var(--ink)}
  .send input:focus{border-color:var(--crest);outline:none}
  .result{margin:0;font-size:12.5px;color:var(--dim)}
  .vlist{display:flex;flex-direction:column;gap:4px}
  .vlist button{display:flex;justify-content:space-between;align-items:center;gap:8px;border:1px solid var(--line);background:var(--s2);border-radius:min(8px,var(--round));padding:8px 10px;text-align:left}
  .vlist button:hover{border-color:var(--crest)}
  .vlist code{color:var(--faint);font-size:11px}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;text-align:left}
</style>
