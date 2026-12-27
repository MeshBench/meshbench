<script lang="ts">
  // The study area: places typed in plain words, outlined on the map, and a
  // trim that says how many nodes go before it removes any. The margin keeps
  // a repeater just over the line, because it is still heard inside it.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { poll, pickOpen } from './parts.svelte';
  import Act from './Act.svelte';
  import Prop from './Prop.svelte';
  import Num from './Num.svelte';
  import { showArea } from './maptool.svelte';

  let areas = $state<string[]>([]);
  let margin = $state(30);
  let out = $state(0);
  let q = $state('');
  let found = $state<string[]>([]);
  let looking = $state(false);
  $effect(() => poll('areas', 1500, v => { areas = v?.areas ?? []; out = v?.outside ?? 0; margin = v?.marginKm ?? margin; }));

  async function look(e: Event) {
    e.preventDefault();
    if (!q.trim()) return;
    looking = true; found = [];
    const r = await B.Do('boundary.set', { query: q.trim() });
    looking = false;
    if (!r.ok) return toast(r.said);
    found = (r.value as any)?.labels ?? [];
    if (!found.length) toast(`Nothing called ${q.trim()} was found`);
  }
  async function add(name: string) { const r = await B.Do('boundary.accept', { name }); toast(r.said); if (r.ok) setTimeout(showArea, 400); found = []; q = ''; }
  async function remove(name: string) { const r = await B.Do('boundary.remove', { name }); toast(r.said); }
  async function keep(km: number) { const r = await B.Do('study.margin', { km: String(km) }); if (r.ok) margin = km; toast(r.said); }
  async function prune() { const r = await B.Do('boundary.prune', { margin_km: String(margin) }); toast(r.said); }
  async function file() { const p = await pickOpen('An area from a GeoJSON file', '*.geojson'); if (p) toast((await B.Do('boundary.load', { path: p })).said); }
</script>

<form class="find" onsubmit={look}>
  <input bind:value={q} placeholder="A place: Fife, Perth and Kinross…" aria-label="Place to add to the study area" title="A council, county, town or island. Its boundary comes from OpenStreetMap." />
  <button type="submit" class="btn" title="Looks the place up. Nothing changes until you add one." disabled={looking || !q.trim()}>{looking ? 'Looking…' : 'Find'}</button>
</form>
{#each found as f}<div class="li"><span>{f.split(', ')[0]}<small>{f.split(', ').slice(1).join(', ')}</small></span><button type="button" class="btn ghost" onclick={() => add(f)}>Add</button></div>{/each}
{#if areas.length}
  <div class="chips">{#each areas as a}<span class="chip"><button type="button" class="name" title="Brings the whole study area into view. Its outline is the dashed line on the map." onclick={showArea}>{a}</button><button type="button" aria-label="Remove {a} from the study area" onclick={() => remove(a)}>×</button></span>{/each}</div>
  <Prop name="Keep around it"><Num label="Keep around it" value={margin} unit="km" step={1} min={0} max={500} places={0} tip="How far outside the line a node still counts. A repeater a little way over it is still heard inside." verb="study.margin" params={v => ({ km: v })} onset={v => { void keep(v); }} /></Prop>
  {#if out}
    <div class="trim"><span><b>{out} {out === 1 ? 'node is' : 'nodes are'}</b> outside, more than {margin} km from the line.</span>
      <button type="button" class="btn" onclick={prune}>Remove {out === 1 ? 'it' : 'them'}, keep {margin} km around</button></div>
  {:else}<p class="note">Every node is inside, or within {margin} km of the line.</p>{/if}
{:else}<p class="note" title="With none, every node is simulated wherever it is.">No study area</p>{/if}
<div class="btns"><Act icon="project" word="From file…" long="Use a GeoJSON file" tip="An outline from a GeoJSON file on this computer." verb="boundary.load" onclick={file} /></div>

<style>
  .find{display:flex;gap:6px}
  .find input{flex:1;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 10px;color:var(--ink);font-size:min(13.5px,var(--ctl))}
  .li{display:flex;justify-content:space-between;align-items:center;gap:8px;font-size:13px;border-bottom:1px solid var(--line)}
  .li small{display:block;color:var(--dim)}
  .chips{display:flex;gap:6px;flex-wrap:wrap}
  .chip{display:inline-flex;gap:6px;align-items:center;border:1px solid var(--line2);border-radius:min(999px,var(--round));padding:3px 10px;font-size:13px}
  .chip button{border:0;background:none;color:var(--dim);padding:0;font-size:min(14px,var(--ctl))}
  .chip .name{color:var(--ink);font-size:13px}
  .trim{display:flex;flex-direction:column;gap:6px;border:1px solid var(--warn);border-radius:min(10px,var(--round));padding:8px 10px;font-size:13px}
  .note{margin:0}
</style>
