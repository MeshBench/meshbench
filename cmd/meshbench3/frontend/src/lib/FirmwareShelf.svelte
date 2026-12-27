<script lang="ts">
  // Pick what it runs on, then see every build for it, whoever publishes it
  // and whether or not it is here yet. The lines are the session's, joined
  // from the sources and the library (firmware.devices, firmware.shelf).
  import { untrack } from 'svelte';
  import { B } from './api';
  import { askAt, type Place } from './places.svelte';
  import { toast } from './store.svelte';
  import BoardGlyph from './BoardGlyph.svelte';
  import FirmwareLine from './FirmwareLine.svelte';
  import { boardLabel } from './emu.svelte';
  import { HOST, matches, roleWord, type Device, type Group, type Line } from './fwwords';

  type Profile = { board: string; mcu: string; vendor: string; what: string; screen: string; power_measured: boolean };
  const MAX = 40, ROLES = [['', 'Any'], ['simple_repeater', 'Repeater'], ['companion_radio', 'Companion'], ['simple_room_server', 'Room server'], ['other', 'Other']] as const;
  // first is the role to open on.
  let { first = '', device = $bindable(HOST), source = $bindable(''), sources, groups, place, turn, onchange }: { place?: Place; first?: string; device?: string; source?: string; sources: { id: string; name: string }[]; groups: Group[]; turn: number; onchange: () => Promise<void> | void } = $props();
  let devices = $state<Device[]>([]), profiles = $state<Record<string, Profile>>({}), lines = $state<Line[]>([]);
  let q = $state(''), role = $state(untrack(() => first)), variant = $state(''), here = $state(false), far = $state(false), reading = $state(true);
  const finding = $derived(!!q.trim());
  // The filters as the session takes them; firmware.devices and
  // firmware.shelf narrow by the same ones, so the boards listed are the ones
  // with something to show.
  const filter = $derived({ ...(source ? { source } : {}), ...(role ? { role } : {}), ...(role === 'companion_radio' && variant ? { variant } : {}), ...(here ? { on_disk: true } : {}) });
  const filtered = $derived(Object.keys(filter).length > 0 || finding);
  function clear() { q = ''; role = ''; variant = ''; here = false; source = ''; }

  $effect(() => { B.Ask('board.profiles', {}).then(r => { profiles = Object.fromEntries((((r.value as any)?.boards ?? []) as Profile[]).map(p => [p.board, p])); }); });
  $effect(() => { void turn; askAt(place, 'firmware.devices', filter as any).then(r => { if (r.ok) devices = ((r.value as any)?.devices ?? []) as Device[]; else toast(r.said); }); });
  // A search looks through every device, whichever is picked.
  const scope = $derived(finding ? '' : device);
  $effect(() => {
    void turn; const d = scope, f = filter; let gone = false;
    reading = true;
    askAt(place, 'firmware.shelf', { ...f, ...(d ? { device: d } : {}) } as any).then(r => { if (!gone) { lines = ((r.value as any)?.lines ?? []) as Line[]; reading = false; } });
    return () => { gone = true; };
  });
  const name = (d: string) => (d === HOST ? 'This computer' : boardLabel(d));
  const shown = $derived(!finding ? lines : lines.map(l => ({ ...l, builds: l.builds.filter(b => matches(q, l, b, name(l.device))) })).filter(l => l.builds.length));
  const view = $derived(shown.slice(0, MAX));
  const roles = $derived([...new Set(view.map(l => l.role))]);
  const mine = $derived(devices.filter(d => d.device !== HOST && d.runs_here && (d.on_disk || d.in_use)));
  const rest = $derived(devices.filter(d => d.device !== HOST && d.runs_here && !d.on_disk && !d.in_use));
  const real = $derived(devices.filter(d => !d.runs_here));
  function pick(d: string) { device = d; q = ''; }
  const p = $derived(profiles[device]);
  const count = $derived(shown.length > MAX ? `The first ${MAX} of ${shown.length}. Another filter narrows it.` : '');
</script>

