<script lang="ts">
  // A number in a property list: drag it to change it, click it to type, or
  // use the arrow keys. It is set once the drag ends, because most of these
  // measure every link again.
  import { untrack } from 'svelte';
  import { says } from './controlmenu.svelte';
  import { dragged, typed, within, type Range } from './drag';

  let { value, unit = '', label, tip = '', verb = '', params, onset, ...range }: Range & {
    value: number; unit?: string; label: string; tip?: string; verb?: string; params?: (v: number) => Record<string, unknown>; onset: (v: number) => unknown;
  } = $props();
  const was = untrack(() => value);
  let live = $state<number | null>(null), writing = $state(false), from = 0, at = 0;
  const now = $derived(live ?? value);
  function set(v: number) { if (v !== value) onset(v); }

  function down(e: PointerEvent) { if (e.button) return; (e.currentTarget as Element).setPointerCapture(e.pointerId); from = e.clientX; at = value; live = value; }
  function move(e: PointerEvent) { if (live != null) live = dragged(at, e.clientX - from, range, e); }
  function up(e: PointerEvent) {
    if (live == null) return;
    const v = live, still = Math.abs(e.clientX - from) < 4;
    live = null;
    if (still) writing = true; else set(v);
  }
  function key(e: KeyboardEvent) {
    const d = { ArrowUp: 1, ArrowRight: 1, ArrowDown: -1, ArrowLeft: -1 }[e.key];
    if (d) { e.preventDefault(); set(within(value + d * range.step * (e.shiftKey ? 10 : 1), range)); }
    else if (e.key === 'Enter' || /^[-\d]$/.test(e.key)) { e.preventDefault(); writing = true; }
  }
  function wrote(el: HTMLInputElement) { if (!writing) return; writing = false; const v = typed(el.value, range); if (v != null) set(v); }
  const pick = (el: HTMLInputElement) => { el.focus(); el.select(); };
</script>

{#if writing}
  <input class="num" aria-label={label} value={value} use:pick onblur={e => wrote(e.currentTarget)} onkeydown={e => { if (e.key === 'Enter') wrote(e.currentTarget); if (e.key === 'Escape') { writing = false; e.stopPropagation(); } }} />
{:else}
  <span class="num" role="spinbutton" tabindex="0" aria-label={label} aria-valuenow={now} aria-valuemin={range.min} aria-valuemax={range.max} title={tip} data-verb={verb || undefined}
    use:says={{ reset: value !== was ? () => set(was) : undefined, params: params && (() => params(value)) }}
    onpointerdown={down} onpointermove={move} onpointerup={up} onpointercancel={() => (live = null)} onkeydown={key}>{+now.toFixed(range.places ?? 6)}{unit ? (unit === '°' ? unit : ` ${unit}`) : ''}</span>
{/if}

<style>
  .num{color:var(--crest);font:400 12.5px var(--mono);text-align:right}
  span.num{cursor:ew-resize;touch-action:none;border-bottom:1px dotted color-mix(in srgb,var(--crest) 55%,transparent);white-space:nowrap}
  span.num:hover{border-bottom-style:solid}
  input.num{width:92px;background:var(--sunk);border:1px solid var(--crest);border-radius:var(--round);padding:2px 6px;min-height:24px}
</style>
