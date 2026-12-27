<script lang="ts">
  // A menu against the button that opened it, or against the line of another
  // menu. Arrow keys move, right opens more, left and Escape go back.
  import { beside } from './floating';
  import { within } from './hand';
  import { isLine, making, next, type Item } from './menus';
  import Self from './Menu.svelte';

  let { items, by = null, label, close, side = false, back }: { items: Item[]; by?: HTMLElement | null; label: string; close: () => void; side?: boolean; back?: () => void } = $props();
  let el: HTMLDivElement, at = $state(-1), sub = $state(-1);
  const lineAt = (i: number) => el?.querySelector(`:scope > .ln[data-i="${i}"]`) as HTMLButtonElement | null;
  function go(i: number) { at = i; lineAt(i)?.focus(); }
  $effect(() => { if (el) go(next(items, -1, 1)); });
  function choose(i: number) {
    const it = items[i];
    if (!isLine(it) || it.off) return;
    // Pointing at it opened it already, so a click, or a touch, leaves it open.
    if (it.sub) { sub = i; return; }
    close(); it.act?.();
  }
  // Pointing at a line opens what it holds and shuts what another held. On the
  // way to an open submenu the mouse crosses other lines, and those wait until
  // it has stopped on one.
  let was = { x: 0, y: 0 }, wait: ReturnType<typeof setTimeout> | undefined;
  $effect(() => () => clearTimeout(wait));
  function point(i: number) { const it = items[i]; at = i; sub = isLine(it) && it.sub && !it.off ? i : -1; }
  function enter(i: number, e: PointerEvent) {
    clearTimeout(wait);
    const open = sub >= 0 && sub !== i ? lineAt(sub)?.nextElementSibling : null;
    if (!open || !making(was, { x: e.clientX, y: e.clientY }, open.getBoundingClientRect())) return point(i);
    wait = setTimeout(() => { if (lineAt(i)?.matches(':hover')) point(i); }, 300);
  }
  function key(e: KeyboardEvent) {
    const it = items[at];
    if (e.key === 'ArrowDown') go(next(items, at, 1));
    else if (e.key === 'ArrowUp') go(next(items, at, -1));
    else if (e.key === 'ArrowRight' && it && isLine(it) && it.sub) sub = at;
    else if (e.key === 'ArrowLeft' && back) back();
    else if (e.key === 'Escape') (back ?? close)();
    else return;
    e.preventDefault(); e.stopPropagation();
  }
  function flyout(node: HTMLElement) {
    const b = by!.getBoundingClientRect(), k = b.width && by!.offsetWidth ? b.width / by!.offsetWidth : 1;
    const right = b.right / k + node.offsetWidth < innerWidth / k;
    node.style.position = 'fixed'; node.style.overflowY = 'auto'; node.style.maxHeight = `${innerHeight / k - 12}px`;
    node.style.left = `${right ? b.right / k - 2 : Math.max(6, b.left / k - node.offsetWidth + 2)}px`;
    node.style.top = `${within(b.top / k - 5, 6, innerHeight / k - node.offsetHeight - 6)}px`;
  }
  const place = (node: HTMLElement) => (side ? flyout(node) : beside(node, by));
</script>

<!-- svelte-ignore a11y_interactive_supports_focus -->
<div bind:this={el} class="menu" role="menu" aria-label={label} use:place onkeydown={key} onpointermove={e => (was = { x: e.clientX, y: e.clientY })}>
  {#each items as it, i}
    {#if 'rule' in it}<hr />
    {:else if 'head' in it}<h5>{it.head}</h5>
    {:else}
      <button type="button" class="ln" data-i={i} tabindex={at === i ? 0 : -1} role={it.on === undefined ? 'menuitem' : 'menuitemcheckbox'} aria-checked={it.on} aria-disabled={it.off || undefined} aria-haspopup={it.sub ? 'menu' : undefined} aria-expanded={it.sub ? sub === i : undefined}
        title={it.tip} class:off={it.off} onpointerenter={e => enter(i, e)} onclick={() => choose(i)}>
        <span class="ck">{it.on ? '✓' : ''}</span><span class="t">{it.label}{#if it.code}<code>{it.code}</code>{/if}</span>{#if it.key}<kbd>{it.key}</kbd>{/if}{#if it.sub}<span class="ar">▸</span>{/if}
      </button>
      {#if it.sub && sub === i}<Self items={it.sub} by={lineAt(i)} label={it.label} side {close} back={() => { sub = -1; go(i); }} />{/if}
    {/if}
  {/each}
</div>

<style>
  .menu{position:fixed;z-index:60;min-width:210px;max-width:360px;background:var(--s2);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:4px;box-shadow:0 12px 34px rgba(0,0,0,.55)}
  .ln{display:flex;width:100%;align-items:center;gap:8px;border:0;background:none;text-align:left;padding:4px 10px 4px 4px;min-height:26px;border-radius:min(5px,var(--round));font-size:13px;outline-offset:-2px}
  .ln:focus,.ln:hover,.ln[aria-expanded=true]{background:var(--s3)}.ln:focus:not(:focus-visible){outline:none}
  .ln.off{color:var(--faint);cursor:default;background:none}
  .ck{width:14px;text-align:center;font-size:12px;color:var(--crest)}.t{flex:1}.t code{display:block;color:var(--faint);font-size:11px}
  .ar{color:var(--faint);font-size:10px}kbd{border:0;background:none;color:var(--faint);padding:0;white-space:nowrap}
  hr{border:0;border-top:1px solid var(--line);margin:4px 2px}h5{margin:6px 10px 2px 26px;font:600 11.5px var(--body);color:var(--faint)}
</style>
