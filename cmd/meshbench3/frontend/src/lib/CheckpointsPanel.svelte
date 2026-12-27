<script lang="ts">
  // A moment of the run kept, and a way back to it. Going back is a replay
  // from the start rather than a jump, because the firmware has to live
  // through those minutes again to be where it was, so it says how long.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import Fix from './Fix.svelte';
  import NoNodes from './NoNodes.svelte';
  import { F, clock, momentName, save, title } from './files.svelte';

  type Row = { file: string; name: string; saved?: string; now_ms?: number; nodes?: number; here?: boolean; project?: string };
  let rows = $state<Row[]>([]);
  let name = $state('');
  let target = $state(0);
  let going = $state('');

  const label = $derived(D.view?.name ? title(D.view.name) : title(D.project));
  const suggest = $derived(momentName());
  let typed = false;
  $effect(() => { if (!typed) name = suggest; });

  async function list() {
    const r = await B.Do('session.checkpoints', {});
    const d = ((r.value as any)?.details ?? []) as Row[];
    rows = d.sort((a, b) => (b.saved ?? '').localeCompare(a.saved ?? ''));
  }
  $effect(() => { list(); });
  // This network's own first; the rest replace the network, so they are
  // folded away rather than offered as a way back.
  const mine = $derived(rows.filter(c => c.here));
  const others = $derived(rows.filter(c => !c.here));

  async function keep(e: Event) {
    e.preventDefault();
    const r = await B.Do('session.checkpoint', { name: name.trim() || suggest });
    toast(r.ok ? `Kept “${name.trim() || suggest}”` : r.said);
    typed = false;
    await list();
  }

  async function goBack(c: Row) {
    const go = async () => {
      const r = await B.Do('session.restore', { name: c.file });
      if (!r.ok) return toast(r.said);
      const v = r.value as any;
      if (v?.replaying) { target = v.target_ms ?? 0; going = c.name; } else toast(`Back at ${c.name}`);
    };
    if (D.view?.dirty) {
      F.ask = { kind: 'confirm', title: `Save ${label} first?`, body: `Going back to “${c.name}” replaces the network with that moment, and loses the changes made since it was last saved.`,
        then: async s => { if (s) await save(); await go(); } };
      return;
    }
    await go();
  }
  // The replay is over when the clock reaches the moment and stops there.
  const now = $derived(D.view?.now ?? 0);
  const pct = $derived(target ? Math.min(100, Math.round((100 * now) / target)) : 0);
  const left = $derived(target && D.view?.speed ? Math.max(0, (target - now) / 1000 / D.view.speed) : 0);
  $effect(() => { if (going && target && now >= target && !D.view?.playing) { toast(`Back at ${going}`); going = ''; target = 0; } });

  function when(iso?: string) {
    if (!iso) return '';
    const d = new Date(iso), t = new Date();
    const hm = d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    if (d.toDateString() === t.toDateString()) return `today ${hm}`;
    const y = new Date(t); y.setDate(t.getDate() - 1);
    return d.toDateString() === y.toDateString() ? `yesterday ${hm}` : `${d.toLocaleDateString([], { day: 'numeric', month: 'short' })} ${hm}`;
  }
</script>

{#if !D.nodes.length}
  <NoNodes why="A checkpoint keeps the nodes and the clock, and there are none yet." />
{:else}
  <form class="row" onsubmit={keep}>
    <input bind:value={name} oninput={() => (typed = true)} aria-label="What to call this moment" title="A name to know it by in the list below. Left as it is, it is the time on the clock." />
    <button type="submit" class="btn pri" data-verb="session.checkpoint" title="Keeps every node, every setting and the clock, on this computer. Saving the network itself is File, Save.">Keep</button>
  </form>
{/if}

{#if going}
  <div class="card">
    <b>Going back to “{going}”</b>
    <div class="bar"><i style:width="{pct}%"></i></div>
    <span class="n" title="The firmware lives through those minutes again to be where it was.">Replaying from the start{D.view?.speed ? ` at ${D.view.speed.toFixed(0)}x` : ''}{left ? `: about ${left < 60 ? `${Math.ceil(left)} s` : `${Math.ceil(left / 60)} min`} left` : ''}</span>
  </div>
{/if}

<h4>Go back to</h4>
{#snippet item(c: Row)}
    <div class="li">
      <div><b>{c.name}</b><span class="n">{[c.now_ms !== undefined ? (c.now_ms ? clock(c.now_ms / 1000) : 'the start') : '', c.nodes !== undefined ? `${c.nodes} nodes` : '', when(c.saved)].filter(Boolean).join(' · ')}{c.project && !c.here ? ` · ${title(c.project)}` : ''}</span></div>
      <button type="button" class="btn" disabled={!!going} title={c.here ? 'Puts the network back as it was then, and runs on to the same moment. Messages typed by hand are not sent again.' : 'Opens the network it was kept from, as it was then.'} onclick={() => goBack(c)}>{c.here ? 'Go back' : 'Open'}</button>
    </div>
{/snippet}
{#if mine.length}
  {#each mine as c (c.file)}{@render item(c)}{/each}
{:else}<Fix status="Nothing kept yet" why="Keep, above, holds this moment of the run so you can come back to it." />{/if}
{#if others.length}
  <details class="others"><summary>From other networks, or kept before that was recorded ({others.length})</summary>
    {#each others as c (c.file)}{@render item(c)}{/each}
  </details>
{/if}

<style>
  .row{display:flex;gap:8px;align-items:center}
  input{flex:1;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:7px 9px}
  h4{font:600 13px var(--body);color:var(--dim);margin:14px 0 4px}
  .li{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:4px 10px;align-items:center;padding:8px 0;border-top:1px solid var(--line)}
  .li b{font-weight:600;display:block}
  .others{margin-top:10px}.others summary{color:var(--dim);font-size:12.5px;cursor:pointer}
  .n{display:block;color:var(--faint);font-size:12.5px}
  .card{border:1px solid var(--line);border-radius:min(10px,var(--round));padding:10px 12px;background:var(--s2);display:grid;gap:6px;margin-top:10px}
  .bar{height:6px;background:var(--s3);border-radius:min(4px,var(--round));overflow:hidden}.bar i{display:block;height:100%;background:var(--crest)}
</style>
