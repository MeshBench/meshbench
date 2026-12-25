<script lang="ts">
  // One node panel for every kind of bench: a node on a Field map and a node
  // on a Breadboard are the same real firmware, so they get the same tabs,
  // each answered by the session the node lives in.
  import { S, D, act, toast } from './store.svelte';
  import { B, BB } from './api';
  import { BV } from './board.svelte';
  import NodeOutput from './NodeOutput.svelte';
  import CompanionSettings from './CompanionSettings.svelte';
  import NodeDevice from './NodeDevice.svelte';
  import NodeAir from './NodeAir.svelte';
  import NodeApps from './NodeApps.svelte';
  import ChangeBuild from './ChangeBuild.svelte';
  import LanAccess from './LanAccess.svelte';
  import WhoRelayed from './WhoRelayed.svelte';
  import PowerYear from './PowerYear.svelte';
  import { WINDOWS } from './system';
  import UsbPlug from './UsbPlug.svelte';
  import BoardBluetooth from './BoardBluetooth.svelte';
  import BoardWiFi from './BoardWiFi.svelte';
  import NodeRadio from './NodeRadio.svelte';
  import NodeShape from './NodeShape.svelte';
  import { db } from './decibels';
  import CrashNote from './CrashNote.svelte';

  type Info = { name: string; k: string; board: string; version: string; height: number; regions: string[]; hears: number; strong: number; state?: string; running?: string; unsaved?: string[]; lost?: string[]; emulated?: boolean; why?: string; crash?: { count: number; last: string; reason: string; quiet: boolean; before: string } };
  let { n, onsend, bench = false, children, power, onstartup }: {
    n: Info; bench?: boolean; onstartup?: (lines: string[]) => void; onsend: (text: string, channel: string) => Promise<string>; children?: any; power?: any;
  } = $props();

  const solo = new URLSearchParams(location.search).has('show');
  // An observer or an emitter never has firmware, so there is none to wait for.
  const mute = $derived(n.k === 'o' || n.k === 'e');
  const api = $derived(bench ? BB : B);
  const comp = $derived((bench ? BV.comps : D.comps).find(c => c.node === n.name));
  // A part is on the drawing a moment before its session has it, and a panel
  // that asked in between was refused and never asked again.
  const there = $derived(!bench || !!BV.view?.nodes?.some(x => x.name === n.name));
  let consoleLines = $state.raw<string[]>([]);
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
  // Opening Messages on a running companion with nothing on its port opens
  // its chat, once per node: a tab that only offers the button is a click
  // between a person and the thing they came for. A refusal leaves the button.
  const opened = new Set<string>();
  $effect(() => {
    if (S.ntab !== 'Messages' || comp?.connected || n.state !== 'running' || opened.has(n.name)) return;
    opened.add(n.name);
    void api.Do('companion.connect', { node: n.name });
  });
  // Another node's companion, connected and answering, can type on this one
  // over the air: what an operator's phone does to a repeater on a mast.
  const admins = $derived(bench ? [] : D.comps.filter(c => c.connected && c.ready && c.node !== n.name).map(c => c.node));
  let via = $state('');
  $effect(() => { if (via && !admins.includes(via)) via = ''; });
  async function command(text: string) {
    if (!text.trim()) return;
    if (via) await doit('companion.cli', { node: via, to: n.name, command: text });
    else await doit('console.type', { node: n.name, command: text });
  }
  // The budget verb reads the selection, so this node is selected first.
  async function strongest() {
    const r = await api.Do('nodes.select', { node: n.name });
    if (!r.ok) return toast(r.said);
    const b = await api.Do('budget.for_selection', {});
    if (!b.ok) toast(b.said);
  }
  function more(verb: string, params: Record<string, string>) { if (bench) doit(verb, params); else act(verb, params); }

  $effect(() => {
    const name = n.name, a = api;
    if (S.ntab !== 'Console') return;
    consoleLines = [];
    let off = false;
    const read = async () => { const ls = (await a.Console(name)) ?? []; if (!off && ls.join('\n') !== consoleLines.join('\n')) consoleLines = ls; };
    read();
    const t = setInterval(read, 500);
    return () => { off = true; clearInterval(t); };
  });

  // Every region some node on this network is in, for a companion to send to.
  const scopes = $derived([...new Set([...D.nodes.flatMap(x => x.regions ?? []), ...(n.regions ?? [])].map(x => x.replace(/^#/, '')))].sort());
  let gear = $state(false);
  let out = $state(false);
  // The node Change build was opened from, while its window is up.
  let changing = $state('');
  const txOf = $derived((bench ? BV.view?.nodes : D.nodes)?.find(x => x.name === n.name)?.tx ?? 0);
  let text = $state('');
  let to = $state('0');
  let last = $state('');
  // Direct messages sit under their own pill, sent to whichever contact is
  // picked; channel numbers never go below zero, so 'dm' cannot collide.
  let dmTo = $state('');
  const names = $derived((comp?.contacts ?? []).map(c => c.name));
  $effect(() => { if (!names.includes(dmTo)) dmTo = names[0] ?? ''; });
  const dms = $derived((comp?.msgs ?? []).filter(m => m.ch < 0));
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
    last = to === 'dm' ? (await api.Do('companion.dm', { node: n.name, to: dmTo, text: t })).said : await onsend(t, to);
  }
  const label = (v: string) => v.replace(/^[a-z]+\./, '').replace(/_/g, ' ').replace(/^./, c => c.toUpperCase());
</script>

<!-- What a restart would lose, where somebody is looking: the first tab as well as the console. -->
{#snippet unsaved()}
      {#if n.unsaved?.length}
        <div class="keep" role="status"><b>{n.unsaved.length} {n.unsaved.length === 1 ? 'setting' : 'settings'} not saved</b><span>{n.name} holds {n.unsaved.length === 1 ? 'it' : 'them'} in memory only, so a restart loses {n.unsaved.length === 1 ? 'it' : 'them'}: {n.unsaved.join(' · ')}</span>
          <button type="button" class="btn" onclick={() => command('region save')}>Save on the node</button>{#if onstartup}<button type="button" class="btn" onclick={() => onstartup?.(n.unsaved ?? [])}>Add to its start-up script</button>{/if}</div>
      {:else if n.lost?.length}
        <div class="keep" role="status"><b>Lost when {n.name} restarted</b><span>{n.lost.join(' · ')}</span>
          <button type="button" class="btn" onclick={async () => { for (const l of n.lost ?? []) await command(l); await command('region save'); }}>Type them again and save</button>{#if onstartup}<button type="button" class="btn" onclick={() => onstartup?.(n.lost ?? [])}>Add to its start-up script</button>{/if}</div>
      {/if}
{/snippet}

<nav class="tabs">{#each tabs as t}<button type="button" aria-pressed={S.ntab === t} onclick={() => (S.ntab = t)}>{t}</button>{/each}</nav>
<div class="pad">
  {#if S.ntab === 'Overview'}
    {@render children?.()}
    {#if !bench}<NodeShape node={n.name} />{/if}
    {@render unsaved()}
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
    <dl class="kv"><dt>Board</dt><dd>{n.board || '-'}</dd><dt>Build</dt><dd>{n.version || '-'}{#if n.running}<br /><span class="plain">still running {n.running}: the new build starts next time it does. <button type="button" class="btn" onclick={async () => { await doit('node.stop', { node: n.name }); await doit('node.start', { node: n.name, wait: 'false' }); }}>Restart now</button></span>{/if}</dd>{#if !bench}<dt>Antenna height</dt><dd>{n.height} m</dd>{/if}<dt>Regions</dt><dd>{n.regions.join(' ') || '-'}{#if n.state === 'running' && n.k !== 'c' && n.k !== 'o'} <button type="button" class="lnk" title="Ask the node which regions it holds now, for one changed at its console" onclick={() => doit('node.regions', { node: n.name })}>Ask it</button>{/if}</dd></dl>
    <div class="btns">
      {#if !bench}<button type="button" class="btn" onclick={() => act('coverage.compute', { node: n.name })}>Coverage from here</button>{/if}
      {#if mute}<!-- nothing to send with -->{:else if holds}<button type="button" class="btn" onclick={() => doit('companion.advert', { node: n.name, flood: 'true' })}>Send an advert</button>
      {:else}<button type="button" class="btn" onclick={() => doit('console.type', { node: n.name, command: 'advert' })}>Send an advert</button>{/if}
      {#if !bench && !mute}<button type="button" class="btn" onclick={() => (changing = n.name)}>Change build</button>{/if}
    </div>
    {#if !mute}<h4 class="sub">Who relayed it</h4>
    <WhoRelayed {api} node={n.name} />{/if}
    {#if !S.guided}
      <details class="adv"><summary>Advanced</summary>
        <p class="note">A test packet goes on the air from {n.name} with no firmware behind it: for who hears it and the radio model, not for MeshCore's behaviour.</p>
        <button type="button" class="btn" onclick={() => doit('sim.inject', { node: n.name })}>Put a test packet on the air</button>
      </details>
    {/if}
  {:else if S.ntab === 'Messages'}
    {#if !comp?.connected}
      <p class="plain">{n.state === 'running' ? 'Nothing is holding this node\'s companion port yet.' : `${n.name} is not running: its chat opens once it is.`}</p>
      <button type="button" class="btn" onclick={() => doit('companion.connect', { node: n.name })}>Open its chat</button>
    {:else if !comp.ready}
      <p class="plain" role="status">{n.state === 'running' ? `${n.name}'s firmware has not answered on this link yet. After a build change it reconnects by itself; if this stays, reopen it.` : `${n.name} is not running, so nothing can answer on this link.`}</p>
      <button type="button" class="btn" onclick={() => doit('companion.reconnect', { node: n.name })}>Reconnect</button>
    {:else if gear}
      <CompanionSettings node={n.name} tx={txOf} {api} onclose={() => (gear = false)} />
    {:else}
      <div class="chans">{#each chans as x}<button type="button" aria-pressed={to === String(x.i)} onclick={() => (to = String(x.i))}>{x.c}</button>{/each}{#if dms.length || names.length}<button type="button" aria-pressed={to === 'dm'} onclick={() => (to = 'dm')}>Direct</button>{/if}<button type="button" onclick={() => more('companion.add_channel', { node: n.name })}>+ channel</button><button type="button" class="gear" aria-label="Settings, as the phone sets them" title="Settings, as the phone sets them" onclick={() => (gear = true)}>⚙</button></div>
      <div class="inbox">
        {#each to === 'dm' ? dms : (comp.msgs ?? []).filter(m => m.ch === Number(to)) as m}
          <div class="m" class:out={m.mine}><small>{m.mine ? (to === 'dm' ? `You to ${m.to}` : 'You') : m.from} · {m.at}{m.mine && to === 'dm' ? (m.delivered ? ' · delivered ✓' : ' · sent') : ''}{!m.mine && m.hops > 0 ? ` · ${m.hops} ${m.hops === 1 ? 'hop' : 'hops'}` : ''}{!m.mine && m.snr ? ` · ${m.snr} dB SNR` : ''}</small><span>{m.text}</span></div>
        {:else}<p class="note">{to === 'dm' ? 'No direct messages yet.' : 'Nothing on this channel yet.'}</p>{/each}
      </div>
      <form class="send" onsubmit={send}>{#if to === 'dm'}<label class="to">To<select bind:value={dmTo} aria-label="Send to">{#each names as c}<option>{c}</option>{:else}<option value="">no contacts yet</option>{/each}</select></label>{/if}<div class="row"><input bind:value={text} placeholder="Message {to === 'dm' ? dmTo || 'a contact' : chans.find(x => String(x.i) === to)?.c ?? 'channel ' + to}…" aria-label="Message" /><button type="submit" class="btn" disabled={!text.trim() || (to === 'dm' && !dmTo)}>Send</button></div>{#if last}<p class="result">{last}</p>{/if}</form>
      <div class="row2"><label>Scope<input value={comp.scope} list="scopes-{n.name}" placeholder="Unscoped" title="The region its messages are sent to. Only repeaters in that region pass them on; empty is no region, which any repeater passes on." onchange={e => doit('companion.scope', { node: n.name, scope: e.currentTarget.value.trim() })} /><datalist id="scopes-{n.name}">{#each scopes as s}<option value={s}></option>{/each}</datalist></label>
        <button type="button" class="btn ghost" onclick={() => doit('companion.refresh', { node: n.name })}>Refresh contacts</button></div>
    {/if}
  {:else if S.ntab === 'Radio'}
    <NodeRadio node={n.name} {api} playing={bench ? !!BV.view?.playing : S.playing} adoptable={!!comp?.connected && !!comp.ready} />
    <div class="btns"><button type="button" class="btn" onclick={() => more('radio.preset', { node: n.name })}>Change preset</button>{#if !bench}<button type="button" class="btn" onclick={() => act('node.aim', { node: n.name })}>Aim antenna</button><button type="button" class="btn" onclick={() => act('node.truerf', { node: n.name })}>Detailed physics here</button>{/if}</div>
    {#if !bench}
      <button type="button" class="link" onclick={strongest}>Its strongest link, in decibels</button>
      {#each (D.view?.budgets ?? []).filter(b => b.From === n.name || b.To === n.name) as bd, i}<details open={i === 0}><summary>{bd.From} to {bd.To}</summary><dl class="kv">{#each bd.Terms ?? [] as t}<dt>{t.Name}</dt><dd>{t.DB > 0 ? '+' : ''}{db(t.DB)} dB</dd>{/each}<dt><b>To spare</b></dt><dd><b>{db(bd.MarginDB)} dB</b></dd></dl></details>{/each}
      <NodeAir node={n.name} />
    {/if}
    {#if bench}<p class="note">On a breadboard each link's loss is set by hand, so antenna and height do not apply.</p>{/if}
  {:else if S.ntab === 'Console'}
    <div class="chans"><button type="button" aria-pressed={!out} onclick={() => (out = false)}>Console</button><button type="button" aria-pressed={out} onclick={() => (out = true)}>Output</button></div>
    {#if out}<NodeOutput node={n.name} {api} />
    {:else}
      {@render unsaved()}
      <pre class="con">{consoleLines.slice(-40).join('\n') || 'Nothing said yet.'}</pre>
      {#if admins.length}
        <label class="via">Typed <select bind:value={via} aria-label="Where the command is typed"><option value="">at its own serial port</option>{#each admins as c}<option value={c}>over the air from {c}</option>{/each}</select></label>
      {/if}
      <input class="cmd" aria-label="Command" placeholder={via ? `A command for ${n.name}, sent from ${via}, then Enter` : 'Type a MeshCore command, then Enter'} onkeydown={e => { if (e.key === 'Enter') { const el = e.currentTarget as HTMLInputElement; command(el.value); el.value = ''; } }} />
      {#if via}<p class="note">Goes as a remote-admin message, as a phone administers a repeater it cannot plug into; the answer comes back in {via}'s chat. {via} needs {n.name} among its contacts, from an advert it heard, and an admin login on it first.</p>{/if}
    {/if}
  {:else if S.ntab === 'Power'}
    {@render power?.()}
    {#if !bench}<PowerYear node={n.name} />{/if}
  {:else if S.ntab === 'Connect'}
    {#if !bench}<NodeApps node={n.name} />{/if}
    <p class="plain">Let a real MeshCore app talk to this node. A phone app is not a node of its own: it attaches to a companion like this one, over Bluetooth, Wi-Fi or USB.</p>
    <div class="kits">
      <button type="button" class="kit" onclick={() => doit('bench.serve', { node: n.name, kind: 'ble' })}><b>Phone, over Bluetooth</b><span>{comp?.serving?.startsWith('ble ') ? `In the app's device list as ${comp.serving.slice(4)}` : "Advertised on this computer's own Bluetooth"}</span></button>
      <button type="button" class="kit" onclick={() => doit('bench.serve', { node: n.name, kind: 'tcp' })}><b>Phone or computer, over Wi-Fi</b><span>{comp?.serving?.startsWith('tcp ') ? comp.serving.slice(4) : 'A TCP port on this machine'}</span></button>
      <button type="button" class="kit" onclick={() => doit('bench.serve', { node: n.name, kind: 'usb' })}><b>Computer, plugged in over USB</b><span>A USB serial device, as a board on a cable: browsers and flashers see it</span></button>
      {#if !WINDOWS}<button type="button" class="kit" onclick={() => doit('bench.serve', { node: n.name, kind: 'serial' })}><b>Computer, over a serial port</b><span>A virtual serial port, for desktop apps (not browsers)</span></button>{/if}
    </div>
    {#if comp?.serving?.startsWith('tcp ')}<LanAccess {api} />{/if}
    <BoardBluetooth node={n.name} {api} />
    <BoardWiFi node={n.name} {api} />
    <UsbPlug node={n.name} {api} />
  {:else if S.ntab === 'Device'}
    <div class="dev" class:bare={n.emulated}>{#if !n.emulated}<div class="scr"><b>{n.name.slice(0, 20)}</b><span>{n.version}</span><span>{n.board}</span></div>{/if}<div class="btns"><button type="button" class="btn" onclick={() => doit('board.reset', { node: n.name })}>Reset</button>{#if n.emulated}<button type="button" class="btn" title="Its screen, buttons and wiring in a window of their own, beside the log" onclick={() => doit('node.boardview', { node: n.name })}>Open in its own window</button>{/if}</div></div>
    {#if !n.emulated}<p class="note">Built for this computer, it has no screen. Run it on a real board, emulated, to see the one it draws.</p>{/if}
    {#if there}<NodeDevice node={n.name} {api} board={n.board ?? ''} full={!S.guided} emulated={!!n.emulated} running={n.state === 'running'} />{:else}<p class="note">Being put on the bench…</p>{/if}
  {:else}
    <div class="vlist">{#if !solo}<button type="button" onclick={() => (bench ? B.OpenBenchNode(n.name, 'node') : B.OpenWindow(n.name, 'node'))}>Open in its own window<code>for a second screen</code></button>{/if}{#each ['node.stop', 'node.start', 'node.wipe', 'node.debug', 'nodes.delete'] as v}<button type="button" onclick={() => more(v, { node: n.name })}>{label(v)}<code>{v}</code></button>{/each}{#each [['Card in the slot', 'node.card', 'Device'], ['What it is told at boot', 'node.provisioning', 'Device'], ['Waterfall and SDR', 'waterfall.capture', 'Radio']] as [t, v, to]}<button type="button" onclick={() => (S.ntab = to)}>{t}<code>{v}</code></button>{/each}</div>
  {/if}
</div>

{#if changing}<ChangeBuild node={changing} unsaved={n.unsaved ?? []} onclose={() => (changing = '')} onsave={() => command('region save')} />{/if}

<style>
  .sub{font:600 13px var(--body);color:var(--dim);margin:14px 0 2px}
  /* Never squeezed by a tall tab below it, and kept in view while it scrolls. */
  .tabs{display:flex;gap:2px;padding:4px 10px 0;border-bottom:1px solid var(--line);flex-wrap:wrap;row-gap:0;flex-shrink:0;position:sticky;top:0;z-index:2;background:var(--s1)}
  .tabs button{flex:none;border:0;background:none;color:var(--dim);padding:7px 9px;font-size:13px;border-bottom:2px solid transparent}
  .tabs button[aria-pressed=true]{color:var(--ink);border-bottom-color:var(--crest)}
  .pad{padding:14px 16px;display:flex;flex-direction:column;gap:12px}
  .plain{margin:0;font-size:min(14px,var(--ctl))}
  .keep{display:flex;flex-wrap:wrap;gap:6px 8px;align-items:center;margin:8px 0;padding:8px 10px;border:1px solid var(--line);border-left:3px solid var(--warn);border-radius:min(6px,var(--round));font-size:12.5px}
  .keep b{width:100%}.keep span{width:100%;color:var(--dim);font-family:var(--mono);font-size:11.5px}
  .kv{display:grid;grid-template-columns:auto 1fr;gap:4px 14px;font-size:13px;margin:0}
  .kv dt{color:var(--dim)}.kv dd{margin:0;text-align:right;font-family:var(--mono);font-size:12px}
  .via{display:flex;gap:6px;align-items:center;font-size:12.5px;color:var(--dim);margin:6px 0}.via select{flex:1;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;color:var(--ink)}
  .link{border:0;background:none;color:var(--dim);text-decoration:underline;padding:0;margin:8px 0 4px;font-size:12.5px}
  .adv{margin-top:12px;font-size:13px}.adv summary{color:var(--dim);cursor:pointer}.adv .note{margin:6px 0;color:var(--faint)}
  .send{display:flex;flex-direction:column;gap:6px;background:var(--s2);border:1px solid var(--line);border-radius:min(10px,var(--round));padding:8px}
  .row{display:flex;gap:6px}
  .send input,.send select,.cmd,.row2 input{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:7px 10px;font-size:min(14px,var(--ctl));min-height:min(36px,var(--row));color:var(--ink)}
  .send input:focus,.cmd:focus{border-color:var(--crest);outline:none}
  .result{margin:0;font-size:12.5px;color:var(--dim)}
  .chans{display:flex;gap:4px;flex-wrap:wrap}
  .chans button{border:1px solid var(--line);background:var(--s2);border-radius:min(999px,var(--round));padding:3px 10px;font-size:12.5px;color:var(--dim)}
  .chans button[aria-pressed=true]{color:var(--ink);border-color:var(--crest)}
  .inbox{display:flex;flex-direction:column;gap:6px;max-height:260px;overflow:auto}
  .m{align-self:flex-start;max-width:88%;background:var(--s2);border:1px solid var(--line);border-radius:10px 10px 10px 3px;padding:6px 10px;display:flex;flex-direction:column}
  .m.out{align-self:flex-end;background:var(--tint);border-color:var(--edge);border-radius:10px 10px 3px 10px}
  .m small{color:var(--faint);font-size:11px}
  .row2{display:flex;gap:8px;align-items:center}.row2 label{display:flex;gap:6px;align-items:center;color:var(--dim);font-size:13px}
  .con{margin:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:10px;font:12px/1.5 var(--mono);color:var(--dim);white-space:pre-wrap}
  .bar{display:grid;grid-template-columns:90px 1fr 44px;gap:8px;align-items:center;font-size:12.5px}
  .bar span{color:var(--dim)}.bar i{height:10px;border-radius:2px;display:block}.bar b{font:400 12px var(--mono);text-align:right}
  .kits{display:grid;gap:6px}
  .kit{display:flex;flex-direction:column;text-align:left;border:1px solid var(--line);background:var(--s2);border-radius:min(10px,var(--round));padding:10px 12px}
  .kit:hover{border-color:var(--edge)}.kit b{font-weight:600}.kit span{color:var(--dim);font-size:12.5px}
  .vlist{display:flex;flex-direction:column;gap:4px}
  .vlist button{display:flex;justify-content:space-between;align-items:center;gap:8px;border:1px solid var(--line);background:var(--s2);border-radius:min(8px,var(--round));padding:8px 10px;text-align:left}
  .vlist button:hover{border-color:var(--crest)}.vlist code{color:var(--faint);font-size:11px}
  .dev{display:flex;flex-direction:column;gap:8px;align-items:center;background:var(--s2);border:1px solid var(--line2);border-radius:min(22px,var(--round));padding:16px}
  .dev.bare{border:0;background:none;padding:0;align-items:flex-start}
  .scr{width:100%;background:#050409;border:1px solid var(--line);border-radius:min(6px,var(--round));padding:10px;display:flex;flex-direction:column;font:12px/1.6 var(--mono);color:var(--dim)}
  .scr b{color:var(--crest);font-weight:400}
  .gear{margin-left:auto}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;text-align:left}
.to{display:flex;gap:6px;align-items:center;font-size:12px;margin-bottom:6px}.to select{flex:1}
</style>
