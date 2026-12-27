<script lang="ts">
  // Everything that can go on a breadboard, as a tree to search and fold. A
  // part is dragged on, clicked, or added from the keyboard, by the bench's
  // own hands; a saved board or a layout replaces what is there.
  import { PARTS, INSTRUMENTS, DEVICES, PHONE, BOARD_DEV, TEMPLATES } from './bench.svelte';
  import { KCOL } from './store.svelte';
  import { EMU, images, boardLabel, loadLibrary } from './emu.svelte';
  import { listArrived } from './fwwords';
  import { BS, listBoards, openSavedBoard, startFrom } from './savedboards.svelte';
  import { family, rows, search, type Branch } from './partstree';
  import { manual } from './panels.svelte';
  import Icon from './Icon.svelte';
  import MenuButton from './MenuButton.svelte';

  type Hands = { down: (e: PointerEvent, k: string) => void; move: (e: PointerEvent) => void; up: (e: PointerEvent) => void; cancel: () => void; add: (e: MouseEvent, k: string) => void };
  let { hands, testing }: { hands: Hands; testing: () => void } = $props();
  let q = $state(''), open = $state<Record<string, boolean>>({ Nodes: true, Boards: true, Power: true, Instruments: true });

  const ROLES = [['r', 'repeater'], ['c', 'companion'], ['s', 'room server']] as const;
  const featured = new Set(DEVICES.map(d => d.board));
  const listed = $derived(listArrived(EMU.lib));
  function builds(b: string) {
    const r = ROLES.filter(([k]) => images(b, k).length).map(([, w]) => w);
    return r.length ? `Published builds: ${r.join(', ')}.` : listed ? 'No published build found yet. Settings, Firmware can check for new releases.' : 'The list of published builds has not been read: it needs the internet.';
  }
  const POWER = new Set(['battery', 'solar', 'usb']);
  const inst = (x: (typeof INSTRUMENTS)[number]) => ({ id: x.id, name: x.name, tip: `${x.what}. Drop it near a node to wire it up.`, mark: x.wire });
  const tree = $derived.by((): Branch[] => {
    const by = new Map<string, Branch>();
    for (const p of EMU.profiles) {
      if (featured.has(p.board)) continue;
      const f = family(p.mcu), b = by.get(f) ?? { name: f, items: [] };
      by.set(f, b);
      b.items.push({ id: BOARD_DEV + p.board, name: boardLabel(p.board), tip: `${p.vendor}, ${p.mcu}${p.screen ? `, ${p.screen} screen` : ''}. ${builds(p.board)}`, words: `${p.board} ${p.what}` });
    }
    for (const b of by.values()) b.items.sort((x, y) => x.name.localeCompare(y.name));
    return [
      { name: 'Nodes', items: PARTS.map(p => ({ id: p.k, name: p.name, tip: `${p.what}.`, mark: KCOL[p.k] })) },
      { name: 'Boards', items: DEVICES.map(d => ({ id: d.id, name: d.name, tip: `${d.what}. The real board, emulated; two run at a time.`, words: d.board })), sub: [...by.values()].sort((a, b) => a.name.localeCompare(b.name)) },
      { name: 'Power', items: INSTRUMENTS.filter(x => POWER.has(x.id)).map(inst) },
      { name: 'Instruments', items: INSTRUMENTS.filter(x => !POWER.has(x.id)).map(inst) },
      { name: 'Phone app', items: [{ id: PHONE.id, name: PHONE.name, tip: 'Drop it on a companion: it talks to it over Bluetooth.' }] },
      { name: 'Layouts', items: Object.entries(TEMPLATES).map(([id, t]) => ({ id: `layout:${id}`, name: t.label, tip: `${t.what}. Takes the place of what is on the bench.` })) },
      { name: 'Saved boards', items: BS.list.map(n => ({ id: `saved:${n}`, name: n, tip: 'A breadboard you saved. Opens in place of this one.' })) },
    ];
  });
  $effect(() => { void listBoards(); });
  const lines = $derived(rows(search(tree, q), k => !!q.trim() || !!open[k]));
  function fold(k: string) { open[k] = !open[k]; if (k.startsWith('Boards') && open[k] && !listed) loadLibrary(); }
  const whole = (id: string) => id.startsWith('layout:') || id.startsWith('saved:');
  function take(id: string) { if (id.startsWith('layout:')) startFrom(id.slice(7)); else void openSavedBoard(id.slice(6)); }
  const menu = () => [
    { label: 'Fold everything', act: () => { open = {}; } }, { label: 'Unfold the groups', act: () => { open = Object.fromEntries(tree.map(b => [b.name, true])); } }, { rule: true as const },
    { label: 'Clear the bench', act: () => startFrom('') }, { label: 'Test a branch or PR…', act: testing }, { rule: true as const },
    { label: 'Help with this panel', act: () => manual('breadboard') },
  ];
