<script lang="ts">
  import { dismiss } from './dismiss';
  // A data recorder's window: the channels its nodes publish, the chart of
  // the ones chosen, where each node's current goes, and the exports. Words
  // are kept to labels; what a label leaves out is in its tip.
  import { MB, W, SPANS, fed, type Widget } from './bench.svelte';
  import { available, chosen, preset, PRESETS, saveCsv, saveImage } from './recording.svelte';
  import { SERIES, type Reading } from './channels.svelte';
  import { P } from './power.svelte';

  let { w, close }: { w: Widget; close: () => void } = $props();
  let svg = $state<SVGSVGElement>();
  let menu = $state(false);

  const all = $derived(available(w));
  const on = $derived(chosen(w));
  // A state in words is recorded and saved, but has no line to draw.
  const drawn = $derived(on.filter(c => !c.text));
  const pts = $derived(W.trace[w.id] ?? []);
  const things = $derived([...new Set(all.map(c => c.thing))]);
  const names = $derived(fed(w).map(i => MB.nodes[i].name));
  const stacks = (c: Reading) => !!w.cfg.stack && !!c.part;
  // A stacked part keeps one colour on every node, since each node has its
  // own panel; anything else is coloured as its own line.
  const hue = (c: Reading) => (stacks(c) ? `part ${c.label}` : c.id);
  const hues = $derived([...new Set(drawn.map(hue))]);
  const colour = (c: Reading) => SERIES[hues.indexOf(hue(c)) % SERIES.length];
  const keyed = $derived(drawn.filter((c, i) => drawn.findIndex(x => hue(x) === hue(c)) === i));
  const fmt = (x: number | undefined, unit = '') => (x == null || !isFinite(x) ? '–' : unit === 'packets' ? String(Math.round(x)) : Math.abs(x) >= 100 ? x.toFixed(0) : Math.abs(x) >= 10 ? x.toFixed(1) : x.toFixed(2));
  const name = (c: Reading) => (names.length > 1 || c.thing !== names[0] ? `${c.thing} ${c.label.toLowerCase()}` : c.label);
  function toggle(id: string) {
    const c = (w.cfg.chans ?? []) as string[];
    w.cfg.chans = c.includes(id) ? c.filter(x => x !== id) : [...c, id];
  }

  // One panel a unit, never two scales on one axis; a node's stacked current
  // has a panel of its own, since two nodes' parts summed are no one's draw.
  const GAP = 24, L = 46, R = 10;
  // Drawn at the size the window gives it, so text stays the size it is set.
  let cw = $state(600), ch = $state(360);
  const W0 = $derived(Math.max(320, cw));
  const key = (c: Reading) => (stacks(c) ? `${c.thing} ${c.unit}` : c.unit);
  const units = $derived([...new Set(drawn.map(key))]);
  const t0 = $derived(pts.length ? pts[0].t : 0), t1 = $derived(pts.length ? pts[pts.length - 1].t : 1);
  const X = (t: number) => L + ((t - t0) / Math.max(1, t1 - t0)) * (W0 - L - R);
  function panel(u: string) {
    const cs = drawn.filter(c => key(c) === u), stack = cs.every(stacks);
    const tops = pts.map(s => (stack ? cs.reduce((a, c) => a + (s.v[c.id] ?? 0), 0) : Math.max(0, ...cs.map(c => s.v[c.id] ?? 0))));
    const top = Math.max(0, ...tops);
    // A share is never more than the whole, so its scale stops at 100.
    return { cs, stack, top: u === '%' ? Math.max(100, top) : top > 0 ? top * 1.12 : 1 };
  }
  // Parts of the current stack, so total and share read off one panel; lines
  // that tie are drawn a little apart so neither hides the other.
  function paths(u: string, k: number) {
    const { cs, stack, top } = panel(u), y0 = TOP + k * (PH + GAP), Y = (v: number) => y0 + PH - (v / top) * PH;
    // A stack starts where its parts were first read, not at a zero before.
    const ps = stack ? pts.filter(s => cs.some(c => s.v[c.id] != null)) : pts;
    const base = ps.map(() => 0);
    return cs.map((c, j) => {
      const nudge = stack ? 0 : (j - (cs.length - 1) / 2) * 1.5;
      if (!stack) {
        const got = pts.filter(s => s.v[c.id] != null);
        return { c, d: got.length ? 'M' + got.map(s => `${X(s.t).toFixed(1)} ${(Y(s.v[c.id]) + nudge).toFixed(1)}`).join(' L') : '', fill: false };
      }
      const line = ps.map((s, i) => `${X(s.t).toFixed(1)} ${Y(base[i] + (s.v[c.id] ?? 0)).toFixed(1)}`);
      const lower = ps.map((s, i) => `${X(s.t).toFixed(1)} ${Y(base[i]).toFixed(1)}`).reverse();
      ps.forEach((s, i) => (base[i] += s.v[c.id] ?? 0));
      return { c, d: ps.length ? 'M' + line.join(' L') + ' L' + lower.join(' L') + ' Z' : '', fill: true };
    });
  }
  // Room above the first plot for its unit, which is written over it.
  const TOP = 16;
  const PH = $derived(Math.max(90, (ch - TOP - 10) / Math.max(1, units.length) - GAP));
  const H = $derived(Math.max(1, units.length) * (PH + GAP) + TOP + 10);
  const clock = (ms: number) => { const s = Math.round(ms / 1000); return s >= 3600 ? `${Math.floor(s / 3600)}h${String(Math.floor((s % 3600) / 60)).padStart(2, '0')}` : `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`; };

  // Where each node's current went over the recording: its parts' averages,
  // as shares of their sum.
  const shares = $derived(names.map(name => {
    const ps = all.filter(c => c.part && c.thing === name);
    const avg = ps.map(c => { const xs = pts.map(s => s.v[c.id]).filter(x => x != null); return xs.length ? xs.reduce((a, b) => a + b, 0) / xs.length : c.value; });
    const sum = avg.reduce((a, b) => a + b, 0);
    return { name, est: P.by[name]?.measured_by !== 'hardware', sum, rows: ps.map((c, k) => ({ c, ma: avg[k], pct: sum > 0 ? (100 * avg[k]) / sum : 0 })).filter(r => r.ma > 0) };
  }).filter(s => s.rows.length));
