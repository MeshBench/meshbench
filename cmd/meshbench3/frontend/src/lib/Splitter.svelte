<script lang="ts">
  // The edge between two parts of the window: dragged, moved with the arrow
  // keys, and put back with a double click.
  import { UI, setSize } from './store.svelte';
  import { fit, START, STAGE, type Part } from './sizes';

  let { part, label }: { part: Part; label: string } = $props();
  let el: HTMLDivElement;
  let drag = $state<null | { from: number; size: number; room: number; k: number }>(null);
  const down = $derived(part === 'dock');

  // The room is what the part and the map have between them, less what the
  // map keeps; k undoes the text size, which scales what a pointer reports.
  function measure() {
    const host = el.parentElement!, r = host.getBoundingClientRect();
    const k = host.offsetWidth ? r.width / host.offsetWidth : 1;
    const others = part === 'dock' ? 0 : host.offsetWidth - (host.querySelector('.stage') as HTMLElement).offsetWidth - UI.sizes[part];
    const room = part === 'dock' ? (host.parentElement!.querySelector('.body') as HTMLElement).offsetHeight + host.offsetHeight - STAGE.h : host.offsetWidth - others - STAGE.w;
    return { room, k: k || 1 };
  }
  function start(e: PointerEvent) {
    if (e.button) return;
    e.preventDefault();
    el.setPointerCapture(e.pointerId);
    const now = el.parentElement!.querySelector(part === 'rail' ? '.rail' : part === 'side' ? '.insp' : '.dock') as HTMLElement | null;
    drag = { from: down ? e.clientY : e.clientX, size: now ? (down ? now.offsetHeight : now.offsetWidth) : UI.sizes[part], ...measure() };
  }
  function move(e: PointerEvent) {
    if (!drag) return;
    const d = ((down ? e.clientY : e.clientX) - drag.from) / drag.k;
    setSize(part, fit(part, drag.size + (part === 'rail' ? d : -d), drag.room));
  }
  function key(e: KeyboardEvent) {
    const by = { ArrowLeft: -1, ArrowUp: -1, ArrowRight: 1, ArrowDown: 1 }[e.key];
    if (!by || (down ? /Left|Right/ : /Up|Down/).test(e.key)) return;
    e.preventDefault();
    setSize(part, fit(part, UI.sizes[part] + (part === 'rail' ? by : -by) * 20, measure().room));
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex a11y_no_noninteractive_element_interactions -->
<div bind:this={el} class="split at-{part}" class:on={!!drag} role="separator" tabindex="0" aria-label={label} aria-orientation={down ? 'horizontal' : 'vertical'}
  aria-valuenow={UI.sizes[part]} title="Drag to resize. Double-click to put it back."
  onpointerdown={start} onpointermove={move} onpointerup={() => (drag = null)} onpointercancel={() => (drag = null)}
  ondblclick={() => setSize(part, START[part])} onkeydown={key}></div>

<style>
  .split{position:absolute;z-index:9;touch-action:none}
  .split::after{content:"";position:absolute;background:var(--crest);opacity:0;transition:opacity .12s}
  .split:hover::after,.split.on::after,.split:focus-visible::after{opacity:1}
  .split:focus-visible{outline:none}
  .at-rail,.at-side{top:0;bottom:0;width:9px;cursor:col-resize}
  .at-rail::after,.at-side::after{top:0;bottom:0;left:4px;width:2px}
  .at-rail{left:calc(var(--rail) - 5px)}
  .at-side{right:calc(var(--side) - 4px)}
  .at-dock{left:0;right:0;top:-4px;height:9px;cursor:row-resize}
  .at-dock::after{left:0;right:0;top:4px;height:2px}
  @media (max-width:760px){.split{display:none}}
</style>
