<script lang="ts">
  // Is this board behaving like the board it says it is: what it should have,
  // beside what its firmware did with it. What needs somebody is on top with
  // its reason; the rest is there to be opened.
  import { S } from './store.svelte';
  import { attention, groups, tally, worst, WORD, type Check } from './boardcheck';

  let { node, api, onradio }: { node: string; api: any; onradio?: () => void } = $props();
  let c = $state.raw<Check | null>(null), said = $state('');
  // The parent hands over a fresh node on every view update. Read directly, the
  // name re-ran this each time, and shut whatever had just been opened.
  const named = $derived(node), asked = $derived(api);
  $effect(() => {
    const at = named, from = asked; let off = false;
    c = null;
    const read = async () => {
      const r = await from.Do('board.check', { node: at });
      if (off) return;
      c = r.ok ? r.value : null; said = r.ok ? '' : r.said;
    };
    read();
    const t = setInterval(read, 2000);
    return () => { off = true; clearInterval(t); };
  });
  const look = $derived(c?.running ? attention(c.rows) : []);
</script>

<section class="bc" aria-label="Board check" data-verb="board.check">
  <h4>Board check</h4>
  {#if c}
    <p class="sum" role="status"><i class={worst(c)}></i>{c.summary}</p>
    {#each look as r (r.group + r.name)}
      <article class={r.verdict}>
        <b>{r.name}</b>{#if r.where}<code>{r.where}</code>{/if}<span class="v">{WORD[r.verdict]}</span>
        <dl><dt>Should be</dt><dd>{r.expected}</dd><dt>Is</dt><dd>{r.found}</dd></dl>
        <p>{r.why}</p>
        {#if r.see === 'node.radio' && onradio}<button type="button" class="btn" onclick={onradio}>Compare its radio settings</button>{/if}
      </article>
    {/each}
    {#each groups(c.rows) as g (g.name)}
      <details>
        <summary>{g.name}<span>{c.running ? tally(g.rows) : `${g.rows.length} to check`}</span></summary>
        <ul>{#each g.rows as r (r.name + r.where)}
          <li title={r.why}><i class={r.verdict}></i><div><b>{r.name}</b>{#if r.where}<code>{r.where}</code>{/if}<span class="was">{r.expected}</span></div><div class="is">{r.found}<span class="v">{WORD[r.verdict]}</span></div></li>
        {/each}</ul>
      </details>
    {/each}
    {#if S.guided}<p class="note tell">Rest on a row for the reason. Reading this does not disturb the node.</p>{/if}
  {:else if said}<p class="note">{said}</p>{/if}
</section>

<style>
  .bc{display:flex;flex-direction:column;gap:8px}
  h4{margin:0;font:600 13px var(--body)}
  p{margin:0;font-size:12.5px}
  .sum{display:flex;gap:8px;align-items:baseline;font-size:13px}
  i{flex:none;width:8px;height:8px;border-radius:50%;border:1.5px solid var(--faint)}
  i.ok{background:var(--pass);border-color:var(--pass)}i.check{background:var(--warn);border-color:var(--warn)}i.fault{background:var(--fail);border-color:var(--fail)}
  article{display:grid;grid-template-columns:auto 1fr auto;gap:4px 8px;align-items:baseline;border:1px solid var(--line);border-left:3px solid var(--warn);border-radius:min(8px,var(--round));padding:8px 10px;background:var(--s2);font-size:13px}
  article.fault{border-left-color:var(--fail)}
  article .v{grid-column:3;color:var(--warn)}article.fault .v{color:var(--fail)}
  article dl,article p,article .btn{grid-column:1/-1}article p{color:var(--dim)}article .btn{justify-self:start}
  dl{display:grid;grid-template-columns:auto 1fr;gap:2px 12px;margin:0;font-size:12.5px}dt{color:var(--dim)}dd{margin:0}
  code{font-size:11px;color:var(--dim);white-space:nowrap}
  .v{font-size:11.5px;color:var(--faint)}
  summary{cursor:pointer;font-size:13px}summary span{color:var(--dim);font-size:12px;margin-left:8px}
  ul{list-style:none;margin:6px 0 0;padding:0;display:flex;flex-direction:column}
  li{display:grid;grid-template-columns:auto 1fr minmax(0,1fr);gap:8px;padding:5px 0;border-top:1px solid var(--line);font-size:12.5px;align-items:baseline}
  li b{font-weight:500}li code{margin-left:6px}
  .was,.is .v{display:block;color:var(--dim);font-size:11.5px}.is{text-align:right;overflow-wrap:anywhere}
</style>
