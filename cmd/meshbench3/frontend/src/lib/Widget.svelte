<svelte:options namespace="svg" />

<script lang="ts">
  // A breadboard instrument, wired by a jumper to one node.
  import { MB, W, INSTRUMENTS, SPANS, supply, maNow, modelMa, fmtHour, DAY, MIX, type Widget } from './bench.svelte';
  import { P } from './power.svelte';
  import CompareCard from './CompareCard.svelte';

  let { w, now }: { w: Widget; now: number } = $props();
  const spec = $derived(INSTRUMENTS.find(i => i.id === w.type)!);
  const n = $derived(w.node >= 0 ? MB.nodes[w.node] : null);
  const sup = $derived(w.node >= 0 ? supply(w.node) : { batt: undefined, usb: undefined, solar: undefined });
  const pv = $derived(n ? P.by[n.name] : undefined);
  // The panel's output now as a share of its rating, from the session.
  const sun = $derived(pv && sup.solar ? pv.harvest_w / Math.max(sup.solar.cfg.watts, 0.1) : 0);
  const hasSolar = $derived(!!sup.solar);
  const txing = $derived(w.node >= 0 && now - (W.tx[w.node] ?? -1e9) < 450);
  const ma = $derived(!n ? 0 : maNow(w.node, now));
  const batt = $derived(w.node >= 0 ? (W.batt[w.node] ?? 100) : 0);
  const watts = $derived(w.type === 'solar' && pv ? pv.harvest_w : 0);
  const air = $derived(pv ? (100 * pv.tx_ms) / Math.max(1, pv.tx_ms + pv.rx_ms + pv.listen_ms) : 0);
  const rx = $derived(w.node >= 0 ? (W.rx[w.node] ?? []) : []);
  // What the run has taken out so far: a big pack on a quiet node moves by
  // hundredths of a percent an hour, and a whole-percent figure looked stuck.
  const used = $derived(w.type === 'battery' ? (1 - batt / 100) * w.cfg.mah : 0);
  const hrs = $derived(w.type === 'battery' && pv && pv.avg_ma > 0 ? Math.round(((batt / 100) * w.cfg.mah) / pv.avg_ma) : 0);
  const dims: Record<string, [number, number]> = { usb: [96, 74], battery: [92, 128], solar: [116, 84], meter: [92, 92], airtime: [104, 62], scope: [140, 82], graph: [210, 104], traffic: [214, 122], compare: [300, 196] };
  const pts = $derived(w.type === 'graph' ? (W.trace[w.id] ?? []) : []);
  // The graph's window: the last span of run time, or everything since the
  // first sample when it keeps the whole run.
  const t1 = $derived(pts.length ? pts[pts.length - 1].t : 0);
  const t0 = $derived(w.cfg?.span ? t1 - w.cfg.span * 1000 : pts.length ? pts[0].t : 0);
  const top = $derived(w.cfg?.fit && pts.length ? Math.max(5, Math.ceil(Math.max(...pts.map(p => p.v)) * 1.15)) : 130);
  const spanLabel = $derived(w.cfg?.span ? `last ${SPANS.find(s => s[1] === w.cfg.span)?.[0] ?? w.cfg.span + ' s'}` : `whole run, ${Math.round((t1 - t0) / 60000)} min`);
  const avg = $derived(w.node >= 0 ? (void now, void W.hour, modelMa(w.node)) : 0);
  const g = $derived(W.gen[w.id]);
  const dmax = Math.max(...DAY);
  const wh = $derived(dims[w.type]);
  const x0 = $derived(w.x - wh[0] / 2), y0 = $derived(w.y - wh[1] / 2);
  // A socket on each side; the jumper leaves from the one it was dragged
  // from, or from the side facing its node until somebody chooses.
  const socks = $derived({ top: [w.x, y0, 0, -1], right: [x0 + wh[0], w.y, 1, 0], bottom: [w.x, y0 + wh[1], 0, 1], left: [x0, w.y, -1, 0] } as Record<string, number[]>);
  const side = $derived(w.side ?? (n && n.y < w.y ? 'top' : 'bottom'));
  const below = $derived(!!n && n.y < socks[side][1]);
  const ny = $derived(n ? (below ? n.y + 22 : n.y - 22) : 0);
  const wire = $derived.by(() => {
    if (!n) return '';
    const [sx, sy, dx, dy] = socks[side];
    return `M${sx} ${sy} C ${sx + dx * 50} ${sy + dy * 50}, ${n.x} ${ny + (below ? 50 : -50)}, ${n.x} ${ny}`;
  });
  const bcol = $derived(batt > 40 ? '#2EBD6B' : batt > 15 ? '#F2B705' : '#E23D4E');
