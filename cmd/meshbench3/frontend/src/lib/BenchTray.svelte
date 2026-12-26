<script lang="ts">
  // What can be put on the breadboard: parts, boards and instruments, each
  // dragged on, clicked, or added from the keyboard. What a hand on one does
  // is the bench's, which knows where it was let go.
  import { PARTS, INSTRUMENTS } from './bench.svelte';
  import { KCOL } from './store.svelte';
  import BoardShelf from './BoardShelf.svelte';

  type Hands = { down: (e: PointerEvent, k: string) => void; move: (e: PointerEvent) => void; up: (e: PointerEvent) => void; cancel: () => void; add: (e: MouseEvent, k: string) => void };
  let { hands }: { hands: Hands } = $props();
</script>

<aside class="tray" aria-label="Parts">
  <h4>Parts</h4>
  <p class="note">Drag onto the bench, or click to add</p>
  {#each PARTS as p}
    <button type="button" class="part" onpointerdown={e => hands.down(e, p.k)} onpointermove={hands.move} onpointerup={hands.up} onpointercancel={hands.cancel} onclick={e => hands.add(e, p.k)}>
      <svg width="28" height="28" viewBox="-14 -14 28 28" aria-hidden="true"><circle r="13" fill="#13111D" stroke="#3a3456" />
        {#if p.k === 'c'}<rect x="-5" y="-5" width="10" height="10" rx="2" fill={KCOL.c} />{:else if p.k === 's'}<path d="M0 -6L6 0L0 6L-6 0Z" fill={KCOL.s} />{:else if p.k === 'o'}<circle r="5" fill="none" stroke={KCOL.o} stroke-width="2" />{:else}<circle r="5.5" fill={KCOL.r} />{/if}</svg>
      <span><b>{p.name}</b><small>{p.what}</small></span>
    </button>
  {/each}
  <BoardShelf {...hands} />
  <h4 style="margin-top:14px">Instruments</h4>
  <p class="note">Drop near a node to wire it up</p>
  <div class="insts">
    {#each INSTRUMENTS as d}
      <button type="button" class="inst" title={d.what} onpointerdown={e => hands.down(e, d.id)} onpointermove={hands.move} onpointerup={hands.up} onpointercancel={hands.cancel} onclick={e => hands.add(e, d.id)}>
        <i style:background={d.wire}></i>{d.name}
      </button>
    {/each}
  </div>
  <h4 style="margin-top:14px">Links</h4>
  <ul class="legend">
    <li><i style="background:#8B6CFF;height:3px"></i>Strong</li>
    <li><i style="background:#6b5bb0;height:2px"></i>OK</li>
    <li><i style="border-top:2px dashed #4a4370"></i>Weak, loses some</li>
  </ul>
  <p class="note">Nodes hear only who they are linked to. Drag from a node's small handle to another node to link them, and from an instrument's socket to the node it powers or measures.</p>
</aside>

<style>
  .tray{border-right:1px solid var(--line);background:var(--s1);padding:12px;overflow:auto}
  .tray :global(h4){font:600 12.5px var(--body);color:var(--faint);margin:0 0 4px}
  .tray :global(.part){display:flex;gap:10px;align-items:center;width:100%;text-align:left;border:1px solid var(--line);background:var(--s2);border-radius:min(10px,var(--round));padding:8px;margin-top:6px;touch-action:none;cursor:grab}
  .tray :global(.part:hover){border-color:var(--crest)}
  .tray :global(.dpart){padding:6px 8px}
  .insts{display:flex;flex-wrap:wrap;gap:4px;margin-top:4px}
  .inst{display:inline-flex;align-items:center;gap:6px;border:1px solid var(--line);background:var(--s2);border-radius:min(999px,var(--round));padding:4px 10px;font-size:12.5px;touch-action:none;cursor:grab}
  .inst:hover{border-color:var(--crest)}
  .inst i{width:10px;height:3px;border-radius:2px}
  .tray :global(.part span){display:flex;flex-direction:column;line-height:1.25}.tray :global(.part b){font-weight:600;font-size:min(13.5px,var(--ctl))}.tray :global(.part small){color:var(--dim);font-size:11.5px}
  .legend{list-style:none;margin:6px 0;padding:0;font-size:12.5px;color:var(--dim)}
  .legend li{display:flex;align-items:center;gap:8px;margin:5px 0}
  .legend i{display:inline-block;width:26px}
</style>
