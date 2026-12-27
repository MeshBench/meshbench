<script module lang="ts">
  // The nodes whose chat has been opened once by looking at it.
  const opened = new Set<string>();
</script>

<script lang="ts">
  // A companion's chat, as the phone app on it would show it.
  import { S, D, act } from './store.svelte';
  import { BV } from './board.svelte';
  import CompanionSettings from './CompanionSettings.svelte';
  import Fix from './Fix.svelte';
  import { portFree } from './portfree';
  import { apiOf, doit as run, type Info } from './nodeinfo';

  let { n, bench, onsend }: { n: Info; bench: boolean; onsend: (text: string, channel: string) => Promise<string> } = $props();
  const api = $derived(apiOf(bench));
  const comp = $derived((bench ? BV.comps : D.comps).find(c => c.node === n.name));
  const doit = (verb: string, params: Record<string, string>) => run(bench, verb, params);
  // Opening this on a running companion with nothing on its port opens its
  // chat, once per node: a page that only offers the button is a click between
  // a person and the thing they came for. A refusal leaves the button, and so
  // does a port given to an app: looking is not asking for it back.
  $effect(() => {
    if (!portFree(comp ? [comp] : [], n.name) || n.state !== 'running' || opened.has(n.name)) return;
    opened.add(n.name);
    void api.Do('companion.connect', { node: n.name });
  });
  // Slots a node holds but never named are empty, and listing eight of them
  // hides the one that matters; only named ones are offered, by slot.
  const chans = $derived((comp?.channels ?? []).map((c, i) => ({ i, c })).filter(x => (x.c && !/^channel \d+$/i.test(x.c)) || x.i === 0).map(x => ({ i: x.i, c: x.c || 'Public' })));
  // Every region some node on this network is in, for a companion to send to.
  const scopes = $derived([...new Set([...D.nodes.flatMap(x => x.regions ?? []), ...(n.regions ?? [])].map(x => x.replace(/^#/, '')))].sort());
  const txOf = $derived((bench ? BV.view?.nodes : D.nodes)?.find(x => x.name === n.name)?.tx ?? 0);
  function addChannel() { const p = { node: n.name }; if (bench) doit('companion.add_channel', p); else act('companion.add_channel', p); }

  const shut = $derived(comp?.serving ? `This node is offered to an app, at ${comp.serving.replace(/^\w+ /, '')}. Opening its chat here takes that back.` : "Nothing is holding this node's companion port yet.");

  let gear = $state(false), text = $state(''), to = $state('0'), last = $state('');
  // Direct messages sit under their own pill, sent to whichever contact is
  // picked; channel numbers never go below zero, so 'dm' cannot collide.
  let dmTo = $state('');
  const names = $derived((comp?.contacts ?? []).map(c => c.name));
  $effect(() => { if (!names.includes(dmTo)) dmTo = names[0] ?? ''; });
  const dms = $derived((comp?.msgs ?? []).filter(m => m.ch < 0));
  // A result belongs to the node it was sent from.
  $effect(() => { n.name; last = ''; });
  async function send(e: Event) {
    e.preventDefault();
    const t = text.trim();
    if (!t) return;
    text = ''; last = 'Sending…';
    last = to === 'dm' ? (await api.Do('companion.dm', { node: n.name, to: dmTo, text: t })).said : await onsend(t, to);
  }
</script>

{#if !S.guided && !comp?.connected}
  {#if n.state === 'running'}<Fix status="Chat not open" why={shut} icon="pop" word="Open" verb="companion.connect" go={() => doit('companion.connect', { node: n.name })} />
  {:else}<Fix status="Not running" why="{n.name} is not running: its chat opens once it is." word="Start" verb="node.start" go={() => doit('node.start', { node: n.name, wait: 'false' })} />{/if}
{:else if !S.guided && !comp?.ready}
  <Fix status="No answer yet" why="{n.name}'s firmware has not answered on this link yet. After a build change it reconnects by itself; if this stays, reopen it." icon="reset" word="Reconnect" verb="companion.reconnect" go={() => doit('companion.reconnect', { node: n.name })} />
{:else}
{#if !comp?.connected}
  <p class="plain">{n.state === 'running' ? shut : `${n.name} is not running: its chat opens once it is.`}</p>
  <button type="button" class="btn" onclick={() => doit('companion.connect', { node: n.name })}>Open its chat</button>
{:else if !comp.ready}
  <p class="plain" role="status">{n.state === 'running' ? `${n.name}'s firmware has not answered on this link yet. After a build change it reconnects by itself; if this stays, reopen it.` : `${n.name} is not running, so nothing can answer on this link.`}</p>
  <button type="button" class="btn" onclick={() => doit('companion.reconnect', { node: n.name })}>Reconnect</button>
{:else if gear}
  <CompanionSettings node={n.name} tx={txOf} {api} onclose={() => (gear = false)} />
{:else}
  <div class="chans">{#each chans as x}<button type="button" aria-pressed={to === String(x.i)} onclick={() => (to = String(x.i))}>{x.c}</button>{/each}{#if dms.length || names.length}<button type="button" aria-pressed={to === 'dm'} onclick={() => (to = 'dm')}>Direct</button>{/if}<button type="button" onclick={() => addChannel()}>+ channel</button><button type="button" class="gear" aria-label="Settings, as the phone sets them" title="Settings, as the phone sets them" onclick={() => (gear = true)}>⚙</button></div>
  <div class="inbox">
    {#each to === 'dm' ? dms : (comp.msgs ?? []).filter(m => m.ch === Number(to)) as m}
      <div class="m" class:out={m.mine}><small>{m.mine ? (to === 'dm' ? `You to ${m.to}` : 'You') : m.from} · {m.at}{m.mine && to === 'dm' ? (m.delivered ? ' · delivered ✓' : ' · sent') : ''}{!m.mine && m.hops > 0 ? ` · ${m.hops} ${m.hops === 1 ? 'hop' : 'hops'}` : ''}{!m.mine && m.snr ? ` · ${m.snr} dB SNR` : ''}</small><span>{m.text}</span></div>
    {:else}<p class="note">{to === 'dm' ? 'No direct messages yet.' : 'Nothing on this channel yet.'}</p>{/each}
  </div>
  <form class="send" onsubmit={send}>{#if to === 'dm'}<label class="to">To<select bind:value={dmTo} aria-label="Send to">{#each names as c}<option>{c}</option>{:else}<option value="">no contacts yet</option>{/each}</select></label>{/if}<div class="row"><input bind:value={text} placeholder="Message {to === 'dm' ? dmTo || 'a contact' : chans.find(x => String(x.i) === to)?.c ?? 'channel ' + to}…" aria-label="Message" /><button type="submit" class="btn" disabled={!text.trim() || (to === 'dm' && !dmTo)}>Send</button></div>{#if last}<p class="result">{last}</p>{/if}</form>
  <div class="row2"><label>Scope<input value={comp.scope} list="scopes-{n.name}" placeholder="Unscoped" title="The region its messages are sent to. Only repeaters in that region pass them on; empty is no region, which any repeater passes on." onchange={e => doit('companion.scope', { node: n.name, scope: e.currentTarget.value.trim() })} /><datalist id="scopes-{n.name}">{#each scopes as s}<option value={s}></option>{/each}</datalist></label>
    <button type="button" class="btn ghost" onclick={() => doit('companion.refresh', { node: n.name })}>Refresh contacts</button></div>
{/if}
{/if}

<style>
  .plain{margin:0;font-size:min(14px,var(--ctl))}
  .send{display:flex;flex-direction:column;gap:6px;background:var(--s2);border:1px solid var(--line);border-radius:min(10px,var(--round));padding:8px}
  .row{display:flex;gap:6px}
  .send input,.send select,.row2 input{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:7px 10px;font-size:min(14px,var(--ctl));min-height:min(36px,var(--row));color:var(--ink)}
  .send input:focus{border-color:var(--crest);outline:none}
  .result{margin:0;font-size:12.5px;color:var(--dim)}
  .chans{display:flex;gap:4px;flex-wrap:wrap}
  .chans button{border:1px solid var(--line);background:var(--s2);border-radius:min(999px,var(--round));padding:3px 10px;font-size:12.5px;color:var(--dim)}
  .chans button[aria-pressed=true]{color:var(--ink);border-color:var(--crest)}
  .inbox{display:flex;flex-direction:column;gap:6px;max-height:260px;overflow:auto}
  .m{align-self:flex-start;max-width:88%;background:var(--s2);border:1px solid var(--line);border-radius:10px 10px 10px 3px;padding:6px 10px;display:flex;flex-direction:column}
  .m small{color:var(--faint);font-size:11px}
  .row2{display:flex;gap:8px;align-items:center}
  .row2 label{display:flex;gap:6px;align-items:center;color:var(--dim);font-size:13px}
  .gear{margin-left:auto}
  .to{display:flex;gap:6px;align-items:center;font-size:12px;margin-bottom:6px}
  .to select{flex:1}
</style>
