<script lang="ts">
  // The run laid out on time: a row for every node from the start, a ruler,
  // and the playhead at the clock. Bars are transmissions and ticks are
  // receptions, all from the session's own event log.
  import { D, S, KIND, run, toast } from './store.svelte';
  import { doit } from './nodeinfo';
  import { B } from './api';
  import { missed, stampMs } from './events';
  import { span, stamp, ticks } from './scale';
  import { says } from './controlmenu.svelte';
  import RunTo from './RunTo.svelte';
  import Icon from './Icon.svelte';
  import type { View } from './api';

  let { open }: { open: (id: number) => void } = $props();
  const ROW = 22;
  let wide = $state(60), q = $state(''), find = $state(false);
  let unfolded = $state<Record<string, boolean>>({});
  let box = $state<HTMLDivElement>(), top = $state(0), tall = $state(200), across = $state(600), ruler: HTMLDivElement;

  // A scroll bar that takes room makes the rows narrower than the ruler over
  // them, and the two have to agree on where a second is.
  let inner = $state(0), outer = $state(0);
  const [from, to] = $derived(wide ? span(S.t, wide) : [0, Math.max(60, S.t * 1.1)]);
  const at = (s: number) => (100 * (s - from)) / (to - from);
  const marks = $derived(ticks(from, to, Math.max(2, Math.floor(across / 80))));

  type Row = { name: string; i: number; part: '' | 'Sent' | 'Heard' | 'Missed' };
  const rows = $derived.by(() => {
    const out: Row[] = [], want = q.trim().toLowerCase();
    D.nodes.forEach((n, i) => {
      if (want && !n.name.toLowerCase().includes(want)) return;
      out.push({ name: n.name, i, part: '' });
      if (unfolded[n.name]) out.push({ name: n.name, i, part: 'Sent' }, { name: n.name, i, part: 'Heard' }, { name: n.name, i, part: 'Missed' });
    });
    return out;
  });
  // Only the rows in view are drawn: a national network has hundreds.
  const first = $derived(Math.max(0, Math.floor(top / ROW) - 2));
  const shown = $derived(rows.slice(first, first + Math.ceil(tall / ROW) + 4));
  type Ev = NonNullable<View['events']>[number];
  const inView = (e: Ev) => e.at / 1000 >= from && e.at / 1000 <= to;
  const sent = $derived(Map.groupBy((D.view?.sends ?? []).filter(e => e.from && inView(e)), e => e.from));
  const heard = $derived(Map.groupBy((D.events ?? []).filter(e => e.to && e.class !== 'sent' && inView(e)), e => e.to));

  const running = (i: number) => D.nodes[i]?.state === 'running';
  const silent = (i: number) => ['sdr-observer', 'emitter'].includes(D.nodes[i]?.kind);
  const flip = (i: number) => doit(false, running(i) ? 'node.stop' : 'node.start', { node: D.nodes[i].name, ...(running(i) ? {} : { wait: 'false' }) });
  function pick(i: number, add: boolean) {
    if (add && S.sel.kind === 'node') { if (!S.multi.includes(i)) S.multi = [...S.multi, i]; return; }
    S.sel = { kind: 'node', i }; S.multi = [];
  }

  // The playhead dragged ahead of the clock runs to there. A run cannot go
  // back, so behind it, the last packet sent by then is opened instead.
  let head = $state<number | null>(null);
  const timeAt = (x: number) => { const r = ruler.getBoundingClientRect(); return Math.max(0, from + ((to - from) * Math.min(1, Math.max(0, (x - r.left) / r.width)))); };
  function grab(e: PointerEvent) { if (e.button) return; ruler.setPointerCapture(e.pointerId); head = timeAt(e.clientX); }
  function letGo() {
    const t = head; head = null;
    if (t !== null) return go(t);
  }
  async function go(t: number) {
    if (Math.abs(t - S.t) < (to - from) / 200) return;
    if (t > S.t) return toast((await B.RunTo(t)).said);
    const last = (D.view?.sends ?? []).filter(e => e.at / 1000 <= t).at(-1);
    if (last) open(last.packet); else toast('Nothing was sent before then. A run only goes forward: Checkpoints keeps a moment to go back to.');
  }
  function key(e: KeyboardEvent) {
    const by = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
    if (by) { head = Math.max(from, Math.min(to, (head ?? S.t) + (by * (to - from)) / 60)); e.preventDefault(); e.stopPropagation(); }
    else if (e.key === 'Enter' && head !== null) letGo();
    else if (e.key === 'Escape' && head !== null) { head = null; e.stopPropagation(); }
  }
  const SPANS: [number, string][] = [[10, '10 s'], [60, '1 min'], [600, '10 min'], [3600, '1 hour'], [0, 'Whole run']];
  const about = (e: Ev) => `${stampMs(e.at)} from ${e.from}: ${e.class}${e.snr ? `, ${e.snr} dB SNR` : ''}`;
