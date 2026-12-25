<script lang="ts">
  // The Devices shelf: three boards pictured, because a first bench wants an
  // obvious pick, then every board the session can emulate, from its own
  // profiles, each saying which roles have a published build for it. Nothing
  // here decides whether a board boots; the session's profiles and library do.
  import { DEVICES, PHONE, BOARD_DEV } from './bench.svelte';
  import BoardGlyph from './BoardGlyph.svelte';
  import { EMU, images, boardLabel, loadLibrary } from './emu.svelte';
  import { listArrived } from './fwwords';

  let { down, move, up, cancel, add }: { down: (e: PointerEvent, k: string) => void; move: (e: PointerEvent) => void; up: (e: PointerEvent) => void; cancel: () => void; add: (e: MouseEvent, k: string) => void } = $props();
  let open = $state(false), q = $state('');
  const ROLES = [['r', 'repeater'], ['c', 'companion'], ['s', 'room server']] as const;
  const featured = new Set(DEVICES.map(d => d.board));
  const name = boardLabel;
  const roles = (b: string) => ROLES.filter(([k]) => images(b, k).length).map(([, w]) => w);
  const listed = $derived(listArrived(EMU.lib));
  // With no list read, that none is known says nothing of what is published.
  const none = $derived(listed ? 'no build found yet' : 'list of builds not read yet');
  const noneWhy = $derived(listed ? 'No published build for this board has been found yet: Settings › Firmware can check for new releases.' : 'The list of published builds has not been read: it needs the internet. Opening this list asks again.');
  function unfold() { open = !open; if (open && !listed) loadLibrary(); }
  const rest = $derived(EMU.profiles.filter(p => !featured.has(p.board))
    .filter(p => !q.trim() || `${p.board} ${p.vendor} ${p.mcu} ${p.what}`.toLowerCase().includes(q.trim().toLowerCase()))
    .sort((a, b) => +!!roles(b.board).length - +!!roles(a.board).length || a.vendor.localeCompare(b.vendor) || a.board.localeCompare(b.board)));
</script>

<h4 style="margin-top:14px">Devices</h4>
<p class="note">Real boards, emulated, two at a time</p>
{#each DEVICES as d}
  <button type="button" class="part dpart" onpointerdown={e => down(e, d.id)} onpointermove={move} onpointerup={up} onpointercancel={cancel} onclick={e => add(e, d.id)}>
    <BoardGlyph screen={d.screen} />
    <span><b>{d.name}</b><small>{d.what}</small></span>
  </button>
{/each}
<button type="button" class="more" aria-expanded={open} onclick={unfold}>{open ? '▾' : '▸'} Every board ({EMU.profiles.length - featured.size} more)</button>
{#if open}
  <input class="find" bind:value={q} placeholder="Search boards: Heltec, nRF52, RAK…" aria-label="Search boards" />
  <div class="boards">
    {#each rest as p (p.board)}
      {@const r = roles(p.board)}
      <button type="button" class="part bpart" title={r.length ? `Drag onto the bench, or click to add. Published builds: ${r.join(', ')}.` : noneWhy}
        onpointerdown={e => down(e, BOARD_DEV + p.board)} onpointermove={move} onpointerup={up} onpointercancel={cancel} onclick={e => add(e, BOARD_DEV + p.board)}>
        <span><b>{name(p.board)}</b><small>{p.vendor} · {p.mcu}{p.screen ? ` · ${p.screen} screen` : ''}</small><small class:none={!r.length}>{r.length ? r.join(' · ') : none}</small></span>
      </button>
    {:else}<p class="note">No board matches.</p>{/each}
  </div>
{/if}
<button type="button" class="part dpart" onpointerdown={e => down(e, 'phone')} onpointermove={move} onpointerup={up} onpointercancel={cancel} onclick={e => add(e, 'phone')}>
  <svg width="28" height="28" viewBox="0 0 28 28" aria-hidden="true"><rect x="8" y="1" width="12" height="26" rx="3" fill="#101015" stroke="#3a3456" /><rect x="9.5" y="3" width="9" height="21" rx="1.5" fill="#f5f4f8" /><rect x="9.5" y="3" width="9" height="4" fill="#5B3BD6" /></svg>
  <span><b>{PHONE.name}</b><small>Drop on a companion: it talks to it over Bluetooth</small></span>
</button>

<style>
  .more{border:0;background:none;color:var(--crest);font-size:12.5px;padding:6px 2px 2px;text-align:left;cursor:pointer}
  .find{width:100%;margin-top:4px;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 9px;color:var(--ink);font-size:12.5px}
  .boards{max-height:300px;overflow:auto;padding-right:2px}
  .bpart{padding:6px 9px}
  .bpart small.none{color:var(--faint)}
</style>
