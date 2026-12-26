<script lang="ts">
  import { B } from './api';
  import type { Hit } from './api';
  import { D, S, look, openForm, startFlow } from './store.svelte';
  import { goTo } from './goto.svelte';
  import { MT } from './maptool.svelte';
  import { chord } from './keys';

  let input: HTMLInputElement;
  let hits = $state<Hit[]>([]);
  let cur = $state(0);
  let browse = $state(false);
  let openMode = $state('build');

  $effect(() => {
    const q = S.query;
    if (!q.trim()) { hits = []; return; }
    const t = setTimeout(async () => { hits = (await B.Search(q)) ?? []; cur = 0; }, 60);
    return () => clearTimeout(t);
  });
  $effect(() => { if (S.finder) setTimeout(() => input?.focus(), 0); });

  // Nodes are found by name before anything else: on a network of sixty,
  // the thing being looked for is usually one of them.
  const nodeHits = $derived.by(() => {
    const q = S.query.trim().toLowerCase();
    if (!q || S.lens !== 'map') return [];
    return D.nodes.map((n, i) => ({ n, i })).filter(x => x.n.name.toLowerCase().includes(q))
      .sort((a, b) => Number(b.n.name.toLowerCase().startsWith(q)) - Number(a.n.name.toLowerCase().startsWith(q))).slice(0, 5);
  });
  function pickNode(i: number) {
    S.finder = false; S.query = ''; S.home = false;
    S.sel = { kind: 'node', i }; S.multi = []; S.ntab = 'Overview'; MT.centre++;
  }
  function filterNames() { MT.name = S.query.trim(); S.finder = false; S.query = ''; }
  function pick(h: Hit) {
    S.finder = false; S.query = '';
    if (h.kind === 'goal') startFlow(h.id);
    else if (h.kind === 'place') goTo(h.mode, h.item);
    // An action found by searching opens its form, as the hint promises: the
    // person came to set something, and running it with what is already
    // filled in would send the node its current settings back.
    else openForm(h.id);
  }
  function key(e: KeyboardEvent) {
    if (e.key === 'Escape') { S.finder = false; input.blur(); }
    if (e.key === 'ArrowDown') { cur = Math.min(nodeHits.length + hits.length - 1, cur + 1); e.preventDefault(); }
    if (e.key === 'ArrowUp') { cur = Math.max(0, cur - 1); e.preventDefault(); }
    if (e.key === 'Enter') { if (cur < nodeHits.length) pickNode(nodeHits[cur].i); else if (hits[cur - nodeHits.length]) pick(hits[cur - nodeHits.length]); }
  }
  // Escape from anywhere in it: pressing Browse everything takes the focus out
  // of the box, and it then could not be closed from the keyboard.
  const away = (e: KeyboardEvent) => { if (e.key === 'Escape' && S.finder) { S.finder = false; browse = false; } };
  const groups = $derived([
    ['goal', 'Things you can find out'],
    ['place', 'Places in the app'],
    ['verb', 'Actions'],
  ].map(([k, label]) => ({ k, label, items: hits.filter(h => h.kind === k) })).filter(g => g.items.length));
  const popular = ['solar', 'why no link', 'undo', 'wireshark', 'faster', 'firmware', 'coverage', 'phone app'];
</script>