</script>

<div class="tl" style:--rowh="{ROW}px">
  <div class="head" style:padding-right="{outer - inner}px">
    <div class="left">
      <RunTo now={S.t} onBoard={false} big />
      <span class="sp"></span>
      <button type="button" class="s" aria-pressed={find} aria-label="Find a node's row" title="Show only the rows of nodes with this in their name" onclick={() => { find = !find; if (!find) q = ''; }}><Icon name="search" size={13} /></button>
      <select aria-label="How much time is shown" title="How much time the ruler covers" bind:value={wide}>{#each SPANS as [v, l]}<option value={v}>{l}</option>{/each}</select>
    </div>
    <div bind:this={ruler} bind:clientWidth={across} class="ruler" role="slider" tabindex="0" aria-label="Playhead" aria-valuemin={0} aria-valuemax={to} aria-valuenow={head ?? S.t} aria-valuetext={stamp(Math.round(head ?? S.t))}
      title="Drag the playhead ahead to run to that time, or back to open the last packet sent by then" use:says={{ params: () => ({ for_ms: 10000 }) }} data-verb="sim.run"
      onpointerdown={grab} onpointermove={e => { if (head !== null && e.buttons) head = timeAt(e.clientX); }} onpointerup={letGo} onpointercancel={() => (head = null)} onkeydown={key} onblur={() => (head = null)}>
      {#each marks as m}<span class="tk" style:left="{at(m)}%">{stamp(m)}</span>{/each}
      <i class="ph" class:far={head !== null} style:left="{at(head ?? S.t)}%">{#if head !== null}<b>{stamp(Math.round(head * 10) / 10)}</b>{/if}</i>
    </div>
  </div>
  {#if find}<!-- svelte-ignore a11y_autofocus --><input class="find" bind:value={q} autofocus placeholder="Rows of nodes named…" aria-label="Rows of nodes named" onkeydown={e => { if (e.key === 'Escape') { find = false; q = ''; e.stopPropagation(); } }} />{/if}
  <div class="rows" bind:this={box} bind:clientHeight={tall} bind:clientWidth={inner} bind:offsetWidth={outer} onscroll={e => (top = e.currentTarget.scrollTop)}>
    <div style:height="{rows.length * ROW}px" class="all">
      <div class="line" style:left="calc(var(--col) + (100% - var(--col)) * {at(head ?? S.t) / 100})"></div>
      {#each shown as r, k (r.name + r.part)}
        {@const tx = sent.get(r.name) ?? []}{@const rx = heard.get(r.name) ?? []}
        <div class="row" class:sel={S.sel.kind === 'node' && S.sel.i === r.i} class:part={!!r.part} style:top="{(first + k) * ROW}px">
          <div class="left">
            {#if r.part}<span class="pn">{r.part}</span><span class="n">{r.part === 'Sent' ? D.nodes[r.i]?.sent ?? 0 : r.part === 'Heard' ? D.nodes[r.i]?.heard ?? 0 : ''}</span>
            {:else}
              <button type="button" class="on" class:off={!running(r.i)} disabled={silent(r.i)} aria-label="{running(r.i) ? 'Stop' : 'Start'} {r.name}" title={silent(r.i) ? 'It runs no firmware' : running(r.i) ? 'Running: click to stop it' : 'Not running: click to start it'} onclick={() => flip(r.i)}></button>
              <span class="n">{r.i + 1}</span>
              <button type="button" class="tw" aria-expanded={!!unfolded[r.name]} aria-label="What {r.name} sent and heard" onclick={() => (unfolded[r.name] = !unfolded[r.name])}>{unfolded[r.name] ? '▾' : '▸'}</button>
              <button type="button" class="nm" title="{r.name}, {KIND[D.nodes[r.i]?.kind]?.[0] ?? ''}" onclick={e => pick(r.i, e.shiftKey)}>{r.name}</button>
            {/if}
          </div>
          <div class="track">
            {#if r.part !== 'Heard' && r.part !== 'Missed'}{#each tx as e}<button type="button" class="tx" tabindex="-1" style:left="{at(e.at / 1000)}%" title="{stampMs(e.at)} sent" aria-label="Sent at {stampMs(e.at)}" onclick={() => open(e.packet)}></button>{/each}{/if}
            {#if r.part !== 'Sent'}{#each rx as e}{#if !r.part || missed(e.class) === (r.part === 'Missed')}<button type="button" class="rx" class:miss={missed(e.class)} tabindex="-1" style:left="{at(e.at / 1000)}%" title={about(e)} aria-label="{e.class} from {e.from}" onclick={() => open(e.packet)}></button>{/if}{/each}{/if}
          </div>
        </div>
      {/each}
    </div>
  </div>
</div>

<style>
  .tl{--col:clamp(150px,24%,260px);flex:1;min-height:0;display:flex;flex-direction:column}
  .head{flex:none;display:flex;height:32px;border-bottom:1px solid var(--line);background:var(--sunk)}
  .left{flex:none;width:var(--col);display:flex;align-items:center;gap:4px;padding:0 6px;border-right:1px solid var(--line);overflow:hidden}
  .sp{flex:1}.s{border:0;background:none;color:var(--dim);padding:4px}.s[aria-pressed=true]{color:var(--crest)}
  .left select{border:0;background:none;color:var(--dim);padding:0 14px 0 0 !important;background-position:right 1px center !important;font-size:12px !important;min-height:0 !important;max-width:68px}
  .ruler{overflow:hidden;position:relative;flex:1;cursor:ew-resize;touch-action:none;outline-offset:-2px}
  .tk{position:absolute;bottom:4px;font:11px var(--mono);color:var(--faint);padding-left:4px;border-left:1px solid var(--line2);white-space:nowrap;pointer-events:none}
  .ph{position:absolute;top:0;bottom:0;width:0;border-left:1.5px solid var(--crest);pointer-events:none}
  .ph::before{content:"";position:absolute;left:-6px;top:0;width:11px;height:10px;background:var(--crest);clip-path:polygon(0 0,100% 0,100% 55%,50% 100%,0 55%)}
  .ph b{position:absolute;left:9px;top:0;background:var(--crest);color:var(--bg);font:11px var(--mono);padding:1px 5px;border-radius:2px;z-index:2}
  .find{flex:none;border:0;border-bottom:1px solid var(--line);background:var(--sunk);height:28px}
  .rows{flex:1;min-height:0;overflow:auto}.all{position:relative}
  .line{position:absolute;top:0;bottom:0;width:0;border-left:1.5px solid var(--crest);z-index:3;pointer-events:none}
  .row{position:absolute;left:0;right:0;height:var(--rowh);display:flex;border-bottom:1px solid var(--line)}
  .row:hover{background:var(--s2)}.row.sel{background:var(--tint)}
  .n{font:11px var(--mono);color:var(--faint);min-width:20px;text-align:right}
  .on{width:10px;height:10px;border-radius:50%;border:1px solid var(--pass);background:var(--pass);padding:0;flex:none}.on.off{background:none;border-color:var(--faint)}.on:disabled{opacity:.35}
  .tw{border:0;background:none;color:var(--dim);padding:0 2px;font-size:10px;width:16px;flex:none}
  .nm{border:0;background:none;padding:0;flex:1;text-align:left;font-size:12.5px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
  .pn{flex:1;padding-left:56px;font-size:12px;color:var(--dim)}
  .track{position:relative;flex:1;background:linear-gradient(var(--sunk),var(--sunk)) 0 3px/100% calc(100% - 6px) no-repeat}
  .tx,.rx{position:absolute;border:0;padding:0}
  .tx{z-index:1;top:5px;height:11px;width:6px;background:#FF7A3D;border-radius:2px}
  .rx{top:5px;height:11px;width:2px;background:var(--relay)}.rx.miss{background:var(--warn)}
</style>
