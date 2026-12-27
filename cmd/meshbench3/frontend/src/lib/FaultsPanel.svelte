<script lang="ts">
  // What firmware does with something it should never have been given, named
  // by what is being tested rather than by the verb. The commonest test comes
  // first, and its packet is one the run already heard, so nobody has to type
  // hex unless they want to.
  import { place } from './placenode.svelte';
  import { B } from './api';
  import { D, ensureReady, toast } from './store.svelte';
  import Fix from './Fix.svelte';
  import { clock } from './files.svelte';
  import { whyNoFirmware } from './parts.svelte';

  let why = $state('');
  const running = $derived(D.nodes.filter(n => n.state === 'running').map(n => n.name));
  const connected = $derived(D.comps.filter(c => c.connected).map(c => c.node));
  const anyComp = $derived(D.nodes.find(n => n.kind === 'companion')?.name ?? '');
  // The transmissions the run still remembers, newest first, one per packet.
  const sent = $derived.by(() => {
    const seen = new Set<number>(), out: { id: number; at: number; label: string }[] = [];
    for (const e of [...(D.events ?? [])].reverse()) {
      if (e.class !== 'sent' || !e.packet || seen.has(e.packet)) continue;
      seen.add(e.packet);
      out.push({ id: e.packet, at: e.at, label: `From ${e.from} at ${clock(e.at / 1000)}${e.detail ? ` · ${e.detail}` : ''}` });
      if (out.length >= 20) break;
    }
    return out;
  });

  let rxNode = $state(''), pkt = $state(0), paste = $state(false), hex = $state(''), as = $state('crc_error');
  let rawNode = $state(''), bytes = $state('');
  $effect(() => { if (!running.includes(rxNode)) rxNode = running[0] ?? ''; });
  $effect(() => { if (!running.length) whyNoFirmware(!!D.view?.playing).then(w => (why = w)); });
  $effect(() => { if (!sent.some(s => s.id === pkt)) pkt = sent[0]?.id ?? 0; });
  $effect(() => { if (!connected.includes(rawNode)) rawNode = connected[0] ?? ''; });

  const AS: [string, string][] = [['ok', 'Fine'], ['crc_error', 'Bad checksum'], ['header_error', 'Bad header'], ['no_crc', 'No checksum']];
  const parsed = $derived(bytes.trim() ? bytes.trim().split(/[\s,]+/).map(x => parseInt(x.replace(/^0x/i, ''), 16)) : []);
  const badBytes = $derived(parsed.some(x => isNaN(x) || x < 0 || x > 255));

  // A packet's bytes come with it once it is open in the Packet tab, which
  // also shows what is about to be delivered.
  async function frameOf(id: number): Promise<string> {
    const at = sent.find(x => x.id === id)?.at;
    const r = await B.Do('packet.open', { id: String(id) });
    if (!r.ok) { toast(r.said); return ''; }
    for (let t = 0; t < 30; t++) {
      const p = D.view?.packet as any;
      if ((p?.MessageID === id || (at !== undefined && p?.AtMs === at)) && p.Raw) return Array.from(atob(p.Raw), c => c.charCodeAt(0).toString(16).padStart(2, '0')).join('');
      await new Promise(res => setTimeout(res, 100));
    }
    toast('That packet has left the event log; paste its bytes instead');
    return '';
  }
  async function deliver() {
    const frame = paste ? hex.replace(/[^0-9a-f]/gi, '') : await frameOf(pkt);
    if (!frame) return;
    const r = await B.Do('radio.deliver', { node: rxNode, hex: frame, as });
    const v = r.value as any;
    toast(!r.ok ? r.said : v?.delivered === false ? `${rxNode}'s radio does not read that kind of reception` : `Delivered to ${rxNode}`);
    counted = ''; given = r.ok && v?.delivered !== false ? rxNode : '';
  }
  // A repeater says nothing about a packet it threw away until it is asked,
  // so its own count is one press away. A companion's port carries no text.
  let given = $state(''), counted = $state('');
  const asks = $derived(!!given && given === rxNode && D.nodes.find(n => n.name === given)?.kind !== 'companion');
  async function count() {
    const node = given, before = counted;
    const r = await B.Do('console.type', { node, command: 'stats-packets' });
    if (!r.ok) { toast(r.said); return; }
    for (let t = 0; t < 10 && counted === before; t++) {
      await new Promise(res => setTimeout(res, 200));
      const tail = ((await B.Do('console.read', { node })).value as { tail?: string[] })?.tail ?? [];
      const asked = tail.findLastIndex(l => l.trimEnd().endsWith('> stats-packets'));
      counted = tail.slice(asked + 1).find(l => l.includes('-> '))?.split('-> ')[1] ?? before;
    }
    if (counted === before) toast(D.view?.playing ? `${node} has not answered; its Console has the whole conversation` : 'The firmware answers when the run moves. Press Play.');
  }
  // What the firmware answered. It answers once the run has moved, so a paused
  // run is told that rather than left waiting.
  type Reply = { answered: boolean; name?: string; ok?: boolean; error?: string; bytes?: number[] };
  let reply = $state<Reply | null>(null), waiting = $state(0);
  const hexOf = (b?: number[]) => (b ?? []).map(x => x.toString(16).padStart(2, '0')).join(' ');
  async function listen(node: string) {
    const mine = ++waiting;
    reply = { answered: false };
    while (mine === waiting) {
      const r = await B.Do('companion.raw_reply', { node });
      if (mine !== waiting) return;
      if (!r.ok) { reply = null; return; }
      reply = r.value as Reply;
      if (reply.answered) return;
      await new Promise(res => setTimeout(res, 500));
    }
  }
  $effect(() => () => { waiting++; });
  async function sendRaw() {
    const r = await B.Do('companion.raw', { node: rawNode, bytes: JSON.stringify(parsed) });
    toast(r.ok ? `Sent ${(r.value as any)?.sent_bytes ?? parsed.length} bytes to ${rawNode}` : r.said);
    if (r.ok) listen(rawNode);
  }
  async function start() { if (await ensureReady(B)) toast((await B.Do('firmware.start', {})).said); }
  async function stray() { toast((await B.Do('bench.stray', {})).said); }