</script>

<aside class="tray" aria-label="Parts">
  <div class="head"><span class="tab">Parts</span><MenuButton items={menu} label="Panel menu" cls="more">≡</MenuButton></div>
  <label class="find"><Icon name="search" size={13} /><input bind:value={q} placeholder="Search" aria-label="Search parts" title="By name, maker or chip: Heltec, nRF52, battery…" /></label>
  <div class="tree" role="tree" aria-label="Parts">
    {#each lines as r (r.key)}
      {#if r.leaf}
        {@const l = r.leaf}
        <button type="button" role="treeitem" aria-selected="false" aria-level={r.depth + 1} class="leaf" style:padding-left="{12 + r.depth * 14}px" title={l.tip}
          onpointerdown={e => { if (!whole(l.id)) hands.down(e, l.id); }} onpointermove={hands.move} onpointerup={hands.up} onpointercancel={hands.cancel}
          onclick={e => (whole(l.id) ? take(l.id) : hands.add(e, l.id))}><i style:background={l.mark ?? 'var(--line2)'} class:sq={!l.mark}></i>{l.name}</button>
      {:else}
        <button type="button" role="treeitem" aria-selected="false" aria-level={r.depth + 1} aria-expanded={r.open} class="fold" class:top={!r.depth} style:padding-left="{8 + r.depth * 14}px" onclick={() => fold(r.key)}><b aria-hidden="true"></b>{r.name}</button>
      {/if}
    {:else}<p>Nothing matches</p>{/each}
  </div>
</aside>

<style>
  .tray{background:var(--s1);display:flex;flex-direction:column;min-height:0;border-right:4px solid var(--bg)}
  .head{display:flex;align-items:center;justify-content:space-between;background:var(--sunk);border-bottom:1px solid var(--line);min-height:30px;flex:none}
  .tab{padding:5px 11px;border-bottom:2px solid var(--crest);background:var(--s1);font-size:13px}
  .head :global(.more){border:0;background:none;color:var(--dim);padding:4px 11px}
  .find{display:flex;align-items:center;gap:6px;margin:8px;padding:0 8px;background:var(--sunk);border:1px solid var(--line);border-radius:var(--round);color:var(--faint);flex:none}
  .find input{border:0;background:none;flex:1;padding:4px 0 !important;color:var(--ink)}.find input:focus{outline:none}.find:focus-within{border-color:var(--crest)}
  .tree{overflow:auto;flex:1;padding-bottom:8px}
  .tree button{display:flex;align-items:center;gap:8px;width:100%;border:0;background:none;text-align:left;min-height:25px;font-size:13px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .tree button:hover{background:var(--s2);color:var(--ink)}
  .fold.top{color:var(--ink);font-weight:600;border-top:1px solid var(--line)}
  .fold b{border:4px solid transparent;border-left:6px solid var(--dim);width:0;height:0;flex:none}[aria-expanded=true] b{transform:rotate(90deg) translate(1px,2px)}
  .leaf{touch-action:none;cursor:grab}.leaf i{width:9px;height:9px;border-radius:50%;flex:none}.leaf i.sq{border-radius:2px}
  p{margin:8px 12px;color:var(--faint);font-size:12.5px}
  :global([data-theme=light]) i{box-shadow:0 0 0 1px var(--edge)}
</style>
