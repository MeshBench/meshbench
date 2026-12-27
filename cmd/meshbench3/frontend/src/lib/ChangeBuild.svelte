<script lang="ts">
  import { boardLabel } from './emu.svelte';
  // Change build, from a node: the builds its role can run on this computer,
  // newest release first, with what each costs to fetch. Picking one downloads
  // it if it has to and restarts the node on it - or every node of the role.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { putOn } from './fwuse';
  import { findBuild } from './files.svelte';
  import { HOST } from './fwwords';
  import { DL, dlKey, download } from './downloads.svelte';
  import DownloadBar from './DownloadBar.svelte';

  type Choice = { version: string; role: string; on_disk: boolean; bytes: number; current?: boolean; release?: boolean; newest?: boolean; board?: string; own?: boolean };
  // nodes are the ones to change where there are several of one role, and node
  // the one whose builds are listed.
  let { node, nodes = [], onclose, unsaved = [], onsave }: { node: string; nodes?: string[]; onclose: () => void; unsaved?: string[]; onsave?: () => Promise<void> | void } = $props();
  let rows = $state<Choice[]>([]), boards = $state<Choice[]>([]), role = $state(''), pick = $state(''), all = $state(false), older = $state(false), err = $state(''), working = $state(false);
  // A pick names a host build by its version, a board build by board and version.
  const id = (c: Choice) => (c.board ? `${c.board}|${c.version}` : c.version);

  $effect(() => {
    B.Do('firmware.choices', { node, older }).then(r => {
      if (!r.ok) { err = r.said; return; }
      const v = r.value as any;
      rows = v.builds ?? []; boards = v.board_builds ?? []; role = v.role ?? '';
      // Showing older releases keeps what was picked.
      if (pick && [...rows, ...boards].some(x => id(x) === pick)) return;
      const first = rows.find(x => x.newest && !x.current) ?? rows.find(x => !x.current) ?? rows[0];
      pick = first ? id(first) : '';
    });
  });
  const chosen = $derived([...rows, ...boards].find(x => id(x) === pick));
  const label = boardLabel;
  const word = $derived(role.replace(/^simple_/, '').replace(/_radio$/, '').replace(/_/g, ' '));
  const few = $derived(nodes.length > 1), who = $derived(few ? `${nodes.length} nodes` : node), go = $derived(few ? 'restart' : 'restarts');
  const kB = (b: number) => (b >= 1 << 20 ? `${(b / (1 << 20)).toFixed(1)} MB` : `${Math.max(1, Math.round(b / 1024))} kB`);

  // Every publisher's builds, for the same nodes.
  function find() {
    const of = few ? nodes : [node];
    findBuild({ who, device: HOST, role, only: false, use: async b => { const r = await putOn(of, b); return r.ok ? '' : r.said; } });
    onclose();
  }
  async function apply() {
    const c = chosen; if (!c) return;
    working = true;
    if (!c.on_disk) {
      const d = c.board ? await download('board', c.role, c.version, c.board) : await download('field', c.role, c.version);
      if (!d.ok) { working = false; return; }
    }
    const board = c.board ? { board: c.board } : {};
    const r = all ? await B.Do('firmware.set', { version: c.version, role, ...board }) : few ? await putOn(nodes, { label: c.version, role: c.role, board: c.board ?? '' }) : await B.Do('node.set_firmware', { node, version: c.version, ...board });
    working = false;
    toast(r.said);
    if (r.ok) onclose();
  }
  function onkey(e: KeyboardEvent) { if (e.key === 'Escape' && !working) onclose(); }
</script>

