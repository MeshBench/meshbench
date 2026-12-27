<script lang="ts">
  // What every node did with one transmission: the one open now, or one of
  // the last few the run sent, opened from here. The Dock's Packet tab has
  // the whole dissection.
  import { B } from './api';
  import { D, S, toast } from './store.svelte';
  import { opened, sender } from './events';
  import { clock } from './files.svelte';
  import NextStep from './NextStep.svelte';
  import WhoRelayed from './WhoRelayed.svelte';
  import Act from './Act.svelte';

  const pk = $derived(opened(D.view?.packet) as any);
  const recent = $derived.by(() => {
    const seen = new Set<number>(), out: { id: number; label: string }[] = [];
    for (const e of [...(D.events ?? [])].reverse()) {
      if (e.class !== 'sent' || !e.packet || seen.has(e.packet)) continue;
      seen.add(e.packet); out.push({ id: e.packet, label: `From ${e.from} at ${clock(e.at / 1000)}` });
      if (out.length >= 8) break;
    }
    return out;
  });
  async function open(id: number) { const r = await B.Do('packet.open', { id: String(id) }); if (!r.ok) toast(r.said); }
</script>

{#if pk}
  <dl class="kv"><dt>From</dt><dd>{pk.Origin}{sender(pk) === pk.Origin ? '' : `, relaying ${sender(pk)}`}</dd><dt>Kind</dt><dd>{pk.PayloadType} · {pk.RouteType}</dd><dt>Path</dt><dd>{(pk.Path ?? []).join(' → ') || 'direct'}</dd><dt>Heard</dt><dd>{pk.Heard} heard, {pk.Missed} missed</dd><dt>Copies on air</dt><dd>{pk.Transmissions} reaching {pk.Reached}</dd></dl>
  <WhoRelayed given={{ origin: sender(pk), transmissions: pk.Transmissions, relayed_by: pk.RelayedBy ?? [], heard_not_relayed: pk.HeardNotRelayed ?? [], not_relayed_why: pk.NotRelayedWhy ?? {}, never_heard: pk.NeverHeard ?? [], not_reached: pk.NotReached ?? [] }} />
  <div class="btns"><Act icon="packet" word="Fields" long="Every field" tip="The whole dissection, in the Packet tab under the map." onclick={() => (S.dock = 'Packet')} /></div>
{/if}
<h4>{pk ? 'Open another' : 'Open one'}</h4>
{#each recent as r (r.id)}<button type="button" class="row" onclick={() => open(r.id)}>{r.label}</button>{:else}<NextStep status="Nothing sent yet" once="Every transmission can be opened here, or from its mark on the Timeline." />{/each}

<style>
  .kv{display:grid;grid-template-columns:auto minmax(0,1fr);gap:4px 12px;margin:0 0 10px}.kv dt{color:var(--faint)}.kv dd{margin:0;overflow-wrap:anywhere}
  h4{font:600 13px var(--body);color:var(--dim);margin:14px 0 4px}
  .row{display:block;width:100%;text-align:left;border:0;border-top:1px solid var(--line);background:none;color:var(--ink);padding:7px 0}
  .row:hover{color:var(--crest)}
</style>