</script>

<div class="rec">
  <header><h5>Recorder</h5><span>{names.join(', ') || 'not wired'}</span></header>
  {#if !names.length}
    <p class="why">Drag its socket onto a node.</p>
  {:else}
    <div class="ctl">
      <div class="pre" use:dismiss={() => (menu = false)}><button type="button" class="chip" aria-expanded={menu} onclick={() => (menu = !menu)}>Start from ▾</button>
        {#if menu}<div class="menu" role="menu">{#each PRESETS as [l], k}<button type="button" role="menuitem" onclick={() => { preset(w, k); menu = false; }}>{l}</button>{/each}</div>{/if}</div>
      <select aria-label="Time shown" value={w.cfg.span} onchange={e => (w.cfg.span = +(e.target as HTMLSelectElement).value)}>{#each SPANS as [l, s]}<option value={s}>{s ? `Last ${l}` : 'Whole run'}</option>{/each}</select>
      <label class="chk" title="Stack the parts of a node's current, so the top is its total"><input type="checkbox" bind:checked={w.cfg.stack} /> Stack</label>
    </div>
    <div class="body">
      <div class="pick" aria-label="Channels">
        {#each things as t}
          <div class="thing">{t}</div>
          {#each all.filter(c => c.thing === t) as c}
            {@const sel = ((w.cfg.chans ?? []) as string[]).includes(c.id)}
            <label class="ch" title={c.note || c.label}><input type="checkbox" checked={sel} onchange={() => toggle(c.id)} />
              <i style:background={sel ? colour(c) : 'transparent'}></i><span>{c.label}</span><b>{c.text ?? (c.has ? fmt(c.value, c.unit) : '–')}<small>{c.unit}</small></b></label>
          {/each}
        {/each}
      </div>
      <div class="chart">
        <div class="plot" bind:clientWidth={cw} bind:clientHeight={ch} style:min-height="{Math.max(1, units.length) * (90 + GAP) + TOP + 10}px">
        {#if !drawn.length}<p class="why">{on.length ? 'Recorded and saved; nothing to draw.' : 'Tick a channel.'}</p>
        {:else}
          <svg bind:this={svg} viewBox="0 0 {W0} {H}" width={W0} height={H} role="img" aria-label="Recorded channels against run time" font-family="Inter, sans-serif">
            <rect width={W0} height={H} fill="#0B0A12" />
            {#each units as u, k}
              {@const y0 = TOP + k * (PH + GAP)}{@const p = panel(u)}
              <rect x={L} y={y0} width={W0 - L - R} height={PH} fill="#07060c" rx="3" />
              {#each [0, 0.5, 1] as f}<line x1={L} x2={W0 - R} y1={y0 + PH - f * PH} y2={y0 + PH - f * PH} stroke="#1f1c2e" />
                <text x={L - 5} y={y0 + PH - f * PH + 3.5} text-anchor="end" font-size="11.5" fill="#9A93B8">{fmt(p.top * f)}</text>{/each}
              <text x={L} y={y0 - 2} font-size="12" fill="#C3B0FF">{u}</text>
              {#if pts.length > 1}{#each paths(u, k) as s}<path d={s.d} fill={s.fill ? colour(s.c) : 'none'} fill-opacity={s.fill ? 0.5 : 0} stroke={colour(s.c)} stroke-width="1.6" stroke-linejoin="round" />{/each}{/if}
            {/each}
            {#if pts.length > 1}<text x={L} y={H - 4} font-size="11.5" fill="#9A93B8">{clock(t0)}</text><text x={W0 - R} y={H - 4} text-anchor="end" font-size="11.5" fill="#9A93B8">{clock(t1)}</text>
            {:else}<text x={W0 / 2} y={H / 2} text-anchor="middle" font-size="13" fill="#9A93B8">Press Play</text>{/if}
          </svg>
        {/if}
        </div>
        {#if keyed.length > 1}<div class="legend">{#each keyed as c}<span title={c.note || undefined}><i style:background={colour(c)}></i>{stacks(c) ? c.label : name(c)}</span>{/each}</div>{/if}
        {#each shares as s}
          <div class="share">
            <div class="sh"><b>{s.name}</b>{#if s.est}<span class="tag" title="Estimated from time on air: the radio's two states only. On an emulated board it is measured, CPU and board included.">≈</span>{/if}{s.sum.toFixed(1)} mA</div>
            <div class="bar">{#each s.rows as r}<i style:flex={r.pct} style:background={on.some(x => x.id === r.c.id) ? colour(r.c) : '#4a4078'} title="{r.c.label}: {r.ma.toFixed(2)} mA"></i>{/each}</div>
            <div class="rows">{#each s.rows as r}<span title="{r.ma.toFixed(2)} mA">{r.c.label} <b>{r.pct.toFixed(r.pct < 1 ? 2 : 0)}%</b></span>{/each}</div>
          </div>
        {/each}
      </div>
    </div>
  {/if}
  <div class="btns">
    <button type="button" class="btn pri" onclick={() => (w.cfg.paused = !w.cfg.paused)}>{w.cfg.paused ? 'Record' : 'Pause'}</button>
    <button type="button" class="btn" disabled={!pts.length} title="Save the chart as a PNG picture" onclick={() => saveImage(w, svg, `${drawn.map(c => c.label).filter((l, i, a) => a.indexOf(l) === i).slice(0, 3).join(', ')} · ${names.join(', ')}`, keyed.map(c => ({ name: stacks(c) ? c.label : name(c), colour: colour(c) })))}>Save PNG…</button>
    <button type="button" class="btn" disabled={!pts.length} title="Save every reading as a CSV file, a column a channel" onclick={() => saveCsv(w)}>Save CSV…</button>
    <button type="button" class="btn" disabled={!pts.length} onclick={() => (W.trace[w.id] = [])}>Clear</button>
    <span class="n">{pts.length ? `${pts.length} readings` : ''}</span>
    <button type="button" class="btn ghost" onclick={close}>Done</button>
  </div>
</div>

<style>
  .rec{flex:1;min-width:0;display:flex;flex-direction:column}
  header{display:flex;gap:10px;align-items:baseline;margin-bottom:8px}
  h5{margin:0;font-size:min(14px,var(--ctl))}
  header span{font-size:13px;color:var(--dim)}
  .ctl{display:flex;gap:10px;align-items:center;flex-wrap:wrap;margin-bottom:10px;font-size:13px}
  .chk{display:flex;gap:5px;align-items:center;color:var(--dim)}
  .pre{position:relative}
  .menu{position:absolute;top:100%;left:0;z-index:5;background:var(--s2);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:4px;display:flex;flex-direction:column;min-width:170px}
  .menu button{all:unset;padding:7px 10px;border-radius:min(6px,var(--round));cursor:pointer;font-size:13px}
  .menu button:hover,.menu button:focus-visible{background:var(--s3)}
  .body{flex:1;min-height:0;display:grid;grid-template-columns:230px minmax(0,1fr);gap:16px}
  .pick{overflow:auto;padding-right:4px;min-height:0}
  .thing{font-size:12px;color:var(--crest);margin:8px 0 2px}
  .thing:first-child{margin-top:0}
  .ch{display:grid;grid-template-columns:16px 10px minmax(0,1fr) auto;gap:6px;align-items:center;font-size:12.5px;padding:3px 4px;border-radius:min(5px,var(--round));cursor:pointer}
  .ch:hover{background:var(--s2)}
  .ch i{width:10px;height:10px;border-radius:2px;border:1px solid var(--line2)}
  .ch b{font-family:'JetBrains Mono',monospace;font-weight:400;font-size:11.5px;color:var(--dim);white-space:nowrap}
  .ch span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
  .ch small{color:var(--faint);margin-left:3px}
  .chart{min-width:0;min-height:0;display:flex;flex-direction:column;overflow:auto}
  .plot{flex:1;min-height:220px;position:relative}
  .plot svg{position:absolute;inset:0}
  .legend{display:flex;flex-wrap:wrap;gap:4px 12px;font-size:12px;margin:6px 0 4px}
  .legend i{display:inline-block;width:10px;height:10px;border-radius:2px;margin-right:5px;vertical-align:-1px}
  .share{margin-top:10px}
  .sh{font-size:12.5px;margin-bottom:4px;display:flex;gap:6px;align-items:center}
  .tag{color:var(--faint);cursor:help;margin-right:-4px}
  .bar{display:flex;height:10px;gap:2px;border-radius:3px;overflow:hidden}
  .rows{display:flex;flex-wrap:wrap;gap:2px 12px;font-size:12px;margin-top:4px;color:var(--dim)}
  .rows b{color:var(--ink);font-weight:600}
  .btns{display:flex;flex-wrap:wrap;gap:8px;margin-top:12px;align-items:center}
  .n{font-size:12px;color:var(--faint);margin-left:auto}
  .why{font-size:12.5px;color:var(--faint);margin:6px 0 0}
</style>
