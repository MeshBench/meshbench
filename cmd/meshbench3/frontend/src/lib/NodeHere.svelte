<script lang="ts">
  // A Full-mode item whose control is one of a node's tabs: pick the node and
  // its tab is here, the same one the map opens, rather than a list of verbs.
  import { D, S, KIND, ensureReady, openForm, toast } from './store.svelte';
  import { B } from './api';
  import { goToItem } from './goto.svelte';
  import Fix from './Fix.svelte';
  import FieldNode from './FieldNode.svelte';
  import { whyNoFirmware } from './parts.svelte';

  let { tab, only = 'any', many = false, item = '' }: { item?: string; tab: string; only?: 'any' | 'running' | 'companion' | 'emulated'; many?: boolean } = $props();
  // A node is on an emulated board once its build is pinned to one (board),
  // before it starts as well as while it runs (backend).
  const fits = (n: (typeof D.nodes)[number]) =>
    only === 'running' ? n.state === 'running' : only === 'companion' ? n.kind === 'companion' : only === 'emulated' ? (n.backend ? n.backend === 'emulated' : !!n.board) : true;
  const rows = $derived(D.nodes.map((n, i) => ({ n, i })).filter(x => fits(x.n)));
  let pick = $state(-1);
  // The node already selected, or the first that fits.
  $effect(() => { if (!rows.some(r => r.i === pick)) pick = rows[0]?.i ?? -1; });
  $effect(() => { S.ntab = tab; });
  // In Full a node's controls are in its properties, so once one suits, that is
  // where this goes.
  $effect(() => { if (!S.guided && rows.length && item) goToItem(item); });
  async function start() { if (await ensureReady(B)) toast((await B.Do('firmware.start', {})).said); }
  let firm = $state('');
  $effect(() => { if (only === 'running' && !rows.length) whyNoFirmware(!!D.view?.playing).then(w => (firm = w)); });
  const why: Record<string, string> = {
    running: 'No node is running firmware. Turn on Real firmware in the top bar, press Play, then pick one here.',
    companion: 'This network has no companion. Place one from Build › Nodes.',
    emulated: 'No node runs on an emulated board yet. Pick a node, press Change build in its Overview, and choose a board under “Or on an emulated board”. A board on its own is easier on the Breadboard: File › New bench.',
    any: 'This network has no nodes yet.',
  };
</script>

{#if rows.length}
  <label class="for"><span>For</span><select bind:value={pick}>{#each rows as r (r.i)}<option value={r.i}>{r.n.name} · {KIND[r.n.kind]?.[0] ?? r.n.kind}</option>{/each}</select></label>
  {#if pick >= 0}
    <div class="host"><FieldNode i={pick} head={false} /></div>
    <p class="note">Also on the map: click {D.nodes[pick]?.name}, then {tab}. <button type="button" class="lnk" onclick={() => (S.sel = { kind: 'node', i: pick })}>Go there</button>{#if many}{' '}To change many nodes at once, use <button type="button" class="lnk" onclick={() => goToItem('fleet')}>Change many nodes</button>.{/if}</p>
  {/if}
{:else}
  {#if S.guided}<p class="dim">{only === 'running' ? firm || why.running : why[only]}</p>
  {:else if only === 'running' && D.nodes.length}<Fix status="No node is running" why={firm || 'Play brings the firmware up before the clock moves.'} word="Start" verb="firmware.start" go={start} />
  {:else if only === 'emulated' && D.nodes.length}<Fix status="No board is emulated" why="Pick a build for a real board in a node's Firmware group, and that node runs on it." icon="chip" word="Pick a build" go={() => goToItem('fw')} />
  {:else if only === 'companion' && D.nodes.length}<Fix status="No companion here" why="A companion is the node a phone app talks to." icon="add" word="Add" verb="nodes.place" go={() => openForm('nodes.place')} />
  {:else}<Fix status="No nodes yet" why="Import a real network, open one, or place a node on the map." icon="import" word="Import" go={() => goToItem('import')} />{/if}
{/if}

<style>
  .for{display:flex;gap:8px;align-items:center}.for span{color:var(--faint);font-size:12.5px}
  .for select{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px}
  .host{margin:8px -16px 0;border-top:1px solid var(--line)}
  .lnk{border:0;background:none;color:var(--crest);padding:0;text-decoration:underline;font-size:inherit}
</style>
