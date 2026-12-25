<script lang="ts">
  // One command typed at many nodes, and each one's answer beside the
  // others, because the answer worth having is which node said something
  // different.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { poll } from './parts.svelte';

  type Reply = { Node: string; Reply: string };
  let command = $state('ver');
  let to = $state('');
  let last = $state('');
  let replies = $state<Reply[]>([]);
  let sending = $state(false);
  $effect(() => poll('fleet', 1000, v => { last = v?.command ?? ''; replies = v?.replies ?? []; }));
  const KINDS: Record<string, string> = { 'simple-repeater': 'every repeater', companion: 'every companion', 'room-server': 'every room server' };
  // Replies that agree are folded into one line, so a fleet of forty that
  // agrees reads as one answer and the one that differs stands out.
  const groups = $derived.by(() => {
    const by = new Map<string, string[]>();
    for (const r of replies) by.set(r.Reply, [...(by.get(r.Reply) ?? []), r.Node]);
    return [...by.entries()].sort((a, b) => a[1].length - b[1].length);
  });
  const SUGGEST = ['ver', 'get name', 'get radio', 'get repeat', 'get advert.interval', 'clock', 'neighbors'];

  // Regions and the any-region flood switch, for every node at once: the
  // verbs answer the whole network when no node is named.
  let regions = $state('#sco #ioi #wls');
  async function setRegions(e: Event) {
    e.preventDefault();
    const rs = regions.split(/[\s,]+/).filter(Boolean);
    if (!rs.length) return;
    const r = await B.Do('nodes.regions', { regions: JSON.stringify(rs) });
    toast(r.said);
  }
  async function anyFlood(on: boolean) { const r = await B.Do('nodes.allow_flood', { on: String(on) }); toast(r.said); }

  async function send(e: Event) {
    e.preventDefault();
    if (!command.trim()) return;
    sending = true;
    const p: Record<string, string> = { command: command.trim() };
    if (KINDS[to]) p.kind = to; else if (to) p.node = to;
    const r = await B.Do('fleet.send', p);
    sending = false;
    if (!r.ok) return toast(r.said);
    const v = r.value as any;
    toast(v?.warning ? v.warning : `Sent to ${v?.sent_to ?? 0} ${v?.sent_to === 1 ? "node" : "nodes"}; their answers arrive as they run`);
  }
</script>

<form class="row" onsubmit={send}>
  <input bind:value={command} list="fleet-suggest" aria-label="The command" />
  <datalist id="fleet-suggest">{#each SUGGEST as c}<option value={c}></option>{/each}</datalist>
  <select bind:value={to} aria-label="To whom">
    <option value="">every node</option>
    {#each Object.entries(KINDS) as [k, label]}<option value={k}>{label}</option>{/each}
    {#each D.nodes as n}<option value={n.name}>{n.name}</option>{/each}
  </select>
  <button type="submit" class="btn pri" disabled={sending || !command.trim()}>Send</button>
</form>
<p class="note">Typed at each node's console exactly as you would type it at one. Only nodes running firmware answer.</p>
<h4>Regions on every node</h4>
<form class="row" onsubmit={setRegions}>
  <input bind:value={regions} aria-label="Regions every node holds" />
  <button type="submit" class="btn" disabled={!regions.trim()}>Give every node these</button>
</form>
<p class="note">A running node is told its regions straight away.</p>
<h4>Floods with no region</h4>
<div class="row"><button type="button" class="btn ghost" onclick={() => anyFlood(true)}>Every node relays them</button><button type="button" class="btn ghost" onclick={() => anyFlood(false)}>Every node refuses them</button></div>
<p class="note">Only a flood sent with no region is affected; one sent under a region is relayed by the nodes that hold it. Takes effect as each node next starts.</p>
{#if last}
  <h4>“{last}”: {replies.length} {replies.length === 1 ? 'answer' : 'answers'}{groups.length > 1 ? `, ${groups.length} different` : ''}</h4>
  {#each groups as [reply, nodes]}
    <div class="grp" class:odd={groups.length > 1 && nodes.length === groups[0][1].length && nodes.length < replies.length / 2}>
      <code>{reply || '(nothing yet)'}</code>
      <span class="who">{nodes.length > 6 ? `${nodes.slice(0, 5).join(', ')} and ${nodes.length - 5} more` : nodes.join(', ')}</span>
    </div>
  {/each}
{/if}

<style>
  .row{display:flex;gap:6px;flex-wrap:wrap}
  .row input,.row select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 10px;color:var(--ink);font-size:13px}
  .row input{flex:1;min-width:120px;font-family:var(--mono)}
  .note{margin:0;color:var(--dim);font-size:12.5px}
  h4{margin:6px 0 0;font-size:13px;font-weight:600}
  .grp{display:flex;flex-direction:column;gap:2px;border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px;font-size:12.5px}
  .grp.odd{border-color:var(--warn)}
  .grp code{font-family:var(--mono);white-space:pre-wrap;word-break:break-word}
  .who{color:var(--dim)}
</style>
