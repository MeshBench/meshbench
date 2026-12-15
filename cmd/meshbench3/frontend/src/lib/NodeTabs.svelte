<script lang="ts">
  // One node panel for every kind of bench: a node on a Field map and a node
  // on a Breadboard are the same real firmware, so they get the same tabs.
  import { S, D, run, act, toast } from './store.svelte';
  import { B } from './api';
  import type { Msg } from './bench.svelte';

  type Info = { name: string; k: string; board: string; version: string; height: number; regions: string[]; hears: number; strong: number; busy: number; state?: string };
  let { n, others, msgs, onsend, bench = false, children, power }: {
    n: Info; others: string[]; msgs: Msg[]; bench?: boolean;
    onsend: (text: string, to: string) => string | Promise<string>; children?: any; power?: any;
  } = $props();

  // A Field node is a session node: its chat, console, radio and energy are
  // what the session answers, asked for when the tab opens.
  const comp = $derived(bench ? undefined : D.comps.find(c => c.node === n.name));
  const chans = $derived(comp?.channels?.length ? comp.channels : ['Public']);
  let answer = $state<Record<string, any>>({});
  async function ask(tab: string, verb: string, params: Record<string, string>) {
    const r = await B.Do(verb, params);
    answer = { ...answer, [tab + n.name]: r.ok ? r.value : r.said };
  }
  $effect(() => {
    if (bench) return;
    const t = S.ntab, name = n.name;
    if (t === 'Console') B.WatchConsole(name); else B.WatchConsole('');
    if (t === 'Radio' && !answer['Radio' + name]) ask('Radio', 'node.radio', { node: name });
  });
  function rows(x: any): [string, string][] {
    if (x == null) return [];
    if (typeof x !== 'object') return [['', String(x)]];
    return Object.entries(x).filter(([, v]) => v !== null && typeof v !== 'object').map(([k, v]) => [k.replace(/_/g, ' '), String(v)]);
  }

  let text = $state('');
  let to = $state('Public');
  let last = $state('');
  let scope = $state('sco');
  const holds = $derived(n.k === 'c' || n.k === 's');
  const tabs = $derived(['Overview', ...(holds ? ['Messages'] : []), 'Radio', 'Console', 'Power', 'Connect', 'Device', 'More']);
  $effect(() => { if (!tabs.includes(S.ntab)) S.ntab = 'Overview'; });

  function send(e: Event) {
    e.preventDefault();
    if (!text.trim()) return;
    const t = text.trim(); text = '';
    Promise.resolve(onsend(t, to)).then(r => (last = r));
  }
  const label = (v: string) => v.replace(/^[a-z]+\./, '').replace(/_/g, ' ').replace(/^./, c => c.toUpperCase());
  const mine = $derived(msgs.filter(m => m.from === n.name || m.got.some(g => g.name === n.name) || m.to === n.name));
  const ago = (t: number) => { const s = Math.round((Date.now() - t) / 1000); return s < 60 ? `${s}s ago` : `${Math.round(s / 60)}m ago`; };
</script>