{#snippet dev(d: Device)}
  <button type="button" class="d" aria-label={d.on_disk ? `${name(d.device)}, ${d.on_disk} downloaded` : name(d.device)} aria-current={!finding && device === d.device} onclick={() => pick(d.device)}>
    <BoardGlyph host={d.device === HOST} screen={profiles[d.device]?.screen} size={24} />
    <span>{name(d.device)}</span>{#if d.on_disk}<small title={`${d.on_disk} downloaded`}>{d.on_disk}</small>{/if}
  </button>
{/snippet}

<div class="filters" role="search" aria-label="Filter the builds">
  <input type="search" bind:value={q} placeholder="Search a board, a publisher, a version" aria-label="Search every build" />
  <label>Source<select bind:value={source}><option value="">Every source</option>{#each sources as s (s.id)}<option value={s.id}>{s.name}</option>{/each}<option value="yours">Your own builds</option></select></label>
  <div class="seg" role="group" aria-label="Type">{#each ROLES as [v, l]}<button type="button" aria-pressed={role === v} onclick={() => (role = v)}>{l}</button>{/each}</div>
  {#if role === 'companion_radio'}<label>Connects by<select bind:value={variant}><option value="">Any</option><option value="usb">USB</option><option value="ble">Bluetooth</option><option value="wifi">Wi-Fi</option></select></label>{/if}
  <label class="tick"><input type="checkbox" bind:checked={here} /> Downloaded</label>
  {#if filtered}<button type="button" class="btn ghost" onclick={clear}>Clear</button>{/if}
</div>
<div class="shelf">
  <nav aria-label="Board">
    <button type="button" class="d any" aria-current={!finding && device === ''} onclick={() => pick('')}><span>Every device</span></button>
    {#each devices.filter(d => d.device === HOST) as d}{@render dev(d)}{/each}
    {#if mine.length}<h5>Boards you have builds for</h5>{#each mine as d (d.device)}{@render dev(d)}{/each}{/if}
    {#if rest.length}<h5>{mine.length ? 'Other boards' : 'Boards'}</h5>{#each rest as d (d.device)}{@render dev(d)}{/each}{/if}
    {#if real.length}<button type="button" class="far" aria-expanded={far} title="Boards MeshBench does not emulate: their builds are for flashing onto the real thing" onclick={() => (far = !far)}>{far ? 'Hide' : 'Show'} {real.length} it cannot run</button>
      {#if far}{#each real as d (d.device)}{@render dev(d)}{/each}{/if}{/if}
  </nav>

  <div class="pane">
    <div class="what">
      {#if finding}<div><h4>“{q.trim()}” on every device</h4><p>{count}</p></div>
      {:else if !device}<div><h4>Every device</h4><p>{count || 'Pick a board on the left to see only its builds.'}</p></div>
      {:else}<BoardGlyph host={device === HOST} screen={p?.screen} size={52} />
        <div><h4>{name(device)}</h4><p>{#if device === HOST}MeshCore built for your computer. A whole network can run it, and a run repeats exactly.{:else if p}{p.what}. The board’s own image runs in an emulator, one or two at a time{p.power_measured ? ', with its power measured' : ''}.{:else}MeshBench does not emulate this board, so these are for flashing onto a real one.{/if}</p></div>{/if}
    </div>
    {#each roles as r (r)}
      <h5 class="role">{roleWord(r)}</h5>
      {#each view.filter(l => l.role === r) as l (`${l.device}|${l.source}|${l.variant}`)}<FirmwareLine line={l} {groups} {place} named={!scope} {onchange} />{/each}
    {:else}
      {#if reading}<p class="note">Reading the builds…</p>
      {:else if filtered}<p class="none">Nothing matches{finding ? '' : ` for ${device ? name(device) : 'any device'}`}. <button type="button" class="btn" onclick={clear}>Clear the filters</button></p>
      {:else}<p class="none">No build found yet. Press Check for new releases to look.</p>{/if}
    {/each}
  </div>
</div>

<style>
  .filters{display:flex;gap:10px 14px;align-items:center;flex-wrap:wrap}
  .filters input[type=search]{flex:1 1 230px;background:var(--sunk);border:1px solid var(--line2);border-radius:min(10px,var(--round));padding:8px 12px;font-size:min(14px,var(--ctl));color:var(--ink)}
  .filters label{display:flex;gap:7px;align-items:center;font-size:13px;color:var(--dim)}
  .filters select{background:var(--sunk);border:1px solid var(--line2);border-radius:min(9px,var(--round));padding:7px 9px;font-size:min(13.5px,var(--ctl));color:var(--ink);max-width:180px}
  .tick{color:var(--ink)!important}.none{color:var(--dim);font-size:min(13.5px,var(--ctl))}
  .shelf{display:grid;grid-template-columns:216px minmax(0,1fr);gap:28px;align-items:start}
  nav{display:flex;flex-direction:column;gap:1px}
  .d{display:grid;grid-template-columns:24px 1fr auto;gap:10px;align-items:center;text-align:left;border:0;background:none;border-radius:min(8px,var(--round));padding:6px 8px;font-size:min(13.5px,var(--ctl));color:var(--ink)}
  .d span{overflow-wrap:anywhere;line-height:1.3}.d small{color:var(--dim);font-size:12px;font-variant-numeric:tabular-nums}
  .any{grid-template-columns:1fr}
  .d:hover{background:var(--s2)}.d[aria-current=true]{background:var(--s3)}
  h5{margin:14px 8px 4px;font:600 12.5px var(--body);color:var(--dim)}
  .far{border:0;background:none;color:var(--crest);font-size:12.5px;text-align:left;padding:10px 8px}
  .what{display:flex;gap:16px;align-items:center;min-height:56px;margin-bottom:6px}
  .what h4{margin:0;font-size:19px}.what p{margin:3px 0 0;color:var(--dim);font-size:min(13.5px,var(--ctl));max-width:64ch}
  .role{margin:20px 0 8px;font:600 14.5px var(--disp);color:var(--ink)}
  @media (max-width:760px){.shelf{grid-template-columns:1fr}nav{max-height:220px;overflow:auto}}
</style>
