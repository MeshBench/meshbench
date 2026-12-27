<script lang="ts">
  // The repeaters whose loss would cut others off, worst first. Pointing at
  // the answer on the map leaves the panel here: a row dims everything but the
  // repeater and the nodes that hang on it.
  import { D } from './store.svelte';
  import { B } from './api';
  import { MT } from './maptool.svelte';
  import NoNodes from './NoNodes.svelte';

  type Weak = { node: string; cut_off: string[] };
  let weak = $state<Weak[] | null>(null), spare = $state(0), alone = $state<string[]>([]), why = $state(''), on = $state('');
  // Asked again whenever the links it is worked out from change.
  const links = $derived(D.links.map(l => l.join()).join(';'));
  $effect(() => {
    void links;
    if (!D.nodes.length) return;
    let live = true;
    void B.Ask('plan.weak_points', {}).then(r => {
      if (!live) return;
      why = r.ok ? '' : r.said;
      const v = (r.value ?? {}) as { weak?: Weak[]; spare?: number; alone?: string[] };
      weak = r.ok ? v.weak ?? [] : null; spare = v.spare ?? 0; alone = v.alone ?? [];
      const w = weak?.find(x => x.node === on);
      if (w) mark(w); else clear();
    });
    return () => { live = false; };
  });
  $effect(() => clear);
  function mark(w: Weak) { on = w.node; MT.among = [w.node, ...w.cut_off]; }
  function clear() { on = ''; MT.among = []; }
  const count = (n: number) => `${n} ${n === 1 ? 'node' : 'nodes'}`;
</script>

{#if !D.nodes.length}<NoNodes />
{:else if why}<p class="dim">{why[0].toUpperCase() + why.slice(1)}.</p>
{:else if weak}
  {#if weak.length}
    <table aria-label="Weak points"><thead><tr><th>Without</th><th class="num">Cut off</th></tr></thead>
      <tbody>{#each weak as w (w.node)}<tr class:on={on === w.node}>
        <td><button type="button" aria-pressed={on === w.node} title="Shows only {w.node} and what is cut off without it." data-verb="plan.weak_points" onclick={() => (on === w.node ? clear() : mark(w))}>{w.node}</button>{#if on === w.node}<small>{w.cut_off.join(', ')}</small>{/if}</td>
        <td class="num">{count(w.cut_off.length)}</td></tr>{/each}</tbody></table>
  {:else}<p>No single repeater cuts anybody else off.</p>{/if}
  {#if spare}<p class="dim">{spare} {spare === 1 ? 'repeater' : 'repeaters'} could fail with nobody else cut off.</p>{/if}
  {#if alone.length}<p class="dim" title={alone.join(', ')}>{count(alone.length)} cannot reach the rest already: {alone.slice(0, 4).join(', ')}{alone.length > 4 ? ` and ${alone.length - 4} more` : ''}.</p>{/if}
{/if}

<style>
  table{width:100%;border-collapse:collapse;font-size:13px}
  th{text-align:left;color:var(--dim);font-weight:400;padding:4px 0}
  td{border-top:1px solid var(--line);padding:5px 0;vertical-align:top}
  .num{text-align:right}
  td button{border:0;background:none;color:var(--ink);padding:0;font-size:13px;text-align:left}td button:hover{text-decoration:underline}
  .on td button{color:var(--crest)}
  small{display:block;color:var(--dim);font-size:12.5px;padding-top:2px}
  p{margin:10px 0 0}
</style>