<nav class="tabs">{#each tabs as t}<button type="button" aria-pressed={S.ntab === t} onclick={() => (S.ntab = t)}>{t}</button>{/each}</nav>
<div class="pad">
  {#if S.ntab === 'Overview'}
    {@render children?.()}
    <p class="plain">Hears {n.hears} {n.hears === 1 ? 'node' : 'nodes'}{n.hears ? `, ${n.strong} of them strongly` : ''}. {#if bench}Busy {n.busy.toFixed(1)}% of the time transmitting.{:else}{n.state ? `Firmware ${n.state}.` : 'No firmware running yet: press Play.'}{/if}</p>
    <form class="send" onsubmit={send}>
      <div class="row">
        <select bind:value={to} aria-label="Send to">
          {#if bench}<option value="Public">Public channel</option><option value="#sco">#sco channel</option>
          {#each others as o}<option value={o}>Direct to {o}</option>{/each}
          {:else}{#each chans as c, i}<option value={String(i)}>{c || 'Channel ' + i}</option>{/each}{/if}
        </select>
      </div>
      <div class="row">
        <input bind:value={text} placeholder="Send a message from {n.name}…" aria-label="Message to send" />
        <button type="submit" class="btn" disabled={!text.trim()}>Send</button>
      </div>
      {#if last}<p class="result">{last}</p>{/if}
    </form>
    <dl class="kv"><dt>Board</dt><dd>{n.board}</dd><dt>Build</dt><dd>{n.version}</dd>{#if !bench}<dt>Antenna height</dt><dd>{n.height} m</dd>{/if}<dt>Regions</dt><dd>{n.regions.join(' ') || '-'}</dd></dl>
    <div class="btns">
      {#if !bench}<button type="button" class="btn" onclick={() => act('coverage.compute')}>Coverage from here</button>{/if}
      <button type="button" class="btn" onclick={() => act('companion.advert', { node: n.name })}>Send an advert</button>
      <button type="button" class="btn" onclick={() => act('node.set_firmware')}>Change build</button>
    </div>
  {:else if S.ntab === 'Messages' && !bench}
    {#if !comp?.connected}
      <p class="plain">The workbench is not holding this node's companion port yet.</p>
      <button type="button" class="btn" onclick={() => run('companion.connect', { node: n.name })}>Open its chat</button>
    {:else}
      <div class="chans">{#each chans as c, i}<button type="button" aria-pressed={to === String(i)} onclick={() => (to = String(i))}>{c || 'Channel ' + i}</button>{/each}<button type="button" onclick={() => act('companion.add_channel', { node: n.name })}>+ channel</button></div>
      <div class="inbox">
        {#each (comp.msgs ?? []).filter(m => m.ch === Number(to) || (m.ch < 0 && to === '-1')) as m}
          <div class="m" class:out={m.mine}><small>{m.mine ? 'You' : m.from} · {m.at}{m.mine ? '' : ` · ${m.hops} hops · ${m.snr} dB SNR`}</small><span>{m.text}</span></div>
        {:else}<p class="note">Nothing on this channel yet.</p>{/each}
      </div>
      <form class="send" onsubmit={send}><div class="row"><input bind:value={text} placeholder="Message {chans[Number(to)] || 'channel ' + to}…" aria-label="Message" /><button type="submit" class="btn" disabled={!text.trim()}>Send</button></div></form>
      <div class="row2"><label>Scope<select value={comp.scope} onchange={e => run('companion.scope', { node: n.name, scope: (e.currentTarget as HTMLSelectElement).value })}><option value="">Unscoped</option><option>sco</option><option>ioi</option><option>wls</option></select></label>
        <button type="button" class="btn ghost" onclick={() => run('companion.refresh', { node: n.name })}>Refresh contacts</button></div>
    {/if}
  {:else if S.ntab === 'Messages'}
    <div class="chans">{#each ['Public', '#sco', ...others.slice(0, 3)] as c}<button type="button" aria-pressed={to === c} onclick={() => (to = c)}>{c.startsWith('#') || c === 'Public' ? c : '@ ' + c}</button>{/each}<button type="button" onclick={() => act('companion.add_channel', { node: n.name })}>+ channel</button></div>
    <div class="inbox">
      {#each mine.filter(m => to === 'Public' || to.startsWith('#') ? m.to === to : m.to === to || m.from === to) as m}
        <div class="m" class:out={m.from === n.name}><small>{m.from === n.name ? 'You' : m.from} · {ago(m.at)}{m.from === n.name ? ` · reached ${m.got.length}` : ` · ${m.got.find(g => g.name === n.name)?.hops ?? '?'} hops`}</small><span>{m.text}</span></div>
      {:else}<p class="note">Nothing here yet. Send something from another node{bench ? ' on the breadboard' : ''}.</p>{/each}
    </div>
    <form class="send" onsubmit={send}><div class="row"><input bind:value={text} placeholder="Message {to}…" aria-label="Message" /><button type="submit" class="btn" disabled={!text.trim()}>Send</button></div></form>
    <div class="row2"><label>Scope<select bind:value={scope} onchange={() => run('companion.scope', { node: n.name, scope })}><option value="">Unscoped</option><option>sco</option><option>ioi</option><option>wls</option></select></label>
      <button type="button" class="btn ghost" onclick={() => act('companion.refresh', { node: n.name })}>Refresh contacts</button></div>
  {:else if S.ntab === 'Radio' && !bench}
    {@const r = rows(answer['Radio' + n.name])}
    {#if r.length}<dl class="kv">{#each r as [k, v]}<dt>{k}</dt><dd>{v}</dd>{/each}</dl>{:else}<p class="note">Asking the node…</p>{/if}
    <div class="btns"><button type="button" class="btn" onclick={() => ask('Radio', 'node.radio', { node: n.name })}>Ask again</button><button type="button" class="btn" onclick={() => act('radio.preset', { node: n.name })}>Change preset</button><button type="button" class="btn" onclick={() => act('node.aim', { node: n.name })}>Aim antenna</button><button type="button" class="btn" onclick={() => act('node.truerf', { node: n.name })}>Detailed physics here</button></div>
  {:else if S.ntab === 'Radio'}
    <dl class="kv"><dt>Frequency</dt><dd>869.618 MHz</dd><dt>Modem</dt><dd>SF8 BW62.5 CR8</dd><dt>Power</dt><dd>22 dBm</dd>{#if !bench}<dt>Antenna</dt><dd>collinear 6.15 dBi</dd>{/if}</dl>
    <div class="btns"><button type="button" class="btn" onclick={() => act('radio.preset')}>Change preset</button>{#if !bench}<button type="button" class="btn" onclick={() => act('node.aim')}>Aim antenna</button>{/if}<button type="button" class="btn" onclick={() => act('node.truerf')}>Detailed physics here</button></div>
    {#if bench}<p class="note">On a breadboard, links are set by hand, so antenna and height do not apply.</p>{/if}
  {:else if S.ntab === 'Console' && !bench}
    <pre class="con">{D.console.slice(-40).join('\n') || 'Nothing said yet.'}</pre>
    <input class="cmd" placeholder="Type a MeshCore command, then Enter" onkeydown={e => { if (e.key === 'Enter') { const el = e.currentTarget as HTMLInputElement; run('console.type', { node: n.name, command: el.value }); el.value = ''; } }} />
    <button type="button" class="lnk" onclick={() => run('node.output_window', { node: n.name })}>Full output log in its own window</button>
  {:else if S.ntab === 'Console'}
    <pre class="con">&gt; ver
{n.version}
&gt; get radio
869.618,62.5,8,8
&gt; neighbors
{others.slice(0, 3).map(o => o + ' -8.5').join('\n') || '(none)'}</pre>
    <input class="cmd" placeholder="Type a MeshCore command, then Enter" onkeydown={e => { if (e.key === 'Enter') { run('console.type', { node: n.name, command: (e.currentTarget as HTMLInputElement).value }); (e.currentTarget as HTMLInputElement).value = ''; } }} />
    <button type="button" class="lnk" onclick={() => act('node.output_window', { node: n.name })}>Full output log in its own window</button>
  {:else if S.ntab === 'Power' && !bench}
    {@const r = rows(answer['Power' + n.name])}
    <p class="plain">A year of sun and battery at this node, at the duty cycle this run measured for it.</p>
    {#if r.length}<dl class="kv">{#each r as [k, v]}<dt>{k}</dt><dd>{v}</dd>{/each}</dl>{/if}
    <button type="button" class="btn" onclick={() => ask('Power', 'node.energy', { node: n.name })}>Run the year</button>
  {:else if S.ntab === 'Power'}
    {@render power?.()}
    <p class="plain">About 149 mAh a day. Receiving is most of it; transmitting is a tenth.</p>
    {#each [['Transmitting', 14.9, '#F2651F'], ['Receiving', 127.5, '#2A9DB0'], ['Processor', 6.2, '#B49A2C'], ['Sleep', 0.4, '#5E5873']] as r}
      <div class="bar"><span>{r[0]}</span><i style:width="{(r[1] as number) / 1.3}%" style:background={r[2]}></i><b>{r[1]}</b></div>
    {/each}
    <p class="note">Sample figures. mAh per day at the duty this run measured.</p>
    <button type="button" class="btn" onclick={() => act('node.energy')}>A year on solar here</button>
  {:else if S.ntab === 'Connect'}
    <p class="plain">Let a real MeshCore app talk to this node. A phone app is not a node of its own: it attaches to a companion like this one, over Bluetooth, Wi-Fi or USB.</p>
    <div class="kits">
      <button type="button" class="kit" onclick={() => run('bench.serve', { node: n.name, kind: 'ble' })}><b>Phone, over Bluetooth</b><span>Appears as MSIM-{n.name} in the app's device list</span></button>
      <button type="button" class="kit" onclick={() => run('bench.serve', { node: n.name, kind: 'tcp' })}><b>Phone or computer, over Wi-Fi</b><span>{comp?.serving || 'A TCP port on this machine'}</span></button>
      <button type="button" class="kit" onclick={() => run('bench.serve', { node: n.name, kind: 'serial' })}><b>Computer, over USB serial</b><span>A virtual serial port</span></button>
    </div>
  {:else if S.ntab === 'Device'}
    <div class="dev"><div class="scr"><b>{n.name.slice(0, 20)}</b><span>{n.version}</span><span>{n.board}</span></div><div class="btns"><button type="button" class="btn" onclick={() => act('board.press', { node: n.name })}>User button</button><button type="button" class="btn" onclick={() => run('board.reset', { node: n.name })}>Reset</button></div></div>
    {#if !bench}<button type="button" class="btn" onclick={() => run('node.boardview', { node: n.name })}>Open the board view</button>{/if}
    <p class="note">Emulated boards show their real screen in the board view; native builds have no screen.</p>
  {:else}
    <div class="vlist">{#each ['node.stop', 'node.start', 'node.wipe', 'node.card', 'node.debug', 'node.window', 'sdr.serve', 'waterfall.capture', 'node.provisioning', 'nodes.delete'] as v}<button type="button" onclick={() => act(v, { node: n.name })}>{label(v)}<code>{v}</code></button>{/each}</div>
  {/if}
</div>

<style>
  .tabs{display:flex;gap:2px;padding:4px 10px 0;border-bottom:1px solid var(--line);overflow-x:auto}
  .tabs button{flex:none;border:0;background:none;color:var(--dim);padding:7px 9px;font-size:13px;border-bottom:2px solid transparent}
  .tabs button[aria-pressed=true]{color:var(--ink);border-bottom-color:var(--crest)}
  .pad{padding:14px 16px;display:flex;flex-direction:column;gap:12px}
  .plain{margin:0;font-size:14px}
  .kv{display:grid;grid-template-columns:auto 1fr;gap:4px 14px;font-size:13px;margin:0}
  .kv dt{color:var(--dim)}.kv dd{margin:0;text-align:right;font-family:var(--mono);font-size:12px}
  .send{display:flex;flex-direction:column;gap:6px;background:var(--s2);border:1px solid var(--line);border-radius:10px;padding:8px}
  .row{display:flex;gap:6px}
  .send input,.send select,.cmd,.row2 select{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:7px 10px;font-size:14px;min-height:36px;color:var(--ink)}
  .send input:focus,.cmd:focus{border-color:var(--crest);outline:none}
  .result{margin:0;font-size:12.5px;color:var(--dim)}
  .chans{display:flex;gap:4px;flex-wrap:wrap}
  .chans button{border:1px solid var(--line);background:var(--s2);border-radius:999px;padding:3px 10px;font-size:12.5px;color:var(--dim)}
  .chans button[aria-pressed=true]{color:var(--ink);border-color:var(--crest)}
  .inbox{display:flex;flex-direction:column;gap:6px;max-height:260px;overflow:auto}
  .m{align-self:flex-start;max-width:88%;background:var(--s2);border:1px solid var(--line);border-radius:10px 10px 10px 3px;padding:6px 10px;display:flex;flex-direction:column}
  .m.out{align-self:flex-end;background:#251d4a;border-color:#3a2f70;border-radius:10px 10px 3px 10px}
  .m small{color:var(--faint);font-size:11px}
  .row2{display:flex;gap:8px;align-items:center}.row2 label{display:flex;gap:6px;align-items:center;color:var(--dim);font-size:13px}
  .con{margin:0;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:10px;font:12px/1.5 var(--mono);color:var(--dim);white-space:pre-wrap}
  .bar{display:grid;grid-template-columns:90px 1fr 44px;gap:8px;align-items:center;font-size:12.5px}
  .bar span{color:var(--dim)}.bar i{height:10px;border-radius:2px;display:block}.bar b{font:400 12px var(--mono);text-align:right}
  .kits{display:grid;gap:6px}
  .kit{display:flex;flex-direction:column;text-align:left;border:1px solid var(--line);background:var(--s2);border-radius:10px;padding:10px 12px}
  .kit:hover{border-color:#4a4370}.kit b{font-weight:600}.kit span{color:var(--dim);font-size:12.5px}
  .vlist{display:flex;flex-direction:column;gap:4px}
  .vlist button{display:flex;justify-content:space-between;align-items:center;gap:8px;border:1px solid var(--line);background:var(--s2);border-radius:8px;padding:8px 10px;text-align:left}
  .vlist button:hover{border-color:var(--crest)}.vlist code{color:var(--faint);font-size:11px}
  .dev{display:flex;flex-direction:column;gap:8px;align-items:center;background:var(--s2);border:1px solid var(--line2);border-radius:22px;padding:16px}
  .scr{width:100%;background:#050409;border:1px solid var(--line);border-radius:6px;padding:10px;display:flex;flex-direction:column;font:12px/1.6 var(--mono);color:var(--dim)}
  .scr b{color:var(--crest);font-weight:400}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;text-align:left}
</style>
