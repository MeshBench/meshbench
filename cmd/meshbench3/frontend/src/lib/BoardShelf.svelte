<script lang="ts">
  // The Devices shelf: three boards pictured, because a first bench wants an
  // obvious pick, then every board the session can emulate, from its own
  // profiles, each saying which roles have a published build for it. Nothing
  // here decides whether a board boots; the session's profiles and library do.
  import { DEVICES, PHONE, BOARD_DEV } from './bench.svelte';
  import { EMU, images } from './emu.svelte';

  let { down, move, up }: { down: (e: PointerEvent, k: string) => void; move: (e: PointerEvent) => void; up: (e: PointerEvent) => void } = $props();
  let open = $state(false), q = $state('');
  const ROLES = [['r', 'repeater'], ['c', 'companion'], ['s', 'room server']] as const;
  const featured = new Set(DEVICES.map(d => d.board));
  const name = (b: string) => b.replace(/_/g, ' ');
  const roles = (b: string) => ROLES.filter(([k]) => images(b, k).length).map(([, w]) => w);
  const rest = $derived(EMU.profiles.filter(p => !featured.has(p.board))
    .filter(p => !q.trim() || `${p.board} ${p.vendor} ${p.mcu} ${p.what}`.toLowerCase().includes(q.trim().toLowerCase()))
    .sort((a, b) => +!!roles(b.board).length - +!!roles(a.board).length || a.vendor.localeCompare(b.vendor) || a.board.localeCompare(b.board)));
</script>

<h4 style="margin-top:14px">Devices</h4>
<p class="note">Real boards, emulated, two at a time</p>
{#each DEVICES as d}
  <button type="button" class="part dpart" onpointerdown={e => down(e, d.id)} onpointermove={move} onpointerup={up}>
    <svg width="28" height="28" viewBox="0 0 28 28" aria-hidden="true">
      {#if d.screen === 'tft'}<rect x="2" y="5" width="24" height="19" rx="3" fill="#1c1a24" stroke="#3a3456" /><rect x="5" y="7" width="18" height="9" fill="#14324d" /><rect x="5" y="18" width="18" height="4" rx="1" fill="#2b2835" />
      {:else if d.screen === 'oled'}<rect x="2" y="8" width="24" height="13" rx="2" fill="#0f2a1e" stroke="#2c4a3a" /><rect x="5" y="10" width="14" height="8" fill="#000" /><line x1="7" y1="13" x2="16" y2="13" stroke="#BFE9FF" />
      {:else}<rect x="3" y="7" width="22" height="15" rx="3" fill="#1d1f24" stroke="#3a3d45" /><circle cx="9" cy="17" r="2" fill="#FF7A3D" /><circle cx="15" cy="17" r="2" fill="#2EBD6B" />{/if}
    </svg>
    <span><b>{d.name}</b><small>{d.what}</small></span>
  </button>
{/each}
<button type="button" class="more" aria-expanded={open} onclick={() => (open = !open)}>{open ? '▾' : '▸'} Every board ({EMU.profiles.length - featured.size} more)</button>
{#if open}
  <input class="find" bind:value={q} placeholder="Search boards: Heltec, nRF52, RAK…" aria-label="Search boards" />
  <div class="boards">
    {#each rest as p (p.board)}
      {@const r = roles(p.board)}
      <button type="button" class="part bpart" title={r.length ? `Drag onto the bench, or click to add. Published builds: ${r.join(', ')}.` : 'No published build for this board has been found yet: Firmware › Sources can look for one.'}
        onpointerdown={e => down(e, BOARD_DEV + p.board)} onpointermove={move} onpointerup={up}>
        <span><b>{name(p.board)}</b><small>{p.vendor} · {p.mcu}{p.screen ? ` · ${p.screen} screen` : ''}</small><small class:none={!r.length}>{r.length ? r.join(' · ') : 'no build found yet'}</small></span>
      </button>
    {:else}<p class="note">No board matches.</p>{/each}
  </div>
{/if}
<button type="button" class="part dpart" onpointerdown={e => down(e, 'phone')} onpointermove={move} onpointerup={up}>
  <svg width="28" height="28" viewBox="0 0 28 28" aria-hidden="true"><rect x="8" y="1" width="12" height="26" rx="3" fill="#101015" stroke="#3a3456" /><rect x="9.5" y="3" width="9" height="21" rx="1.5" fill="#f5f4f8" /><rect x="9.5" y="3" width="9" height="4" fill="#5B3BD6" /></svg>
  <span><b>{PHONE.name}</b><small>Drop on a companion: it talks to it over Bluetooth</small></span>
</button>

<style>
  .more{border:0;background:none;color:var(--crest);font-size:12.5px;padding:6px 2px 2px;text-align:left;cursor:pointer}
  .find{width:100%;margin-top:4px;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:6px 9px;color:var(--ink);font-size:12.5px}
  .boards{max-height:300px;overflow:auto;padding-right:2px}
  .bpart{padding:6px 9px}
  .bpart small.none{color:var(--faint)}
</style>