<svelte:window onkeydown={onkey} />
{#snippet opt(c: Choice)}
  <label class="opt" class:on={pick === id(c)}>
    <input type="radio" name="cb" value={id(c)} bind:group={pick} />
    <span><b>{label(c.board ?? '')}</b> {c.version}{#if c.own}<em>this node's board</em>{/if}</span>
    <span class="sz" class:here={c.on_disk}>{c.on_disk ? 'on disk' : c.bytes ? `${kB(c.bytes)} to download` : 'to download'}</span>
  </label>
{/snippet}
<div class="scrim" role="presentation" onclick={e => { if (e.target === e.currentTarget && !working) onclose(); }}>
  <div class="box" role="dialog" aria-modal="true" aria-labelledby="cb-h">
    <div><small>Change build for</small><h3 id="cb-h">{who}</h3>{#if role}<small>{word} · runs on this computer</small>{/if}</div>
    <p class="warn" role="note">{all ? `Every ${word || 'node of this kind'} restarts` : `${who} ${go}`} on the build you pick. An open app link reconnects by itself.{#if unsaved.length}{' '}<b>{unsaved.length} {unsaved.length === 1 ? 'setting' : 'settings'} not saved will be lost</b> ({unsaved.join(' · ')}). <button type="button" class="lnk" onclick={() => onsave?.()}>Save first</button>{/if}</p>
    {#if err}<p class="bad">{err}</p>
    {:else if !rows.length}<p class="dim">Looking for builds…</p>
    {:else}
      <div class="list" role="radiogroup" aria-label="Builds">
        {#each rows as c (c.version)}
          <label class="opt" class:on={pick === id(c)}>
            <input type="radio" name="cb" value={id(c)} bind:group={pick} />
            <span><b>{c.version}</b>{#if c.newest}<em>newest release</em>{/if}{#if c.current}<em>running now</em>{/if}{#if !c.release}<em class="own">your build</em>{/if}</span>
            <span class="sz" class:here={c.on_disk}>{c.on_disk ? 'on disk' : c.bytes ? `${kB(c.bytes)} to download` : 'to download'}</span>
          </label>
        {/each}
      </div>
      {#if boards.length}
        <h4>Or on an emulated board</h4>
        <p class="dim">The real board's image in an emulator: what the hardware itself would do, slower, and not repeatable from the seed. Run one or two, not the network.</p>
        <div class="list" role="radiogroup" aria-label="Emulated boards">
          {#each boards.filter(b => b.own) as c (id(c))}{@render opt(c)}{/each}
          {#if boards.some(b => !b.own)}
            <details><summary>{boards.some(b => b.own) ? 'Another board' : 'Pick a board'} ({boards.filter(b => !b.own).length})</summary>
              <div class="list">{#each boards.filter(b => !b.own) as c (id(c))}{@render opt(c)}{/each}</div>
            </details>
          {/if}
        </div>
        <label class="tog"><input type="checkbox" bind:checked={older} /> Show older releases of each board</label>
      {/if}
      <label class="tog"><input type="checkbox" bind:checked={all} /> Every {word} on this network, not only {few ? 'these' : node}</label>
      {#if chosen && !chosen.on_disk}<DownloadBar k={dlKey(chosen.role, chosen.version, chosen.board)} retry={apply} />{/if}
      <div class="btns">
        <button type="button" class="btn pri" disabled={!chosen || chosen.current && !all && !few || working} onclick={apply}>{working ? (chosen && DL[dlKey(chosen.role, chosen.version, chosen.board)]?.finished === false ? 'Downloading…' : 'Switching…') : chosen && !chosen.on_disk ? 'Download and switch' : 'Switch'}</button>
        <button type="button" class="btn" disabled={working} onclick={onclose}>Cancel</button>
        <button type="button" class="btn more" disabled={working} title="Every build there is, from MeshCore and everyone else, and where to add your own." onclick={find}>More firmware</button>
      </div>
      <p class="dim">{all ? `Restarts every ${word}` : `Restarts ${who}`} on the new build; the rest keep running. Escape closes.</p>
    {/if}
  </div>
</div>

<style>
  .warn{font-size:12.5px;margin:6px 0 10px;color:var(--dim)}.warn b{color:var(--ink)}.lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;font-size:inherit}
  .scrim{position:fixed;inset:0;background:rgba(8,7,14,.6);display:grid;place-items:center;z-index:50}
  .box{width:min(460px,calc(100vw - 32px));max-height:calc(100vh - 64px);overflow:auto;background:var(--s1);border:1px solid var(--line2);border-radius:min(14px,var(--round));padding:18px 20px;display:grid;gap:12px}
  h3{margin:2px 0;font-size:17px}
  small,.dim{color:var(--dim);font-size:12.5px;margin:0}
  .bad{color:var(--fail);margin:0}
  .list{display:grid;gap:6px}
  .opt{display:grid;grid-template-columns:18px 1fr auto;gap:8px;align-items:center;border:1px solid var(--line);border-radius:min(9px,var(--round));padding:8px 10px;cursor:pointer;font-size:min(13.5px,var(--ctl))}
  .opt.on{border-color:var(--relay);background:var(--s2)}
  em{font-style:normal;font-size:11.5px;color:var(--crest);margin-left:8px}
  em.own{color:var(--dim)}
  .sz{color:var(--dim);font-size:12.5px;white-space:nowrap}.sz.here{color:var(--pass)}
  h4{margin:4px 0 0;font:600 13px var(--body);color:var(--dim)}
  details summary{cursor:pointer;color:var(--dim);font-size:12.5px;margin:2px 0 6px}
  .tog{font-size:13px;display:flex;gap:8px;align-items:center}
  .btns{display:flex;gap:8px}.more{margin-left:auto}
</style>