<svelte:window onkeydown={away} />
<div class="finder" class:open={S.finder}>
  <label class="box">
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
    <input bind:this={input} bind:value={S.query} placeholder={S.guided ? 'What do you want to do?' : 'Search'} aria-label="Search everything"
      onfocus={() => (S.finder = true)} onkeydown={key} />
    <kbd>{chord('K')}</kbd>
  </label>
  {#if S.finder}
    <div class="drop" role="listbox">
      {#if !S.query.trim() && !browse}
        <div class="sec">Try typing it in your own words</div>
        <div class="pop">{#each popular as p}<button type="button" onclick={() => (S.query = p)}>{p}</button>{/each}</div>
        <button type="button" class="all" onclick={() => (browse = true)}>Browse everything, by area <span>{D.verbs.filter(v => !v.internal).length} actions in {D.modes.length} areas</span></button>
      {:else if !S.query.trim() && browse}
        <div class="tree">
          <div class="modes">{#each D.modes as m}<button type="button" aria-pressed={openMode === m.id} onclick={() => (openMode = m.id)}><b>{m.name}</b><small>{m.plain}</small></button>{/each}</div>
          <div class="items">
            {#each D.modes.find(m => m.id === openMode)?.groups ?? [] as g}
              <div class="sec">{g.name}</div>
              {#each g.items as it}
                <div class="it">
                  <button type="button" class="ith" onclick={() => { S.finder = false; browse = false; goTo(openMode, it.id); }}><b>{it.name}</b><small>{it.blurb}</small></button>
                  <div class="vs">{#each it.verbs as v}<button type="button" onclick={() => look(v)}>{v}</button>{/each}</div>
                </div>
              {/each}
            {/each}
          </div>
        </div>
        <button type="button" class="all" onclick={() => (browse = false)}>Back to search</button>
      {:else if !hits.length && !nodeHits.length}
        <div class="empty">Nothing matches "{S.query}". Try fewer words, or <button type="button" class="lnk" onclick={() => { S.query = ''; browse = true; }}>browse everything</button>.</div>
      {:else}
        {#if nodeHits.length}
          <div class="sec">Nodes</div>
          {#each nodeHits as x, k}
            <button type="button" class="hit" aria-selected={k === cur} onmouseenter={() => (cur = k)} onclick={() => pickNode(x.i)}>
              <span class="t">{x.n.name}</span><span class="w">Selects it and centres the map on it.</span>
            </button>
          {/each}
          <button type="button" class="hit" onclick={filterNames}><span class="t">Dim every node without “{S.query.trim()}” in its name</span><span class="w">{S.guided ? 'A pill over' : 'The filter under'} the map takes it off.</span></button>
        {/if}
        {#each groups as g}
          <div class="sec">{g.label}</div>
          {#each g.items as h}
            {@const i = nodeHits.length + hits.indexOf(h)}
            <button type="button" class="hit" aria-selected={i === cur} onmouseenter={() => (cur = i)} onclick={() => pick(h)}>
              <span class="t">{h.title}{#if h.kind === 'verb'} <code>{h.id}</code>{/if}</span>
              <span class="w">{h.kind === 'goal' ? 'Walks you through it.' : h.kind === 'place' ? 'Takes you there.' : 'Opens a form, filled in for you.'} Lives in {h.where}.</span>
            </button>
          {/each}
        {/each}
      {/if}
    </div>
    <button type="button" class="scrim" aria-label="Close search" onclick={() => { S.finder = false; browse = false; }}></button>
  {/if}
</div>

<style>
  .finder{position:relative;flex:1;max-width:520px;min-width:220px}
  .box{display:flex;align-items:center;gap:8px;background:var(--sunk);border:1px solid var(--line);border-radius:min(10px,var(--round));padding:0 10px;height:38px;color:var(--faint);position:relative;z-index:31}
  .open .box{border-color:var(--crest)}
  .box input{flex:1;border:0;background:none;outline:none;font-size:min(14.5px,var(--ctl));color:var(--ink)}
  .drop{position:absolute;top:44px;left:0;right:0;z-index:31;background:var(--s1);border:1px solid var(--line2);border-radius:min(12px,var(--round));box-shadow:0 30px 70px rgba(0,0,0,.6);max-height:70vh;overflow:auto;padding:6px;min-width:520px}
  .scrim{position:fixed;inset:0;z-index:30;background:rgba(5,4,10,.4);border:0}
  .sec{font:600 12px var(--body);color:var(--faint);padding:8px 10px 4px}
  .hit{display:flex;flex-direction:column;width:100%;text-align:left;border:0;background:none;padding:8px 10px;border-radius:min(8px,var(--round))}
  .hit[aria-selected=true]{background:var(--s3)}
  .hit .t{font-size:min(14px,var(--ctl))}.hit code{color:var(--faint);margin-left:6px}
  .hit .w{font-size:12px;color:var(--dim)}
  .pop{display:flex;flex-wrap:wrap;gap:6px;padding:4px 10px 10px}
  .pop button{border:1px solid var(--line);background:var(--s2);border-radius:min(999px,var(--round));padding:4px 12px;font-size:13px}
  .all{display:flex;justify-content:space-between;width:100%;border:0;border-top:1px solid var(--line);background:none;padding:12px 10px;text-align:left;font-weight:600}
  .all span{font-weight:400;color:var(--dim);font-size:12.5px}
  .tree{display:grid;grid-template-columns:170px minmax(0,1fr);gap:8px;max-height:56vh}
  .modes{display:flex;flex-direction:column;gap:2px}
  .modes button{display:flex;flex-direction:column;text-align:left;border:0;background:none;padding:7px 10px;border-radius:min(8px,var(--round))}
  .modes button[aria-pressed=true]{background:var(--s3)}.modes small{color:var(--dim);font-size:11.5px}
  .items{overflow:auto}
  .it{padding:4px 6px 8px}
  .ith{display:flex;flex-direction:column;text-align:left;border:0;background:none;padding:4px;border-radius:min(6px,var(--round));width:100%}
  .ith:hover{background:var(--s2)}.ith small{color:var(--dim);font-size:12px}
  .vs{display:flex;flex-wrap:wrap;gap:4px;padding:2px 4px}
  .vs button{font-family:var(--mono);font-size:11px;border:1px solid var(--line);background:var(--sunk);border-radius:min(5px,var(--round));padding:1px 6px;color:var(--dim)}
  .vs button:hover{color:var(--ink);border-color:var(--crest)}
  .empty{padding:14px;color:var(--dim)}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0}
</style>
