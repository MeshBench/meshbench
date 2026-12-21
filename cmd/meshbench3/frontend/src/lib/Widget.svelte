<svelte:options namespace="svg" />

<script lang="ts">
  // A breadboard instrument, wired by a jumper to one node.
  import { MB, W, INSTRUMENTS, supply, fed, fmtHour, type Widget } from './bench.svelte';
  import { chosen } from './recording.svelte';
  import { SERIES, valueOf } from './channels.svelte';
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
  // What the node drew between the session's last two answers.
  const ma = $derived(n ? (valueOf(`${n.name}|total_ma`) ?? 0) : 0);
  // Every figure below is the session's; undefined until it has one.
  const ch = (k: string) => (n ? valueOf(`${n.name}|${k}`) : undefined);
  const battOf = $derived(ch('batt_pct'));
  const batt = $derived(battOf ?? 0);
  const watts = $derived(w.type === 'solar' && pv ? pv.harvest_w : 0);
  const air = $derived(ch('duty_pct') ?? 0);
  const heard = $derived(n ? (W.heard[n.name] ?? []) : []);
  // What the run has taken out so far: a big pack on a quiet node moves by
  // hundredths of a percent an hour, and a whole-percent figure looked stuck.
  const used = $derived(ch('batt_used') ?? 0);
  const hrs = $derived(ch('batt_hours'));
  const dims: Record<string, [number, number]> = { usb: [96, 74], battery: [92, 128], solar: [116, 84], meter: [92, 92], airtime: [104, 62], scope: [140, 82], graph: [210, 104], traffic: [214, 122], compare: [300, 196] };
  // A recorder on the bench draws its first unit's channels; the rest are in
  // its window.
  const rec = $derived(w.type === 'graph' ? chosen(w) : []);
  const pts = $derived(w.type === 'graph' ? (W.trace[w.id] ?? []) : []);
  const unit = $derived(rec[0]?.unit ?? '');
  const lines = $derived(rec.filter(c => c.unit === unit).slice(0, 4));
  const t0 = $derived(pts.length ? pts[0].t : 0), t1 = $derived(pts.length ? pts[pts.length - 1].t : 1);
  const top = $derived(Math.max(1e-9, ...pts.flatMap(p => lines.map(c => p.v[c.id] ?? 0))) * 1.15);
  const g = $derived(W.gen[w.id]);
  const hours = $derived(g?.hours ?? []);
  const dmax = $derived(Math.max(1, ...hours));
  // The day's frames by kind, biggest first, as shares of the whole.
  const kinds = $derived.by(() => {
    const k = Object.entries(g?.kinds ?? {}), all = k.reduce((a, [, v]) => a + v, 0);
    return all ? k.sort((a, b) => b[1] - a[1]).slice(0, 3).map(([t, v]) => `${t} ${Math.round((v / all) * 100)}%`).join(' · ') : '';
  });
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
    <text x={w.x} y={y0 + 86} text-anchor="middle" font-size="12" font-family="JetBrains Mono" fill="#F2EFF9">{battOf == null ? '–' : batt.toFixed(batt > 99 && batt < 100 ? 2 : batt < 100 ? 1 : 0)}%</text>
    <text x={w.x} y={y0 + 99} text-anchor="middle" font-size="10" font-family="JetBrains Mono" fill="#C3B0FF">{pv?.volts ? `${pv.volts.toFixed(2)} V` : '– V'}</text>
    <text x={w.x} y={y0 + 111} text-anchor="middle" font-size="8.5" fill="#9A93B8">{used >= 0.05 ? `${used < 10 ? used.toFixed(1) : Math.round(used)} mAh used` : `${w.cfg.mah} mAh ${w.cfg.chem.split(' ')[0]}`}</text>
    <text x={w.x} y={y0 + 122} text-anchor="middle" font-size="8.5" fill={batt <= 0 && !sup.usb ? '#E23D4E' : '#9A93B8'}>{sup.usb ? 'on USB, charging' : hasSolar && sun > 0.02 ? 'charging from sun' : pv?.flat ? 'flat, firmware off' : battOf == null ? 'waiting for the run' : hrs == null ? 'not draining' : hrs > 72 ? `~${Math.round(hrs / 24)} days left` : `~${Math.round(hrs)} h left`}</text>
  {:else if w.type === 'solar'}
    <circle cx={x0 + wh[0] - 16} cy={y0 + 16 + (1 - Math.min(1, sun * 3)) * 10} r="7" fill={sun > 0 ? '#F2B705' : '#4a4370'} opacity={0.35 + Math.min(1, sun * 3) * 0.65} />
    <g transform="translate({x0 + 10},{y0 + 12}) skewX(-12)">{#each [0, 1, 2] as r}{#each [0, 1, 2, 3] as c}<rect x={8 + c * 17} y={r * 13} width="15" height="11" fill={sun > 0 ? '#2a3f7a' : '#1b2240'} stroke="#4a5a9a" stroke-width=".6" />{/each}{/each}</g>
    <text x={x0 + 10} y={y0 + 64} font-size="12" font-family="JetBrains Mono" fill="#F2EFF9">{watts.toFixed(2)} W</text>
    <text x={x0 + 10} y={y0 + 77} font-size="8.5" fill="#9A93B8">{w.cfg.watts} W · {w.cfg.tilt}° · faces {w.cfg.facing}°</text>
  {:else if w.type === 'usb'}
    <rect x={w.x - 30} y={y0 + 12} width="40" height="26" rx="5" fill="#E9E7F0" /><rect x={w.x + 10} y={y0 + 20} width="14" height="10" rx="1.5" fill="#B8B4C6" /><rect x={w.x + 24} y={y0 + 22.5} width="8" height="5" rx="1" fill="#6A6480" />
    {#if w.cfg.src.startsWith('Power')}<rect x={w.x - 26} y={y0 + 17} width="18" height="5" rx="1" fill="#2EBD6B" />{:else if w.cfg.src.startsWith('5 V')}<path d="M{w.x - 22} {y0 + 18}v-8M{w.x - 14} {y0 + 18}v-8" stroke="#B8B4C6" stroke-width="2.5" />{/if}
    <text x={w.x} y={y0 + 54} text-anchor="middle" font-size="11" font-family="JetBrains Mono" fill="#F2EFF9">5.0 V · {Math.round(ma)} mA</text>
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
    <text x={gx} y={y0 + 13} font-size="8.5" fill="#9A93B8">Recorder{w.cfg?.paused ? ' · paused' : ''}</text>
    <text x={x0 + wh[0] - 8} y={y0 + 13} font-size="8.5" fill="#9A93B8" text-anchor="end">{unit}</text>
    <rect x={gx} y={gy} width={gw} height={gh} rx="3" fill="#07060c" />
    {#if pts.length > 1}
      {#each lines as c, k}<path d={'M' + pts.map(p => `${gx + ((p.t - t0) / Math.max(1, t1 - t0)) * gw} ${gy + gh - ((p.v[c.id] ?? 0) / top) * gh}`).join(' L')} fill="none" stroke={SERIES[k]} stroke-width="1.4" stroke-linejoin="round" />{/each}
    {:else}<text x={w.x} y={gy + 31} text-anchor="middle" font-size="8.5" fill="#8E88A8">{fed(w).length ? 'records while the run plays' : 'drag its socket to a node'}</text>{/if}
    <text x={gx} y={y0 + 86} font-size="9" fill="#F2EFF9">{rec.length ? `${rec.length} channel${rec.length === 1 ? '' : 's'} from ${fed(w).length} node${fed(w).length === 1 ? '' : 's'}` : 'nothing chosen yet'}</text>
    <text x={gx} y={y0 + 98} font-size="7.5" fill="#8E88A8">click to choose, see it all, or save it</text>
  {:else if w.type === 'traffic'}
    {@const gx = x0 + 10}{@const gw = wh[0] - 20}{@const gy = y0 + 22}{@const gh = 40}
    <text x={gx} y={y0 + 14} font-size="8.5" fill="#9A93B8">{g?.file ? g.file.split(/[\\/]/).pop() : 'no recorded day'}{g?.day ? ' · ' + g.day : ''}</text>
    {#if !hours.length}<text x={gx + gw / 2} y={gy + gh / 2 + 3} font-size="8" fill="#6A6480" text-anchor="middle">{g?.file ? 'its hours show once it is loaded' : 'choose a recorded day'}</text>{/if}
    {#each hours as v, h}<rect x={gx + h * (gw / 24) + 0.5} y={gy + gh - (v / dmax) * gh} width={gw / 24 - 1.5} height={(v / dmax) * gh} rx="1" fill={h === Math.floor(W.hour) ? '#FF7A3D' : '#4a4078'} />{/each}
    {#if g}<line x1={gx + (W.hour / 24) * gw} x2={gx + (W.hour / 24) * gw} y1={gy - 3} y2={gy + gh + 2} stroke="#FF7A3D" stroke-width="1.5" />{/if}
    <text x={gx} y={gy + gh + 10} font-size="7" fill="#6A6480">00</text><text x={gx + gw / 2} y={gy + gh + 10} font-size="7" fill="#6A6480" text-anchor="middle">12</text><text x={gx + gw} y={gy + gh + 10} font-size="7" fill="#6A6480" text-anchor="end">24</text>
    <text x={gx} y={y0 + 90} font-size="11" font-family="JetBrains Mono" fill="#F2EFF9">{fmtHour(W.hour)}</text>
    <text x={x0 + wh[0] - 10} y={y0 + 90} font-size="11" font-family="JetBrains Mono" fill="#F2EFF9" text-anchor="end">{g?.loaded ? `${(g.sent ?? 0).toLocaleString('en-GB')} of ${(g.total ?? 0).toLocaleString('en-GB')}` : '–'}</text>
    <text x={gx} y={y0 + 104} font-size="7.5" fill="#9A93B8">{kinds}</text>
    <text x={gx} y={y0 + 116} font-size="7.5" fill={g?.on ? '#FF7A3D' : '#6A6480'}>{g?.on && g.loaded ? 'flying the recorded day · click for settings' : g?.file ? 'capture chosen · click, then Play the day' : 'no capture · click to choose one and play'}</text>
  {:else}
    <text x={x0 + 8} y={y0 + 15} font-size="8.5" fill="#9A93B8">Heard, SNR dB</text>
    <rect x={x0 + 8} y={y0 + 20} width={wh[0] - 16} height="42" rx="3" fill="#07060c" />
    {#each [0.33, 0.66] as g}<line x1={x0 + 8} y1={y0 + 20 + 42 * g} x2={x0 + wh[0] - 8} y2={y0 + 20 + 42 * g} stroke="#1f1c2e" />{/each}
    <!-- SNR from -20 dB, below anything LoRa decodes, to +15 dB; a frame not decoded is red. -->
    {#each heard as f, k}{@const h = 42 * Math.min(1, Math.max(0.04, (f.snr_db + 20) / 35))}<rect x={x0 + 10 + k * 5} y={y0 + 62 - h} width="3" height={h} fill={f.decoded ? '#2A9DB0' : '#E5566A'}><title>{f.from}: {f.snr_db.toFixed(1)} dB{f.decoded ? '' : ', lost: ' + f.why}</title></rect>{/each}
    {#if !heard.length}<text x={w.x} y={y0 + 45} text-anchor="middle" font-size="8.5" fill="#6A6480">nothing heard yet</text>{/if}
    <text x={x0 + 8} y={y0 + 75} font-size="11" font-family="JetBrains Mono" fill="#F2EFF9">{heard.length ? heard[heard.length - 1].snr_db.toFixed(1) + ' dB' : '–'}</text>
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
