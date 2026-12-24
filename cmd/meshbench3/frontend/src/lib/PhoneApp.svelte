<script lang="ts">
  // The phone on a companion, working: its chats, its contacts and its
  // composer, each the companion protocol through the session's own verbs -
  // what the MeshCore app does over Bluetooth, done here so it runs wherever
  // MeshBench does. Nothing is drawn that the node has not said.
  import { BB } from './api';
  import { within } from './hand';
  import { BV, bringUp } from './board.svelte';

  let { node, onclose }: { node: string; onclose: () => void } = $props();
  const comp = $derived(BV.comps.find(c => c.node === node));
  type Open = { ch: number } | { dm: string };
  let tab = $state<'chats' | 'contacts'>('chats'), open = $state<Open | null>(null);
  let text = $state(''), said = $state(''), busy = $state(false), waking = $state('');
  // Where the phone sits, dragged by its top bar so it never has to cover the
  // node it belongs to; null is its starting place at the bench's right.
  let at = $state<{ x: number; y: number } | null>(null), grab: { dx: number; dy: number } | null = null;
  function down(e: PointerEvent) {
    if ((e.target as HTMLElement).closest('button')) return;
    const r = (e.currentTarget as HTMLElement).closest('.phone')!.getBoundingClientRect(), o = (e.currentTarget as HTMLElement).closest('.phone')!.parentElement!.getBoundingClientRect();
    at ??= { x: r.left - o.left, y: r.top - o.top };
    grab = { dx: e.clientX - at.x, dy: e.clientY - at.y };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  }
  // Kept where its bar can be taken hold of again and its × pressed.
  function move(e: PointerEvent) {
    if (!grab) return;
    const ph = (e.currentTarget as HTMLElement).closest<HTMLElement>('.phone')!, o = ph.parentElement!;
    at = { x: within(e.clientX - grab.dx, 0, o.clientWidth - ph.offsetWidth), y: within(e.clientY - grab.dy, 0, o.clientHeight - 48) };
  }

  const chans = $derived((comp?.channels ?? []).map((c, i) => ({ i, c: c || (i === 0 ? 'Public' : '') })).filter(x => x.c && !/^channel \d+$/i.test(x.c)));
  const msgs = $derived(comp?.msgs ?? []);
  const peer = (m: (typeof msgs)[number]) => (m.mine ? m.to ?? '' : m.from);
  const threads = $derived([...new Set(msgs.filter(m => m.ch < 0).map(peer).filter(Boolean))]);
  const inOpen = $derived(!open ? [] : 'ch' in open ? msgs.filter(m => m.ch === (open as { ch: number }).ch) : msgs.filter(m => m.ch < 0 && peer(m) === (open as { dm: string }).dm));
  const title = $derived(!open ? '' : 'ch' in open ? chans.find(x => x.i === (open as { ch: number }).ch)?.c ?? `Channel ${open.ch}` : open.dm);
  const last = (ms: typeof msgs) => ms[ms.length - 1];

  // Opening the phone is pairing it: the run plays and the companion port
  // is held, as the app connecting over Bluetooth would do.
  $effect(() => {
    if (comp?.connected && comp.ready) return;
    waking = `Connecting to ${node}…`;
    bringUp(node).then(why => (waking = why));
  });

  async function go(verb: string, params: Record<string, unknown>) {
    busy = true; said = '';
    try {
      const why = await bringUp(node);
      if (why) { said = why; return false; }
      const r = await BB.Do(verb, { node, ...params });
      if (!r.ok) said = r.said;
      return r.ok;
    } finally { busy = false; }
  }
  async function send(e: Event) {
    e.preventDefault();
    const t = text.trim();
    if (!t || !open) return;
    if (await go('ch' in open ? 'companion.send' : 'companion.dm', 'ch' in open ? { text: t, channel: open.ch } : { to: open.dm, text: t })) text = '';
  }
  function show(o: Open) {
    open = o; said = '';
    if ('ch' in o) BB.Do('companion.read', { node, channel: o.ch });
  }
</script>

