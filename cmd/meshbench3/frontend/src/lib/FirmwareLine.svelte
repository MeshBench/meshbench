<script lang="ts">
  // One publisher's builds of one program: the newest, and whatever is here,
  // in view; older releases a press away. A build that is here can be put on
  // nodes or opened; one that is not has a Download, with its bar beneath.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { F } from './files.svelte';
  import DownloadBar from './DownloadBar.svelte';
  import FirmwareBuild from './FirmwareBuild.svelte';
  import BuildBootloader from './BuildBootloader.svelte';
  import type { Place } from './places.svelte';
  import UseBuild from './UseBuild.svelte';
  import { DL, dlKey, fetchFor } from './downloads.svelte';
  import { boardLabel } from './emu.svelte';
  import { HOST, day, fits, plainVersion, shownFirst, size, variantWord, type Build, type Group, type Line } from './fwwords';

  let { line, groups, place, named = false, onchange }: { place?: Place; line: Line; groups: Group[]; named?: boolean; onchange: () => Promise<void> | void } = $props();
  let older = $state(false), open = $state(''), what = $state<'use' | 'more' | 'boot'>('use');
  const split = $derived(shownFirst(line));
  const rows = $derived(older ? line.builds : split.top);
  const id = (b: Build) => `${b.label}|${b.file}`;
  const k = (b: Build) => dlKey(b.role, b.label, b.board);
  const going = (b: Build) => { const d = DL[k(b)]; return !!d && !d.finished; };
  function show(b: Build, w: 'use' | 'more' | 'boot') { if (open === id(b) && what === w) open = ''; else { open = id(b); what = w; } }
  async function get(b: Build) {
    if (!b.fetch) return;
    const r = await fetchFor(B, b.fetch.verb, b.fetch.params, k(b));
    toast(r.ok ? `${local(b) ? 'Added' : 'Downloaded'} ${plainVersion(b.version)}` : r.said);
    await onchange();
  }
  // Found for a node: downloaded where it has to be, put on it, and back to it.
  const forNode = (b: Build) => F.choose && fits(F.choose, line, b);
  async function useIt(b: Build) {
    const c = F.choose; if (!c) return;
    if (!b.on_disk) {
      if (!b.fetch) return;
      const r = await fetchFor(B, b.fetch.verb, b.fetch.params, k(b));
      if (!r.ok) { toast(r.said); await onchange(); return; }
    }
    const wrong = await c.use(b);
    // Somebody who left while it downloaded is not looking for it here.
    if (wrong) toast(wrong); else { toast(`${c.who} runs ${plainVersion(b.version)}`); if (F.choose === c) F.system = ''; }
  }
  const own = $derived(line.source === 'yours');
  // A build in a followed folder is already on this computer: it is added to the library, not downloaded.
  const local = (b: Build) => !b.url;
</script>

<div class="line">
  <div class="by"><b>{line.source === 'meshbench' ? 'MeshCore' : line.source_name}</b>
    {#if named}<small>{line.device === HOST ? 'This computer' : boardLabel(line.device)}</small>{/if}
    {#if line.variant}<small>{variantWord(line.variant)}</small>{/if}</div>
  <div class="bs">
    {#each rows as b (id(b))}
      <div class="b">
        <span class="v" class:quiet={!b.newest && !b.on_disk}>{plainVersion(b.version)}</span>
        <span class="m">{[b.newest ? 'newest' : b.pre ? 'pre-release' : '', day(b.released), size(b.bytes)].filter(Boolean).join(', ')}</span>
        <span class="s">{#if b.in_use}<em>{b.in_use} {b.in_use === 1 ? 'node runs' : 'nodes run'} it</em>{:else if b.on_disk && !own}{local(b) ? 'Added' : 'Downloaded'}{/if}</span>
        <span class="a">
          {#if forNode(b)}<button type="button" class="btn" disabled={going(b)} title={b.on_disk ? undefined : `Downloads ${size(b.bytes) || 'it'} first`} onclick={() => useIt(b)}>{going(b) ? 'Downloading…' : `Use on ${F.choose?.who}`}</button>
          {:else if b.on_disk}
            {#if b.board}<button type="button" class="btn ghost" aria-expanded={open === id(b) && what === 'boot'} title={b.bootloader ? `Its own: ${b.bootloader}` : 'What the board starts this build behind'} onclick={() => show(b, 'boot')}>Bootloader</button>{/if}
            <button type="button" class="btn ghost" aria-expanded={open === id(b) && what === 'more'} onclick={() => show(b, 'more')}>Details</button>
            <button type="button" class="btn" aria-expanded={open === id(b) && what === 'use'} onclick={() => show(b, 'use')}>Use on…</button>
          {:else if b.fetch}<button type="button" class="btn" disabled={going(b)} title={b.sha256 ? 'Checked against the published checksum' : undefined} onclick={() => get(b)}>{local(b) ? 'Add' : going(b) ? 'Downloading…' : 'Download'}</button>
          {:else}<span class="why" title={b.why}>Real hardware only</span>{/if}
        </span>
      </div>
      {#if DL[k(b)] && !b.on_disk}<DownloadBar k={k(b)} retry={() => (forNode(b) ? useIt(b) : get(b))} />{/if}
      {#if open === id(b) && b.on_disk}
        {#if what === 'use'}<UseBuild build={b} role={line.role} {groups} {place} onclose={async () => { open = ''; await onchange(); }} />
        {:else if what === 'boot'}<BuildBootloader head version={b.label} role={b.role} board={b.board} chosen={b.bootloader ?? ''} {onchange} />
        {:else}<FirmwareBuild row={{ role: b.role, version: b.label, board: b.board, in_use: b.in_use, path: b.path }} ondone={onchange} />{/if}
      {/if}
    {/each}
    {#if split.older.length}<button type="button" class="more" aria-expanded={older} onclick={() => (older = !older)}>{older ? 'Hide older releases' : `${split.older.length} more ${split.older.length === 1 ? 'release' : 'releases'}`}</button>{/if}
  </div>
</div>

<style>
  .line{display:grid;grid-template-columns:170px minmax(0,1fr);gap:16px;padding:8px 0;border-top:1px solid var(--line)}
  .by{padding-top:8px;overflow-wrap:anywhere}.by b{font-weight:600;font-size:min(14px,var(--ctl))}.by small{display:block;color:var(--dim);font-size:12.5px}
  .b{display:grid;grid-template-columns:minmax(100px,.9fr) minmax(172px,1.5fr) minmax(76px,.6fr) 250px;gap:12px;align-items:center;min-height:min(40px,var(--row))}
  .v{font-size:min(14.5px,var(--ctl));font-weight:600;overflow-wrap:anywhere}.v.quiet{font-weight:400}
  .m,.s{color:var(--dim);font-size:12.5px}.s em{font-style:normal;color:var(--crest)}
  .a{display:flex;gap:4px;justify-content:flex-end}.a .btn{white-space:nowrap;max-width:250px;overflow:hidden;text-overflow:ellipsis}
  .why{color:var(--faint);font-size:12.5px;padding:8px 0}
  .more{border:0;background:none;color:var(--crest);font-size:12.5px;padding:4px 0 6px}
  @media (max-width:1280px){.line{grid-template-columns:1fr;gap:0}.b{grid-template-columns:minmax(90px,.8fr) minmax(130px,1.4fr) auto;gap:0 12px;padding:4px 0}.s{grid-column:1/3;grid-row:2}.s:empty{display:none}.a{grid-row:1;grid-column:3}}
</style>
