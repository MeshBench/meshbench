<svelte:options namespace="svg" />

<script lang="ts">
  // A device drawn beside its node on the breadboard. On a node running on
  // its emulated board the screen is that board's own framebuffer, read a
  // couple of times a second; anything else says why there is no screen
  // rather than drawing one. A device with no board is a picture, labelled
  // so, and the phone draws the companion's own chat as the app would.
  import { W, devOf, PHONE, type BNode } from './bench.svelte';
  import { BV, pair } from './board.svelte';
  import UsbTag from './UsbTag.svelte';
  import { bubbles } from './bubbles';
  import { B, BB } from './api';
  import { P } from './power.svelte';
  import { profileOf } from './emu.svelte';
  import { ball, finger, typed } from './hands';
  import { toast } from './store.svelte';

  // phone draws the companion's phone app rather than its board.
  let { n, i, phone = false, now = 0 }: { n: BNode; i: number; phone?: boolean; now?: number } = $props();
  const d = $derived(phone ? PHONE : devOf(n)!);
  const off = $derived(phone ? n.phone! : { ox: n.ox ?? 0, oy: n.oy ?? -150 });
  const cx = $derived(n.x + off.ox), cy = $derived(n.y + off.oy);
  const tag = $derived(phone ? `${i}:p` : `${i}`);
  // The node's own chat, as its companion session holds it: newest last.
  const inbox = $derived((BV.comps.find(c => c.node === n.name)?.msgs ?? []).slice(-5).reverse());
  type M = (typeof inbox)[number];
  const line = (m: M, max: number) => { const s = (m.mine ? 'me' : m.from) + ': ' + m.text; return s.length > max ? s.slice(0, max - 1) + '…' : s; };
  const volts = $derived(P.by[n.name]?.volts);
  // Lit while the session's last trail from this node is fresh.
  const txing = $derived(now - (W.tx[i] ?? -1e9) < 450);
  const size: Record<string, [number, number]> = { tft: [200, 176], oled: [132, 78], phone: [118, 214], led: [96, 70], panel: [156, 112] };
  const wh = $derived(size[d.screen]);
  const x0 = $derived(cx - wh[0] / 2), y0 = $derived(cy - wh[1] / 2);
  const vn = $derived(BV.view?.nodes?.find(x => x.name === n.name));
  // A phone pairs with its companion once that is up, and says whether it has.
  const paired = $derived(!!BV.comps.find(c => c.node === n.name)?.connected), up = $derived(vn?.state === 'running' && !!BV.view?.playing);
  $effect(() => { if (phone && up && !paired) void pair(n.name); });
  const onBoard = $derived(!phone && !!n.board && vn?.backend === 'emulated' && vn?.state === 'running');
  const why = $derived(phone ? '' : !n.board ? 'Running on this computer, not its board' : !vn ? 'Not on the bench yet' : vn.backend && vn.backend !== 'emulated' ? 'Running on this computer, not its board' : vn.state !== 'running' ? (vn.state ? `Board ${vn.state}` : 'Board not started') : '');
  let shot = $state(''), said = $state('');
  $effect(() => {
    if (!onBoard || d.screen === 'led') { shot = ''; said = ''; return; }
    let busy = false; const since = Date.now();
    const look = async () => {
      if (busy || document.hidden) return;
      busy = true;
      try {
        const r = await BB.Do('board.screenshot', { node: n.name }); const p = (r.value as any)?.path;
        if (r.ok && p) { shot = await B.ImageData(p); said = ''; }
        else if (!BV.view?.playing) said = 'Press Play to start it';
        else if (!r.ok || Date.now() - since > 8000) said = 'Nothing drawn yet';
      } finally { busy = false; }
    };
    look();
    const t = setInterval(look, 500);
    return () => clearInterval(t);
  });

  // Its screen is touched and typed at where it is drawn, if the board has a
  // touch panel or a keyboard; the case around it is what moves it.
  const prof = $derived(n.board ? profileOf(n.board) : undefined), hands = $derived(onBoard && !!(prof?.touch || prof?.keyboard));
  let pixels: [number, number] = [320, 240];
  $effect(() => { if (hands && shot) { const im = new Image(); im.onload = () => (pixels = [im.naturalWidth, im.naturalHeight]); im.src = shot; } });
  let sent: Promise<unknown> = Promise.resolve();
  const tell = (verb: string, p: Record<string, string>) => (sent = sent.then(async () => { const r = await BB.Do(verb, { node: n.name, ...p }); if (!r.ok) toast(r.said); }));
  const hand = finger((v, p) => { if (prof?.touch) tell(v, p); }, () => pixels);
  const roll = ball(tell, () => prof?.ball, () => prof?.button_pins?.[0]);
  function type(e: KeyboardEvent) {
    if (roll.down(e)) { e.preventDefault(); e.stopPropagation(); return; }
    const text = prof?.keyboard ? typed(e) : '';
    if (text) { e.preventDefault(); e.stopPropagation(); tell('board.key', { text }); }
  }