</script>

<div class="card">
  <b title="A repeater counts what it threw away as recv_errors.">Bad packet to a radio</b>
  <p class="d tell">Tests the firmware's receive path. No channel decides anything: the frame goes straight to the node's radio.</p>
  {#if !running.length}
    <Fix status="No node is running" {why} word="Start" verb="firmware.start" go={start} />
  {:else}
    <label class="row"><span class="n">Node</span><select bind:value={rxNode}>{#each running as n}<option>{n}</option>{/each}</select></label>
    {#if paste}
      <input class="mono" bind:value={hex} placeholder="Frame as hex, header first" aria-label="Frame as hex" />
      <button type="button" class="lnk" onclick={() => (paste = false)}>Pick a packet the run heard instead</button>
    {:else if sent.length}
      <label class="row"><span class="n">Packet</span><select bind:value={pkt}>{#each sent as s (s.id)}<option value={s.id}>{s.label}</option>{/each}</select></label>
      <button type="button" class="lnk" onclick={() => (paste = true)}>Paste bytes instead</button>
    {:else}
      <p class="why">Nothing has been sent yet to pick from. Let the run play for a moment, or <button type="button" class="lnk" onclick={() => (paste = true)}>paste bytes</button>.</p>
    {/if}
    <div class="seg" role="group" aria-label="How it arrives">{#each AS as [k, l]}<button type="button" aria-pressed={as === k} onclick={() => (as = k)}>{l}</button>{/each}</div>
    <button type="button" class="btn pri" style="justify-self:start" disabled={paste ? !hex.trim() : !pkt} onclick={deliver}>Deliver</button>
    {#if asks}<button type="button" class="btn" style="justify-self:start" title="Types stats-packets at its console. recv_errors is what it could not read." data-verb="console.type" onclick={count}>Ask its counts</button>{/if}
    {#if asks && counted}<code class="mono" role="status">{counted}</code>{/if}
  {/if}
</div>

<div class="card">
  <b>Bytes to a companion</b>
  <p class="d tell">Puts them on the companion port, as if an app had sent them. The first byte is the command; the framing round it is added.</p>
  {#if !connected.length}
    {#if anyComp}<Fix status="No companion connected" why="An app has to hold {anyComp}'s companion port, as a phone would." icon="links" word="Connect" verb="companion.connect" go={async () => toast((await B.Do('companion.connect', { node: anyComp })).said)} />
    {:else}<Fix status="No companion here" why="This network has no companion. Add one and it can be tested." icon="add" word="Add" verb="nodes.place" go={() => place('companion')} />{/if}
  {:else}
    <label class="row"><span class="n">Node</span><select bind:value={rawNode}>{#each connected as n}<option>{n}</option>{/each}</select></label>
    <input class="mono" bind:value={bytes} placeholder="fe 01" aria-label="Bytes, in hex" />
    <span class="n">{badBytes ? 'Each byte is two hex digits, 00 to ff' : `${parsed.length} bytes`}</span>
    <button type="button" class="btn" style="justify-self:start" disabled={!parsed.length || badBytes} onclick={sendRaw}>Send</button>
    {#if reply?.answered}
      <p class="d" role="status"><b>{reply.ok ? 'The firmware took it' : 'The firmware refused it'}</b>: {reply.error || reply.name}</p>
      <code class="mono">{hexOf(reply.bytes)}</code>
    {:else if reply}<p class="why" role="status">{D.view?.playing ? 'Waiting for the firmware to answer…' : 'The firmware answers when the run moves. Press Play.'}</p>{/if}
  {/if}
</div>

<div class="card">
  <b>Rubbish to a companion</b>
  {#if anyComp}
    <p class="d tell">A frame no app would send, to the first companion in the network: {anyComp}.</p>
    <button type="button" class="btn" style="justify-self:start" data-verb="bench.stray" onclick={stray}>Send</button>
  {:else}<Fix status="No companion here" why="This network has no companion. Add one and it can be tested." icon="add" word="Add" verb="nodes.place" go={() => place('companion')} />{/if}
</div>

<style>
  .card{border:1px solid var(--line);border-radius:min(10px,var(--round));padding:10px 12px;background:var(--s2);display:grid;gap:7px;margin:10px 0 0}
  .card b{font-weight:600}
  .d{margin:0;color:var(--dim);font-size:13px}.why{margin:0;color:var(--warn);font-size:12.5px}
  .n{color:var(--faint);font-size:12.5px}
  .card,.row{min-width:0}
  .row{display:flex;gap:8px;align-items:center}
  select,input{flex:1 1 0;width:100%;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px}
  .mono{font-family:var(--mono);font-size:12.5px;overflow-wrap:anywhere}
  .seg{display:flex;flex-wrap:wrap;background:var(--sunk);border:1px solid var(--line);border-radius:min(9px,var(--round));padding:3px;gap:2px}
  .seg button{border:0;background:none;padding:4px 9px;border-radius:min(6px,var(--round));color:var(--dim);font-size:12.5px;white-space:nowrap}
  .seg button[aria-pressed=true]{background:var(--s3);color:var(--ink)}
  .lnk{border:0;background:none;color:var(--crest);padding:0;text-decoration:underline;font-size:12.5px;justify-self:start}
</style>
