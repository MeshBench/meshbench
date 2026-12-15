<svelte:options namespace="svg" />

<script lang="ts">
  // A device drawn beside its node on the breadboard. The screen shows what
  // that firmware would draw: the emulated board's own display, or the phone
  // app's chat for a phone talking to the node over Bluetooth.
  import { MB, devOf, type BNode } from './bench.svelte';

  let { n, i }: { n: BNode; i: number } = $props();
  const d = $derived(devOf(n)!);
  const cx = $derived(n.x + (n.ox ?? 0)), cy = $derived(n.y + (n.oy ?? -150));
  const inbox = $derived(MB.msgs.filter(m => m.from === n.name || m.got.some(g => g.name === n.name)).slice(0, 5));
  const line = (m: (typeof MB.msgs)[number], max: number) => { const s = (m.from === n.name ? 'me' : m.from) + ': ' + m.text; return s.length > max ? s.slice(0, max - 1) + '…' : s; };
  const size: Record<string, [number, number]> = { tft: [200, 176], oled: [132, 78], eink: [124, 150], phone: [118, 214], led: [96, 70] };
  const wh = $derived(size[d.screen]);
  const x0 = $derived(cx - wh[0] / 2), y0 = $derived(cy - wh[1] / 2);
  let flash = $state(false);
  $effect(() => { inbox.length; if (d.screen === 'eink') { flash = true; setTimeout(() => (flash = false), 180); } });
</script>

