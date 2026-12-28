<script lang="ts">
  // What the chosen network or breadboard runs, a row for each build in use, with the one
  // thing worth doing about it: download what is missing, or move to the
  // newer release. The groups and the newer release are the session's
  // (firmware.fleet).
  import { B } from './api';
  import { toast } from './store.svelte';
  import { askAt, type Place } from './places.svelte';
  import DownloadBar from './DownloadBar.svelte';
  import { DL, dlKey, fetchFor } from './downloads.svelte';
  import { boardLabel } from './emu.svelte';
  import { nodesWord, plainVersion, variantWord, type Fetch, type Group } from './fwwords';
  import { putOn } from './fwuse';

  let { groups, place, onchange, onpick }: { place?: Place; groups: Group[]; onchange: () => Promise<void> | void; onpick: (device: string) => void } = $props();
  let busy = $state('');
  let choices = $state<Record<string, string[]>>({});
  const id = (g: Group) => `${g.role}|${g.board}|${g.version}`;
  const keyOf = (g: Group) => (g.on_disk && g.newer ? dlKey(g.newer.role, g.newer.version, g.board) : dlKey(g.role, g.version, g.board));
  const behind = $derived(groups.filter(g => g.on_disk && g.newer));

  // Builds already here that a role short of its own could run instead.
  $effect(() => {
    if (!groups.some(g => !g.on_disk)) return;
    askAt(place, 'firmware.needed').then(r => { choices = Object.fromEntries((((r.value as any)?.roles ?? []) as any[]).map(n => [n.role, n.choices ?? []])); });
  });
  async function get(f: Fetch | undefined, k: string) {
    if (!f) return true;
    const r = await fetchFor(B, f.verb, f.params, k);
    if (!r.ok) toast(r.said);
    return r.ok;
  }
  async function update(g: Group) {
    const to = g.newer; if (!to) return;
    busy = id(g);
    if (await get(to.fetch, keyOf(g))) toast((await putOn(g.nodes, { label: to.version, role: to.role, board: g.board }, place)).said);
    busy = '';
    await onchange();
  }
  async function updateAll() { for (const g of [...behind]) await update(g); }
  async function fetchMissing(g: Group) {
    busy = id(g);
    if (await get(g.fetch, keyOf(g))) toast(`Downloaded ${plainVersion(g.version)}`);
    busy = '';
    await onchange();
  }
  async function instead(g: Group, v: string) {
    toast((await putOn(g.nodes, { label: v, role: g.role, board: '' }, place)).said);
    await onchange();
  }
</script>

<section aria-labelledby="fleet-h">
  <div class="head"><h4 id="fleet-h">On {place?.name ?? 'your network'}</h4>
    {#if behind.length > 1}<button type="button" class="btn" disabled={!!busy} onclick={updateAll}>Update all</button>{/if}</div>
  {#each groups as g (id(g))}
    <div class="g" class:missing={!g.on_disk}>
      <span class="who" title={g.nodes.join(', ')}><b>{nodesWord(g.app, g.nodes.length)}</b>{#if g.board}<small>{g.variant ? `${variantWord(g.variant)}, on` : 'on'} {boardLabel(g.board)}, emulated</small>{/if}</span>
      <button type="button" class="ver" title="See its builds" onclick={() => onpick(g.board)}>{plainVersion(g.version) || 'no build chosen'}</button>
      <span class="st">
        {#if !g.on_disk}<i class="warn"></i>{g.fetch ? 'Not downloaded, so these cannot start' : g.version ? 'Not on this computer, and nobody publishes it' : 'These cannot start without one'}
        {:else if g.newer}<i class="new"></i>{plainVersion(g.newer.version)} is out
        {:else if g.source === 'yours'}Your own build
        {:else if !g.checked}<i></i>Not checked for a newer one
        {:else}<i class="ok"></i>The newest release{/if}
      </span>
      <span class="act">
        {#if !g.on_disk}
          {#if g.fetch}<button type="button" class="btn pri" disabled={!!busy} onclick={() => fetchMissing(g)}>{busy === id(g) ? 'Downloading…' : 'Download'}</button>
          {:else}{#each (choices[g.role] ?? []).slice(-2) as v}<button type="button" class="btn" onclick={() => instead(g, v)}>Use {plainVersion(v)}</button>{:else}<button type="button" class="btn" onclick={() => onpick(g.board)}>Choose one</button>{/each}{/if}
        {:else if g.newer}<button type="button" class="btn pri" disabled={!!busy} title="Restarts the ones that are running" onclick={() => update(g)}>{busy === id(g) ? 'Updating…' : `Update ${g.nodes.length}`}</button>{/if}
      </span>
      {#if DL[keyOf(g)]}<div class="dl"><DownloadBar k={keyOf(g)} retry={() => (g.on_disk ? update(g) : fetchMissing(g))} /></div>{/if}
    </div>
  {:else}<p class="note">No node here runs firmware yet. {place?.bench ? 'Drop a repeater on the breadboard' : 'Place a repeater on the map'} and its build shows here.</p>{/each}
</section>

<style>
  section{border:1px solid var(--line);border-radius:min(12px,var(--round));background:var(--s1);padding:12px 16px 6px}
  .head{display:flex;justify-content:space-between;align-items:center;min-height:min(34px,var(--row));margin-bottom:10px}
  .head h4{margin:0}
  .g{display:grid;grid-template-columns:minmax(150px,1.1fr) minmax(90px,.8fr) minmax(170px,1.6fr) 190px;gap:14px;align-items:center;padding:9px 0;border-top:1px solid var(--line);min-height:52px}
  .who b{font-weight:600;font-size:min(14.5px,var(--ctl))}.who small{display:block;color:var(--dim);font-size:12.5px}
  .ver{justify-self:start;border:0;background:none;padding:2px 0;font-size:min(14px,var(--ctl));color:var(--ink);text-decoration:underline;text-decoration-color:var(--line2);text-underline-offset:4px;overflow-wrap:anywhere;text-align:left}
  .ver:hover{text-decoration-color:var(--crest)}
  .st{display:flex;gap:8px;align-items:center;font-size:min(13.5px,var(--ctl));color:var(--dim)}
  .st i{width:8px;height:8px;border-radius:50%;flex:none}.ok{background:var(--pass)}.new{background:var(--crest)}.warn{background:var(--warn)}
  .missing .st{color:var(--warn)}
  .act{display:flex;gap:6px;justify-content:flex-end;flex-wrap:wrap}.dl{grid-column:1/-1}
  .note{margin:6px 0 10px}
  @media (max-width:760px){.g{grid-template-columns:1fr auto}.st{grid-column:1/-1;grid-row:2}}
</style>
