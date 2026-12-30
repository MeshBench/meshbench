<script lang="ts">
  // A node's radio: what it is set to, its strongest link and what its antenna
  // hears.
  import { S, D, act, toast } from './store.svelte';
  import { BV } from './board.svelte';
  import NodeRadio from './NodeRadio.svelte';
  import NodeAir from './NodeAir.svelte';
  import NoiseProp from './NoiseProp.svelte';
  import Act from './Act.svelte';
  import { db } from './decibels';
  import { apiOf, doit, type Info } from './nodeinfo';

  let { n, bench }: { n: Info; bench: boolean } = $props();
  const api = $derived(apiOf(bench));
  const comp = $derived((bench ? BV.comps : D.comps).find(c => c.node === n.name));
  function more(verb: string, params: Record<string, string>) { if (bench) doit(bench, verb, params); else act(verb, params); }
  // The budget verb reads the selection, so this node is selected first.
  async function strongest() {
    const r = await api.Do('nodes.select', { node: n.name });
    if (!r.ok) return toast(r.said);
    const b = await api.Do('budget.for_selection', {});
    if (!b.ok) toast(b.said);
  }
</script>

<NodeRadio node={n.name} {api} playing={bench ? !!BV.view?.playing : S.playing} companion={n.k === 'c'} adoptable={!!comp?.connected && !!comp.ready} />
{#if !bench && n.k !== 'e'}<NoiseProp node={n.name} />{/if}
{#if S.guided}<div class="btns"><button type="button" class="btn" onclick={() => more('radio.preset', { node: n.name })}>Change preset</button>{#if !bench}<button type="button" class="btn" onclick={() => act('node.aim', { node: n.name })}>Aim antenna</button><button type="button" class="btn" onclick={() => act('node.truerf', { node: n.name })}>Detailed physics here</button>{/if}</div>{/if}
{#if !bench}
  {#if S.guided}<button type="button" class="link" onclick={strongest}>Its strongest link, in decibels</button>{:else}<div class="btns"><Act icon="linkb" word="Budget" long="Its strongest link, in decibels" tip="Every term of the budget on its strongest link." verb="budget.for_selection" onclick={strongest} /></div>{/if}
  {#each (D.view?.budgets ?? []).filter(b => b.From === n.name || b.To === n.name) as bd, i}<details open={i === 0}><summary>{bd.From} to {bd.To}</summary><dl class="kv">{#each bd.Terms ?? [] as t}<dt>{t.Name}</dt><dd>{t.DB > 0 ? '+' : ''}{db(t.DB)} dB</dd>{/each}<dt><b>To spare</b></dt><dd><b>{db(bd.MarginDB)} dB</b></dd></dl></details>{/each}
  <NodeAir node={n.name} />
{/if}
{#if bench}<p class="note tell">On a breadboard each link's loss is set by hand, so antenna and height do not apply.</p>{/if}

<style>
  .kv{display:grid;grid-template-columns:auto 1fr;gap:4px 14px;font-size:13px;margin:0}
  .kv dt{color:var(--dim)}
  .kv dd{margin:0;text-align:right;font-family:var(--mono);font-size:12px}
  .link{border:0;background:none;color:var(--dim);text-decoration:underline;padding:0;margin:8px 0 4px;font-size:12.5px}
</style>