<div class="phone" role="dialog" aria-label="Phone app on {node}" style={at ? `left:${at.x}px;top:${at.y}px;right:auto` : ''}>
  <div class="bar" role="toolbar" tabindex="-1" aria-label="Phone title bar, drag to move" onpointerdown={down} onpointermove={move} onpointerup={() => (grab = null)} onpointercancel={() => (grab = null)} title="Drag to move the phone">
    {#if open}<button type="button" class="ic" aria-label="Back" onclick={() => (open = null)}>‹</button>{/if}
    <span class="t"><b>{open ? title : tab === 'chats' ? 'Chats' : 'Contacts'}</b><small>{node}'s phone, over Bluetooth</small></span>
    <button type="button" class="ic" aria-label="Put the phone away" onclick={onclose}>×</button>
  </div>
  {#if waking}<p class="wake">{waking}</p>{/if}

  {#if open}
    <div class="conv">
      {#each inOpen as m}
        <div class="m" class:me={m.mine}>
          {#if !m.mine && 'ch' in open}<small>{m.from}</small>{/if}
          <span>{m.text}</span>
          <small class="meta">{m.at}{!m.mine && m.hops > 0 ? ` · ${m.hops} ${m.hops === 1 ? 'hop' : 'hops'}` : ''}{!m.mine && m.snr ? ` · ${m.snr} dB` : ''}{m.mine && m.ch < 0 ? (m.delivered ? ' · delivered ✓' : ' · sent') : ''}</small>
        </div>
      {:else}<p class="none">{'ch' in open ? 'Nothing on this channel yet.' : `No messages with ${open.dm} yet.`}</p>{/each}
    </div>
    <form class="send" onsubmit={send}>
      <input bind:value={text} placeholder="Message {title}…" aria-label="Message {title}" />
      <button type="submit" disabled={busy || !text.trim()}>Send</button>
    </form>
  {:else if tab === 'chats'}
    <div class="list">
      {#each chans as x}
        {@const l = last(msgs.filter(m => m.ch === x.i))}
        <button type="button" class="row" onclick={() => show({ ch: x.i })}><i class="av ch">#</i><span><b>{x.c}</b><small>{l ? `${l.mine ? 'You' : l.from}: ${l.text}` : 'No messages yet'}</small></span></button>
      {/each}
      {#each threads as t}
        {@const l = last(msgs.filter(m => m.ch < 0 && peer(m) === t))}
        <button type="button" class="row" onclick={() => show({ dm: t })}><i class="av">{t.slice(0, 1)}</i><span><b>{t}</b><small>{l ? `${l.mine ? 'You: ' : ''}${l.text}` : ''}</small></span></button>
      {/each}
      {#if !chans.length && !threads.length}<p class="none">{comp?.connected ? 'No channels yet.' : 'Not connected yet.'}</p>{/if}
    </div>
  {:else}
    <div class="list">
      {#each comp?.contacts ?? [] as c}
        <button type="button" class="row" onclick={() => show({ dm: c.name })}><i class="av">{c.name.slice(0, 1)}</i><span><b>{c.name}</b><small>{c.hops < 0 ? 'route unknown' : c.hops === 0 ? 'direct' : `${c.hops} ${c.hops === 1 ? 'hop' : 'hops'}`}{c.seen ? ` · heard ${c.seen}` : ''}</small></span></button>
      {:else}<p class="none">No contacts yet. A node becomes a contact when its advert is heard: send yours, and ask the others to send theirs.</p>{/each}
    </div>
    <div class="acts">
      <button type="button" disabled={busy} onclick={() => go('companion.advert', { flood: true })} title="Repeaters carry it on">Advert (flood)</button>
      <button type="button" disabled={busy} onclick={() => go('companion.advert', { flood: false })} title="Only nodes in range hear it">Zero hop</button>
      <button type="button" disabled={busy} onclick={() => go('companion.refresh', {})}>Refresh</button>
    </div>
  {/if}
  {#if said}<p class="said">{said}</p>{/if}
  {#if !open}
    <nav class="tabs"><button type="button" aria-pressed={tab === 'chats'} onclick={() => (tab = 'chats')}>Chats</button><button type="button" aria-pressed={tab === 'contacts'} onclick={() => (tab = 'contacts')}>Contacts</button></nav>
  {/if}
</div>

<style>
  .phone{position:absolute;right:16px;top:56px;width:300px;height:560px;display:flex;flex-direction:column;background:#f5f4f8;color:#1a1826;border:8px solid #101015;border-radius:28px;box-shadow:0 18px 40px rgba(0,0,0,.55);overflow:hidden;z-index:30;font-family:Inter,sans-serif}
  .bar{display:flex;align-items:center;gap:6px;padding:12px 10px;background:#5B3BD6;color:#fff}
  .bar{cursor:grab;touch-action:none}.t{flex:1;min-width:0;display:flex;flex-direction:column}.t b{font-size:15px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.t small{color:#d8ccff;font-size:11px}
  .ic{background:none;border:0;color:#fff;font-size:22px;line-height:1;min-width:32px;min-height:32px;cursor:pointer}
  .wake,.said{margin:0;padding:6px 12px;font-size:12px;background:#fff4d6;color:#5a4400}.said{background:#ffe1e1;color:#7a1010}
  .list,.conv{flex:1;overflow:auto;padding:6px 0}
  .row{display:flex;gap:10px;align-items:center;width:100%;padding:9px 12px;background:none;border:0;border-bottom:1px solid #e6e3ee;text-align:left;cursor:pointer;color:inherit;min-height:52px}
  .row span{display:flex;flex-direction:column;min-width:0}.row b{font-size:14px}.row small{font-size:12px;color:#6b6780;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .av{flex:none;width:34px;height:34px;border-radius:50%;background:#ded6ff;color:#3b2a8f;display:grid;place-items:center;font-style:normal;font-weight:600}.av.ch{background:#5B3BD6;color:#fff}
  .conv{display:flex;flex-direction:column;gap:6px;padding:10px}
  .m{max-width:80%;align-self:flex-start;background:#e2dfec;border-radius:12px;padding:6px 10px;display:flex;flex-direction:column;gap:2px}
  .m.me{align-self:flex-end;background:#7C5CFF;color:#fff}.m small{font-size:11px;color:#6b6780}.m.me small{color:#e4dcff}.m span{font-size:14px;overflow-wrap:anywhere}
  .none{color:#6b6780;font-size:13px;padding:12px;margin:0}
  .send{display:flex;gap:6px;padding:8px;border-top:1px solid #e6e3ee;background:#fff}
  .send input{flex:1;min-width:0;border:1px solid #d8d4e4;border-radius:18px;padding:8px 12px;font-size:14px;color:#1a1826;background:#fff}
  .send button,.acts button{border:0;border-radius:18px;padding:8px 14px;background:#5B3BD6;color:#fff;font-weight:600;cursor:pointer;min-height:36px}
  .send button:disabled,.acts button:disabled{opacity:.5;cursor:default}
  .acts{display:flex;gap:6px;flex-wrap:wrap;padding:8px;border-top:1px solid #e6e3ee}
  .tabs{display:flex;border-top:1px solid #e6e3ee;background:#fff}.tabs button{flex:1;border:0;background:none;padding:12px;font-size:13px;color:#6b6780;cursor:pointer}.tabs button[aria-pressed=true]{color:#5B3BD6;font-weight:600}
</style>