</script>

{#each (w.also ?? []).map(k => MB.nodes[k]).filter(Boolean) as m}{@const [sx, sy, dx, dy] = socks[side]}{@const my = m.y < sy ? m.y + 22 : m.y - 22}<path d="M{sx} {sy} C {sx + dx * 50} {sy + dy * 50}, {m.x} {my + (m.y < sy ? 50 : -50)}, {m.x} {my}" fill="none" stroke={spec.wire} stroke-width="2.6" stroke-linecap="round" opacity=".85" pointer-events="none" /><circle cx={m.x} cy={my} r="3.5" fill={spec.wire} pointer-events="none" />{/each}
{#if n}<path d={wire} fill="none" stroke={spec.wire} stroke-width="2.6" stroke-linecap="round" opacity=".85" pointer-events="none" /><circle cx={n.x} cy={ny} r="3.5" fill={spec.wire} pointer-events="none" />{/if}
<g data-w={w.id} style="cursor:grab" class="inst">
  <rect x={x0} y={y0} width={wh[0]} height={wh[1]} rx="9" fill="#15131f" stroke={n ? '#3a3456' : '#5a2a30'} stroke-dasharray={n ? undefined : '4 3'} />
  {#if w.type === 'compare'}
    <CompareCard {w} {x0} {y0} wd={wh[0]} ht={wh[1]} />
  {:else if w.type === 'battery'}
    <rect x={w.x - 16} y={y0 + 14} width="32" height="58" rx="5" fill="none" stroke="#9A93B8" stroke-width="2" /><rect x={w.x - 7} y={y0 + 9} width="14" height="5" rx="1.5" fill="#9A93B8" />
    <rect x={w.x - 12} y={y0 + 18 + 50 * (1 - batt / 100)} width="24" height={50 * batt / 100} rx="2" fill={bcol} />
    {#if sup.usb || (hasSolar && sun > 0.02)}<path d="M{w.x + 2} {y0 + 30}l-7 13h6l-3 11 9-15h-6l3-9z" fill="#F2EFF9" />{/if}
    <text x={w.x} y={y0 + 86} text-anchor="middle" font-size="12" font-family="JetBrains Mono" fill="#F2EFF9">{batt.toFixed(batt > 99 && batt < 100 ? 2 : batt < 100 ? 1 : 0)}%</text>
    <text x={w.x} y={y0 + 99} text-anchor="middle" font-size="10" font-family="JetBrains Mono" fill="#C3B0FF">{pv?.volts ? `${pv.volts.toFixed(2)} V` : '– V'}</text>
    <text x={w.x} y={y0 + 111} text-anchor="middle" font-size="8.5" fill="#9A93B8">{used >= 0.05 ? `${used < 10 ? used.toFixed(1) : Math.round(used)} mAh used` : `${w.cfg.mah} mAh ${w.cfg.chem.split(' ')[0]}`}</text>
    <text x={w.x} y={y0 + 122} text-anchor="middle" font-size="8.5" fill={batt <= 0 && !sup.usb ? '#E23D4E' : '#9A93B8'}>{sup.usb ? 'on USB, charging' : hasSolar && sun > 0.02 ? 'charging from sun' : pv?.flat ? 'flat, firmware off' : !pv ? 'waiting for the run' : hrs > 72 ? `~${Math.round(hrs / 24)} days left` : `~${hrs} h left`}</text>
  {:else if w.type === 'solar'}
    <circle cx={x0 + wh[0] - 16} cy={y0 + 16 + (1 - Math.min(1, sun * 3)) * 10} r="7" fill={sun > 0 ? '#F2B705' : '#4a4370'} opacity={0.35 + Math.min(1, sun * 3) * 0.65} />
    <g transform="translate({x0 + 10},{y0 + 12}) skewX(-12)">{#each [0, 1, 2] as r}{#each [0, 1, 2, 3] as c}<rect x={8 + c * 17} y={r * 13} width="15" height="11" fill={sun > 0 ? '#2a3f7a' : '#1b2240'} stroke="#4a5a9a" stroke-width=".6" />{/each}{/each}</g>
    <text x={x0 + 10} y={y0 + 64} font-size="12" font-family="JetBrains Mono" fill="#F2EFF9">{watts.toFixed(2)} W</text>
    <text x={x0 + 10} y={y0 + 77} font-size="8.5" fill="#9A93B8">{w.cfg.watts} W · {w.cfg.tilt}° · faces {w.cfg.facing}°</text>
  {:else if w.type === 'usb'}
    <rect x={w.x - 30} y={y0 + 12} width="40" height="26" rx="5" fill="#E9E7F0" /><rect x={w.x + 10} y={y0 + 20} width="14" height="10" rx="1.5" fill="#B8B4C6" /><rect x={w.x + 24} y={y0 + 22.5} width="8" height="5" rx="1" fill="#6A6480" />
    {#if w.cfg.src.startsWith('Power')}<rect x={w.x - 26} y={y0 + 17} width="18" height="5" rx="1" fill="#2EBD6B" />{:else if w.cfg.src.startsWith('5 V')}<path d="M{w.x - 22} {y0 + 18}v-8M{w.x - 14} {y0 + 18}v-8" stroke="#B8B4C6" stroke-width="2.5" />{/if}
    <text x={w.x} y={y0 + 54} text-anchor="middle" font-size="11" font-family="JetBrains Mono" fill="#F2EFF9">5.0 V · {Math.round(n ? maNow(w.node, now) + (sup.batt ? 500 : 0) : 0)} mA</text>
    <text x={w.x} y={y0 + 67} text-anchor="middle" font-size="8.5" fill="#9A93B8">{w.cfg.src.split(',')[0]}</text>
  {:else if w.type === 'meter'}
    {@const a = -150 + Math.min(1, ma / 130) * 120}
    <path d="M{w.x - 32} {y0 + 50} A 34 34 0 0 1 {w.x + 32} {y0 + 50}" fill="none" stroke="#3a3456" stroke-width="5" />
    <path d="M{w.x + 18} {y0 + 24} A 34 34 0 0 1 {w.x + 32} {y0 + 50}" fill="none" stroke="#F2651F" stroke-width="5" />
    <line x1={w.x} y1={y0 + 52} x2={w.x + Math.cos((a * Math.PI) / 180) * 30} y2={y0 + 52 + Math.sin((a * Math.PI) / 180) * 30} stroke="#F2EFF9" stroke-width="2" stroke-linecap="round" />
    <circle cx={w.x} cy={y0 + 52} r="3.5" fill="#F2EFF9" />
    <text x={w.x} y={y0 + 72} text-anchor="middle" font-size="12" font-family="JetBrains Mono" fill={txing ? '#FF7A3D' : '#F2EFF9'}>{ma.toFixed(1)} mA</text>
    <text x={w.x} y={y0 + 85} text-anchor="middle" font-size="8.5" fill="#9A93B8">{txing ? 'transmitting' : 'listening'}</text>
  {:else if w.type === 'airtime'}
    <text x={x0 + 10} y={y0 + 18} font-size="8.5" fill="#9A93B8">Airtime, this run</text>
    <rect x={x0 + 10} y={y0 + 26} width={wh[0] - 20} height="10" rx="3" fill="#24212F" />
    <rect x={x0 + 10} y={y0 + 26} width={(wh[0] - 20) * air / 10} height="10" rx="3" fill="#7C5CFF" />
    <line x1={x0 + 10 + (wh[0] - 20)} y1={y0 + 22} x2={x0 + 10 + (wh[0] - 20)} y2={y0 + 40} stroke="#E23D4E" stroke-width="1.5" />
    <text x={x0 + 10} y={y0 + 53} font-size="12" font-family="JetBrains Mono" fill="#F2EFF9">{air.toFixed(1)}%</text>
    <text x={x0 + wh[0] - 10} y={y0 + 53} text-anchor="end" font-size="8.5" fill="#9A93B8">limit 10%</text>
  {:else if w.type === 'graph'}
    {@const gx = x0 + 8}{@const gw = wh[0] - 16}{@const gy = y0 + 18}{@const gh = 54}
    <text x={gx} y={y0 + 13} font-size="8.5" fill="#9A93B8">Current, {spanLabel}{w.cfg?.paused ? ' · paused' : ''}</text>
    <text x={x0 + wh[0] - 8} y={y0 + 13} font-size="8.5" fill="#9A93B8" text-anchor="end">0 to {top} mA</text>
    <rect x={gx} y={gy} width={gw} height={gh} rx="3" fill="#07060c" />
    {#if pts.length > 1}
      <path d={'M' + pts.map(p => `${gx + Math.max(0, (p.t - t0) / Math.max(1, t1 - t0)) * gw} ${gy + gh - (Math.min(p.v, top) / top) * gh}`).join(' L')} fill="none" stroke="#F2B705" stroke-width="1.4" stroke-linejoin="round" />
      <line x1={gx} x2={gx + gw} y1={gy + gh - (Math.min(avg, top) / top) * gh} y2={gy + gh - (Math.min(avg, top) / top) * gh} stroke="#F2EFF9" stroke-width="1" stroke-dasharray="3 3" opacity=".7" />
    {:else}<text x={w.x} y={gy + 31} text-anchor="middle" font-size="8.5" fill="#6A6480">sampling…</text>{/if}
    <text x={gx} y={y0 + 88} font-size="11" font-family="JetBrains Mono" fill="#F2EFF9">avg {avg.toFixed(1)} mA</text>
    <text x={x0 + wh[0] - 8} y={y0 + 88} font-size="11" font-family="JetBrains Mono" fill="#F2EFF9" text-anchor="end">{(avg * 24).toFixed(0)} mAh/day</text>
    <text x={gx} y={y0 + 99} font-size="7.5" fill="#6A6480">dashed: the run's average, {n && P.by[n.name]?.measured_by === 'hardware' ? 'measured from its hardware' : 'estimated from its airtime'}</text>
  {:else if w.type === 'traffic'}
    {@const gx = x0 + 10}{@const gw = wh[0] - 20}{@const gy = y0 + 22}{@const gh = 40}
    <text x={gx} y={y0 + 14} font-size="8.5" fill="#9A93B8">{g?.repeater ?? ''} · {g?.day ?? ''}</text>
    {#each DAY as v, h}<rect x={gx + h * (gw / 24) + 0.5} y={gy + gh - (v / dmax) * gh} width={gw / 24 - 1.5} height={(v / dmax) * gh} rx="1" fill={h === Math.floor(W.hour) ? '#FF7A3D' : '#4a4078'} />{/each}
    {#if g}<line x1={gx + (W.hour / 24) * gw} x2={gx + (W.hour / 24) * gw} y1={gy - 3} y2={gy + gh + 2} stroke="#FF7A3D" stroke-width="1.5" />{/if}
    <text x={gx} y={gy + gh + 10} font-size="7" fill="#6A6480">00</text><text x={gx + gw / 2} y={gy + gh + 10} font-size="7" fill="#6A6480" text-anchor="middle">12</text><text x={gx + gw} y={gy + gh + 10} font-size="7" fill="#6A6480" text-anchor="end">24</text>
    <text x={gx} y={y0 + 90} font-size="11" font-family="JetBrains Mono" fill="#F2EFF9">{fmtHour(W.hour)}</text>
    <text x={x0 + wh[0] - 10} y={y0 + 90} font-size="11" font-family="JetBrains Mono" fill="#F2EFF9" text-anchor="end">{g?.loaded ? `${(g.sent ?? 0).toLocaleString('en-GB')} of ${(g.total ?? 0).toLocaleString('en-GB')}` : `${g?.sent ?? 0} packets`}</text>
    <text x={gx} y={y0 + 104} font-size="7.5" fill="#9A93B8">{MIX.slice(0, 3).map(m => `${m[0].toLowerCase()} ${m[1]}%`).join(' · ')}</text>
    <text x={gx} y={y0 + 116} font-size="7.5" fill={g?.on ? '#FF7A3D' : '#6A6480'}>{g?.on ? (g.loaded ? 'flying the recorded day · click for settings' : 'picture only, nothing reaches the firmware · click to choose a capture') : g?.file ? 'capture chosen · click, then Play the day' : 'no capture · click to choose one and play'}</text>
  {:else}
    <text x={x0 + 8} y={y0 + 15} font-size="8.5" fill="#9A93B8">Heard, dBm</text>
    <rect x={x0 + 8} y={y0 + 20} width={wh[0] - 16} height="42" rx="3" fill="#07060c" />
    {#each [0.33, 0.66] as g}<line x1={x0 + 8} y1={y0 + 20 + 42 * g} x2={x0 + wh[0] - 8} y2={y0 + 20 + 42 * g} stroke="#1f1c2e" />{/each}
    {#each rx as v, k}<rect x={x0 + 10 + k * 5} y={y0 + 20 + 42 * ((-v - 70) / 60)} width="3" height={42 - 42 * ((-v - 70) / 60)} fill="#2A9DB0" />{/each}
    {#if !rx.length}<text x={w.x} y={y0 + 45} text-anchor="middle" font-size="8.5" fill="#6A6480">send something</text>{/if}
    <text x={x0 + 8} y={y0 + 75} font-size="11" font-family="JetBrains Mono" fill="#F2EFF9">{rx.length ? rx[rx.length - 1] + ' dBm' : '-'}</text>
  {/if}
  <text x={w.x} y={y0 - 5} text-anchor="middle" font-size="10" fill={n ? '#9A93B8' : '#E23D4E'}>{spec.name}{n ? ' · ' + [n, ...(w.also ?? []).map(k => MB.nodes[k])].filter(Boolean).map(m => m.name).join(', ') : ' · not wired'}</text>
  {#each Object.entries(socks) as [s, [cx, cy]]}<g data-wsock="{w.id}:{s}" class="sock" class:on={!!n && s === side} style="cursor:crosshair"><circle {cx} {cy} r="6.5" fill={n && s === side ? spec.wire : '#24212F'} stroke={spec.wire} stroke-width="1.5" /><title>{n ? `Wired to ${n.name}. Drag from any side to another node, or off into space to unplug` : 'Drag to a node to wire it'}</title></g>{/each}
  {#if !n}<text x={w.x} y={y0 + wh[1] + 20} text-anchor="middle" font-size="10" fill="#F2B705" pointer-events="none">not wired: drag its socket to a node</text>{/if}
  <g data-wclose={w.id} style="cursor:pointer"><circle cx={x0 + wh[0] - 1} cy={y0 + 1} r="7" fill="#24212F" stroke="#3a3456" /><path d="M{x0 + wh[0] - 4} {y0 - 2}l6 6m0-6l-6 6" stroke="#9A93B8" stroke-width="1.3" /><title>Remove</title></g>
</g>

<style>
  .inst{filter:drop-shadow(0 6px 12px rgba(0,0,0,.5))}
  /* The unused sockets show on hover, so a wired instrument stays tidy. */
  .sock{opacity:0;transition:opacity .12s}.inst:hover .sock,.sock.on{opacity:1}
</style>
