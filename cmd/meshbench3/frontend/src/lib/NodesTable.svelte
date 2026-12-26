<script lang="ts">
  // Every node in the network as one table: who is there and how each is
  // doing. Selecting rows selects nodes, so the panel and the right-click menu
  // act on them as they would from the map.
  import { D, S, KIND } from './store.svelte';
  import { clockOf } from './parts.svelte';

  let q = $state('');
  let pill = $state('all');
  let by = $state<'name' | 'kind' | 'state' | 'sent' | 'heard' | 'lastHeard'>('name');
  let down = $state(false);

  const kindName = (k: string) => KIND[k]?.[0] ?? k;
  // why says what not running means for this node, in words, since an
  // observer that never runs firmware is not the same as a missing build.
  // The counters move every tick, and the shared node list is replaced only
  // when a fact changes; the view itself is fresh each time.
  const live = $derived(D.view?.nodes ?? D.nodes);
  function why(n: (typeof D.nodes)[number]) {
    if (n.state === 'running') return 'running';
    if (n.kind === 'sdr-observer') return 'listening';
    if (n.kind === 'emitter') return 'sends noise';
    if (!n.version) return 'no build';
    return n.state || 'not started';
  }
  const running = (n: (typeof D.nodes)[number]) => ['running', 'listening', 'sends noise'].includes(why(n));
  const PILLS: [string, string, (n: (typeof D.nodes)[number]) => boolean][] = [
    ['all', 'All', () => true],
    ['r', 'Repeaters', n => n.kind.endsWith('repeater')],
    ['c', 'Companions', n => n.kind === 'companion'],
    ['off', 'Not running', n => !running(n)],
  ];
  const rows = $derived.by(() => {
    const f = PILLS.find(p => p[0] === pill)![2], t = q.trim().toLowerCase();
    const out = live.map((n, i) => ({ n, i })).filter(x => f(x.n) && (!t || x.n.name.toLowerCase().includes(t)));
    const val = (x: (typeof out)[number]) => by === 'kind' ? kindName(x.n.kind) : by === 'state' ? why(x.n) : (x.n as any)[by];
    out.sort((a, b) => { const p = val(a), r = val(b); const c = typeof p === 'number' ? p - r : String(p).localeCompare(String(r)); return down ? -c : c; });
    return out;
  });
  function sortBy(k: typeof by) { if (by === k) down = !down; else { by = k; down = k !== 'name' && k !== 'kind' && k !== 'state'; } }
  const picked = (i: number) => (S.sel.kind === 'node' && S.sel.i === i) || S.multi.includes(i);
  function pick(e: MouseEvent, i: number) {
    if (e.shiftKey && S.sel.kind === 'node') { S.multi = S.multi.includes(i) ? S.multi.filter(x => x !== i) : [...S.multi, i]; return; }
    S.sel = { kind: 'node', i }; S.multi = []; S.ntab = 'Overview';
  }
  const COLS: [typeof by, string, boolean][] = [['name', 'Name', false], ['kind', 'Kind', false], ['state', 'State', false], ['sent', 'Sent', true], ['heard', 'Heard', true], ['lastHeard', 'Last heard', true]];
</script>

<div class="top">
  <input bind:value={q} placeholder="Filter by name" aria-label="Filter nodes by name" />
  {#each PILLS as [k, label, f]}<button type="button" class="pill" aria-pressed={pill === k} onclick={() => (pill = k)}>{label} <b>{live.filter(f).length}</b></button>{/each}
</div>
<table>
  <thead><tr>{#each COLS as [k, label, num]}<th class:num aria-sort={by === k ? (down ? 'descending' : 'ascending') : 'none'}><button type="button" onclick={() => sortBy(k)}>{label}{by === k ? (down ? ' ↓' : ' ↑') : ''}</button></th>{/each}</tr></thead>
  <tbody>
    {#each rows as { n, i } (n.name)}
      <tr class:on={picked(i)} onclick={e => pick(e, i)}>
        <td><button type="button" class="nm" aria-pressed={picked(i)}>{n.name}</button></td><td>{kindName(n.kind)}</td><td class:warn={why(n) === 'no build'}>{why(n)}</td>
        <td class="num">{n.sent.toLocaleString()}</td><td class="num">{n.heard.toLocaleString()}</td><td class="num">{clockOf(n.lastHeard)}</td>
      </tr>
    {:else}<tr><td colspan="6" class="none">No node matches.</td></tr>{/each}
  </tbody>
</table>
<p class="note tell">Click a row to select it on the map; shift-click for several, then act on them all. Last heard is in simulated time.</p>

<style>
  .top{display:flex;gap:6px;align-items:center;flex-wrap:wrap;margin-bottom:4px}
  .top input{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 10px;font-size:13px;color:var(--ink);width:180px}
  .pill{border:1px solid var(--line);background:var(--s2);border-radius:min(999px,var(--round));padding:3px 10px;font-size:12.5px;color:var(--dim)}
  .pill[aria-pressed=true]{color:var(--ink);border-color:var(--crest)}.pill b{font-weight:400;color:var(--faint)}
  table{width:100%;border-collapse:collapse;font-size:12.5px}
  th{text-align:left;font-weight:400;color:var(--dim);border-bottom:1px solid var(--line)}
  th button{border:0;background:none;color:inherit;padding:4px 6px;font:inherit}
  th.num,td.num{text-align:right}td.num{font-family:var(--mono);font-size:12px}
  td{padding:3px 6px;border-bottom:1px solid var(--line);white-space:nowrap}
  .nm{border:0;background:none;color:inherit;padding:0;font:inherit;text-align:left}
  tbody tr{cursor:pointer}tbody tr:hover{background:var(--s2)}tr.on{background:var(--tint)}
  .warn{color:var(--warn)}.none{color:var(--faint);cursor:default}
</style>