<line x1={n.x} y1={n.y} x2={cx} y2={y0 + wh[1]} stroke="#3a3456" stroke-width="1.5" stroke-dasharray="2 4" pointer-events="none" />
<g data-dev={i} style="cursor:grab" class="dev">
  {#if d.screen === 'tft'}
    <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="12" fill="#1c1a24" stroke="#3a3456" />
    <rect x={x0 + 12} y={y0 + 10} width={wh[0] - 24} height="92" rx="3" fill="#0d1b2a" />
    <rect x={x0 + 12} y={y0 + 10} width={wh[0] - 24} height="14" fill="#14324d" />
    <text x={x0 + 17} y={y0 + 20.5} font-size="8.5" fill="#9fd3ff" font-family="JetBrains Mono">#public · {n.name.slice(0, 14)}</text>
    {#each inbox.slice(0, 5).reverse() as m, k}<text x={x0 + 17} y={y0 + 36 + k * 13} font-size="9" fill={m.from === n.name ? '#7CFFB2' : '#E8F4FF'} font-family="JetBrains Mono">{line(m, 30)}</text>{/each}
    {#if !inbox.length}<text x={x0 + 17} y={y0 + 40} font-size="9" fill="#5d7a94" font-family="JetBrains Mono">No messages yet</text>{/if}
    {#each [0, 1, 2] as r}{#each Array(10 - r) as _, c}<rect x={x0 + 14 + r * 8 + c * 17.4} y={y0 + 112 + r * 17} width="14" height="13" rx="3" fill="#2b2835" />{/each}{/each}
    <rect x={x0 + 60} y={y0 + 163} width="80" height="8" rx="3" fill="#2b2835" />
    <circle cx={x0 + wh[0] - 14} cy={y0 + 163} r="5" fill="#3a3456" />
  {:else if d.screen === 'oled'}
    <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="5" fill="#0f2a1e" stroke="#2c4a3a" />
    <rect x={x0 + 10} y={y0 + 8} width="96" height="52" rx="2" fill="#000" />
    <text x={x0 + 14} y={y0 + 19} font-size="8" fill="#BFE9FF" font-family="JetBrains Mono">{n.name.slice(0, 15)}</text>
    <line x1={x0 + 14} y1={y0 + 23} x2={x0 + 102} y2={y0 + 23} stroke="#BFE9FF" stroke-width=".6" />
    {#if inbox[0]}<text x={x0 + 14} y={y0 + 35} font-size="8" fill="#BFE9FF" font-family="JetBrains Mono">{line(inbox[0], 15)}</text>{/if}
    <text x={x0 + 14} y={y0 + 53} font-size="7.5" fill="#7fb3cc" font-family="JetBrains Mono">msgs {inbox.length}  bat 4.0V</text>
    <circle cx={x0 + 118} cy={y0 + 22} r="5" fill="#1c3d2e" stroke="#2c4a3a" /><text x={x0 + 118} y={y0 + 40} font-size="6" text-anchor="middle" fill="#6a8a7a">PRG</text>
    <rect x={x0 + 110} y={y0 + 54} width="16" height="16" rx="2" fill="#c9a227" opacity=".8" />
  {:else if d.screen === 'eink'}
    <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="14" fill="#2a2a2e" stroke="#3a3a42" />
    <rect x={x0 + 12} y={y0 + 14} width="100" height="100" rx="2" fill={flash ? '#111' : '#d8d6cf'} />
    <text x={x0 + 17} y={y0 + 27} font-size="8.5" font-weight="700" fill="#111" font-family="Inter">{n.name.slice(0, 16)}</text>
    {#each inbox.slice(0, 5) as m, k}<text x={x0 + 17} y={y0 + 42 + k * 13} font-size="8" fill="#222" font-family="Inter">{line(m, 21)}</text>{/each}
    {#if !inbox.length}<text x={x0 + 17} y={y0 + 44} font-size="8" fill="#555" font-family="Inter">No messages</text>{/if}
    <circle cx={cx} cy={y0 + 132} r="7" fill="#3a3a42" />
  {:else if d.screen === 'phone'}
    <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="18" fill="#101015" stroke="#3a3456" stroke-width="1.5" />
    <rect x={x0 + 7} y={y0 + 10} width={wh[0] - 14} height={wh[1] - 20} rx="12" fill="#f5f4f8" />
    <rect x={x0 + 7} y={y0 + 10} width={wh[0] - 14} height="26" rx="12" fill="#5B3BD6" /><rect x={x0 + 7} y={y0 + 24} width={wh[0] - 14} height="12" fill="#5B3BD6" />
    <text x={x0 + 16} y={y0 + 27} font-size="9" font-weight="600" fill="#fff" font-family="Inter">Public</text>
    <text x={x0 + wh[0] - 16} y={y0 + 27} font-size="7" fill="#d8ccff" text-anchor="end" font-family="Inter">BLE · {n.name.slice(0, 8)}</text>
    {#each inbox.slice(0, 5).reverse() as m, k}
      {@const out = m.from === n.name}{@const t = m.text.length > 16 ? m.text.slice(0, 15) + '…' : m.text}
      <rect x={out ? x0 + wh[0] - 16 - (t.length * 4.6 + 12) : x0 + 14} y={y0 + 44 + k * 30} width={t.length * 4.6 + 12} height="18" rx="8" fill={out ? '#7C5CFF' : '#e2dfec'} />
      <text x={out ? x0 + wh[0] - 22 : x0 + 20} y={y0 + 56 + k * 30} font-size="8" text-anchor={out ? 'end' : 'start'} fill={out ? '#fff' : '#1a1826'} font-family="Inter">{t}</text>
      {#if !out}<text x={x0 + 16} y={y0 + 41 + k * 30} font-size="6.5" fill="#777" font-family="Inter">{m.from}</text>{/if}
    {/each}
    {#if !inbox.length}<text x={cx} y={y0 + 110} font-size="8" fill="#888" text-anchor="middle" font-family="Inter">No messages yet</text>{/if}
    <rect x={x0 + 14} y={y0 + wh[1] - 34} width={wh[0] - 28} height="16" rx="8" fill="#fff" stroke="#ddd" />
  {:else}
    <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="8" fill="#1d1f24" stroke="#3a3d45" />
    <rect x={x0 + 8} y={y0 + 8} width={wh[0] - 16} height="22" rx="3" fill="#2b3a2b" />
    <circle cx={x0 + 24} cy={y0 + 48} r="4" fill={n.hop != null ? '#FF7A3D' : '#3a2a20'} /><text x={x0 + 34} y={y0 + 51} font-size="7.5" fill="#888" font-family="Inter">TX</text>
    <circle cx={x0 + 58} cy={y0 + 48} r="4" fill="#2EBD6B" /><text x={x0 + 68} y={y0 + 51} font-size="7.5" fill="#888" font-family="Inter">PWR</text>
  {/if}
  <text x={cx} y={y0 - 6} text-anchor="middle" font-size="10.5" fill="#9A93B8">{d.name}<tspan fill={d.emu ? '#C3B0FF' : '#2A9DB0'}>{'\u00a0· '}{d.emu ? 'emulated' : 'your real phone'}</tspan></text>
  <g data-devclose={i} style="cursor:pointer"><circle cx={x0 + wh[0] - 2} cy={y0 + 2} r="8" fill="#24212F" stroke="#3a3456" /><path d="M{x0 + wh[0] - 5} {y0 + 2}h6" stroke="#9A93B8" stroke-width="1.5" /><title>Hide the device</title></g>
</g>

<style>
  .dev{filter:drop-shadow(0 8px 16px rgba(0,0,0,.55))}
</style>