</script>

{#snippet screen(x: number, y: number, w: number, h: number)}
  <rect {x} {y} width={w} height={h} rx="2" fill="#000" />
  {#if shot && hands}
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_noninteractive_tabindex -->
    <image class="live" href={shot} {x} {y} width={w} height={h} preserveAspectRatio="xMidYMid meet" tabindex="0" role="application" aria-label="{n.name}'s screen"
      onpointerdown={hand.down} onpointermove={hand.move} onpointerup={hand.up} onpointercancel={hand.up} onkeydown={type} onkeyup={roll.up} onblur={roll.release}><title>{prof?.keyboard ? 'Click to touch it, then type' : 'Click to touch it'}</title></image>
  {:else if shot}<image href={shot} {x} {y} width={w} height={h} preserveAspectRatio="xMidYMid meet" />
  {:else}<text x={x + w / 2} y={y + h / 2 + 3} font-size="8" text-anchor="middle" fill="#8E88A8" font-family="Inter">{why || said || 'Reading its screen…'}</text>{/if}
{/snippet}

<line x1={n.x} y1={n.y} x2={cx} y2={y0 + wh[1]} stroke={phone ? '#2A9DB0' : '#3f3f3f'} stroke-width="1.5" stroke-dasharray="2 4" pointer-events="none" />
{#if phone}<text x={n.x + (cx >= n.x ? 10 : -10)} y={n.y - 30} text-anchor={cx >= n.x ? "start" : "end"} font-size="9.5" fill="#2A9DB0" pointer-events="none">Bluetooth</text>{/if}
<g data-dev={tag} style="cursor:grab" class="dev">
  {#if d.screen === 'tft'}
    <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="12" fill="#1e1e1e" stroke="#3f3f3f" />
    {#if n.board}{@render screen(x0 + 12, y0 + 10, wh[0] - 24, 92)}{:else}
    <rect x={x0 + 12} y={y0 + 10} width={wh[0] - 24} height="92" rx="3" fill="#0d1b2a" />
    <rect x={x0 + 12} y={y0 + 10} width={wh[0] - 24} height="14" fill="#14324d" />
    <text x={x0 + 17} y={y0 + 20.5} font-size="8.5" fill="#9fd3ff" font-family="JetBrains Mono">#public · {n.name.slice(0, 14)}</text>
    {#each inbox.slice(0, 5).reverse() as m, k}<text x={x0 + 17} y={y0 + 36 + k * 13} font-size="9" fill={m.from === n.name ? '#7CFFB2' : '#E8F4FF'} font-family="JetBrains Mono">{line(m, 30)}</text>{/each}
    {#if !inbox.length}<text x={x0 + 17} y={y0 + 40} font-size="9" fill="#5d7a94" font-family="JetBrains Mono">No messages yet</text>{/if}{/if}
    {#each [0, 1, 2] as r}{#each Array(10 - r) as _, c}<rect x={x0 + 14 + r * 8 + c * 17.4} y={y0 + 112 + r * 17} width="14" height="13" rx="3" fill="#2b2835" />{/each}{/each}
    <rect x={x0 + 60} y={y0 + 163} width="80" height="8" rx="3" fill="#2b2835" />
    <circle cx={x0 + wh[0] - 14} cy={y0 + 163} r="5" fill="#3f3f3f" />
  {:else if d.screen === 'oled'}
    <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="5" fill="#0f2a1e" stroke="#2c4a3a" />
    {#if n.board}{@render screen(x0 + 10, y0 + 8, 96, 52)}{:else}
    <rect x={x0 + 10} y={y0 + 8} width="96" height="52" rx="2" fill="#000" />
    <text x={x0 + 14} y={y0 + 19} font-size="8" fill="#BFE9FF" font-family="JetBrains Mono">{n.name.slice(0, 15)}</text>
    <line x1={x0 + 14} y1={y0 + 23} x2={x0 + 102} y2={y0 + 23} stroke="#BFE9FF" stroke-width=".6" />
    {#if inbox[0]}<text x={x0 + 14} y={y0 + 35} font-size="8" fill="#BFE9FF" font-family="JetBrains Mono">{line(inbox[0], 15)}</text>{/if}
    <text x={x0 + 14} y={y0 + 53} font-size="7.5" fill="#7fb3cc" font-family="JetBrains Mono">msgs {inbox.length}  bat {volts ? volts.toFixed(1) + 'V' : '–'}</text>{/if}
    <circle cx={x0 + 118} cy={y0 + 22} r="5" fill="#1c3d2e" stroke="#2c4a3a" /><text x={x0 + 118} y={y0 + 40} font-size="6" text-anchor="middle" fill="#6a8a7a">PRG</text>
    <rect x={x0 + 110} y={y0 + 54} width="16" height="16" rx="2" fill="#c9a227" opacity=".8" />
  {:else if d.screen === 'panel'}
    <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="8" fill="#1e1e1e" stroke="#3f3f3f" />
    {@render screen(x0 + 10, y0 + 10, wh[0] - 20, wh[1] - 20)}
  {:else if d.screen === 'phone'}
    <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="18" fill="#101015" stroke="#3f3f3f" stroke-width="1.5" />
    <rect x={x0 + 7} y={y0 + 10} width={wh[0] - 14} height={wh[1] - 20} rx="12" fill="#f5f4f8" />
    <rect x={x0 + 7} y={y0 + 10} width={wh[0] - 14} height="26" rx="12" fill="#5B3BD6" /><rect x={x0 + 7} y={y0 + 24} width={wh[0] - 14} height="12" fill="#5B3BD6" />
    <text x={x0 + 16} y={y0 + 27} font-size="9" font-weight="600" fill="#fff" font-family="Inter">Public</text>
    <text x={x0 + wh[0] - 16} y={y0 + 27} font-size="7" fill="#d8ccff" text-anchor="end" font-family="Inter">{paired ? 'connected' : 'not connected'}</text>
    {#each bubbles(inbox) as b}
      {@const w = Math.max(...b.lines.map(l => l.length)) * 4.3 + 12}
      <rect x={b.mine ? x0 + wh[0] - 14 - w : x0 + 14} y={y0 + b.y} width={w} height={b.lines.length * 10 + 7} rx="7" fill={b.mine ? '#7C5CFF' : '#e2dfec'} />
      {#each b.lines as l, k}<text x={b.mine ? x0 + wh[0] - 8 - w : x0 + 20} y={y0 + b.y + 10.5 + k * 10} font-size="8" fill={b.mine ? '#fff' : '#1a1826'} font-family="Inter">{l}</text>{/each}
      {#if !b.mine}<text x={x0 + 16} y={y0 + b.y - 3} font-size="6.5" fill="#777" font-family="Inter">{b.from}</text>{/if}
    {/each}
    {#if !inbox.length}<text x={cx} y={y0 + 110} font-size="8" fill="#888" text-anchor="middle" font-family="Inter">{paired ? 'No messages yet' : 'Press Play to connect'}</text>{/if}
    <rect x={x0 + 14} y={y0 + wh[1] - 34} width={wh[0] - 28} height="16" rx="8" fill="#fff" stroke="#ddd" />
  {:else}
    <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="8" fill="#1d1f24" stroke="#3a3d45" />
    <rect x={x0 + 8} y={y0 + 8} width={wh[0] - 16} height="22" rx="3" fill="#2b3a2b" />
    <circle cx={x0 + 24} cy={y0 + 48} r="4" fill={txing ? '#FF7A3D' : '#3a2a20'} /><text x={x0 + 34} y={y0 + 51} font-size="7.5" fill="#888" font-family="Inter">TX</text>
    <circle cx={x0 + 58} cy={y0 + 48} r="4" fill="#2EBD6B" /><text x={x0 + 68} y={y0 + 51} font-size="7.5" fill="#888" font-family="Inter">PWR</text>
  {/if}
  {#if !phone && vn?.usb_port}<UsbTag x={cx} y={y0 - 30} port={vn.usb_port} />{/if}
  <text x={cx} y={y0 - 6} text-anchor="middle" font-size="10.5" fill="#9A93B8">{d.name}<tspan fill={phone ? '#2A9DB0' : '#C3B0FF'}>{'\u00a0· '}{phone ? `on ${n.name}` : n.board ? (n.bbuild ? 'emulated' : 'fetching its image') : 'picture'}</tspan></text>
  <g data-devclose={tag} style="cursor:pointer"><circle cx={x0 + wh[0] - 2} cy={y0 + 2} r="8" fill="#24212F" stroke="#3f3f3f" /><path d="M{x0 + wh[0] - 5} {y0 + 2}h6" stroke="#9A93B8" stroke-width="1.5" /><title>{phone ? 'Disconnect the phone' : 'Hide the device'}</title></g>
</g>

<style>
  .live{cursor:pointer;touch-action:none}.live:focus{outline:1.5px solid var(--crest)}
  .dev{filter:drop-shadow(0 8px 16px rgba(0,0,0,.55))}
</style>
