<script lang="ts">
  // The link picked on the map: how much is to spare each way, and why.
  import { bestCase } from './bestcase';
  import { D, S, act, band } from './store.svelte';
  import LinkWhy from './LinkWhy.svelte';
  import Act from './Act.svelte';
  let { i }: { i: number } = $props();
</script>

{#if D.links[i]}
    {@const l = D.links[i]}
  {@const A = D.nodes[l[0]]}{@const Bn = D.nodes[l[1]]}
  {@const pin = (D.view?.pinned ?? []).find(p => (p.a === A.name && p.b === Bn.name) || (p.a === Bn.name && p.b === A.name))}
  <header><small>Link, {l[2].toFixed(1)} km</small><h3>{A.name} and {Bn.name}</h3><div class="btns"><span class="chip">{band(l[3])}</span></div></header>
  <div class="pad">
    <p class="plain">{l[3] > 10 ? 'A solid link both ways.' : l[3] > 0 ? 'Works, with little to spare: a busy channel or wet leaves will cost it packets.' : 'Does not close in at least one direction.'}</p>
    <dl class="kv"><dt>{Bn.name} hears {A.name}</dt><dd>{l[4] > 0 ? '+' : ''}{l[4]} dB to spare</dd><dt>{A.name} hears {Bn.name}</dt><dd>{l[5] > 0 ? '+' : ''}{l[5]} dB to spare</dd></dl>
    {#if pin}<div class="pinned"><span>Runs on a measured {pin.loss_db.toFixed(1)} dB of path loss{pin.note ? `: ${pin.note}` : ''}, not the model's.</span><button type="button" class="btn" data-verb="link.unpin" onclick={() => act('link.unpin', { a: A.name, b: Bn.name })}>Back to the model</button></div>
    {:else}<p class="note tell">Higher is stronger. Below 0 the far end cannot decode it. The model is a best case: {bestCase(D.view)} ({D.view?.calib}).</p>{/if}
    <div class="btns"><Act icon="ok" word="Pin" verb="link.pin" long={pin ? 'Change the measured loss' : 'Pin a measured loss'} tip="Run this link on a loss you measured rather than the model's" onclick={() => act('link.pin', { a: A.name, b: Bn.name })} /><Act icon="routes" word="Routes" verb="plan.routes" long="Routes through here" onclick={() => act('plan.routes')} /></div>
    {#key A.name + '|' + Bn.name}<LinkWhy a={A.name} b={Bn.name} auto={S.why} />{/key}
  </div>
{/if}

<style>
  header{padding:14px 16px 10px;border-bottom:1px solid var(--line);flex-shrink:0}
  header small{color:var(--faint);font-size:12.5px}
  header h3{font-size:19px;margin:2px 0 6px;overflow-wrap:anywhere}
  .pad{padding:14px 16px;display:flex;flex-direction:column;gap:12px}
  .plain{margin:0;font-size:min(14px,var(--ctl))}
  .kv{display:grid;grid-template-columns:auto 1fr;gap:4px 14px;font-size:13px;margin:0}
  .kv dt{color:var(--dim)}.kv dd{margin:0;text-align:right;font-family:var(--mono);font-size:12px}
  .pinned{display:grid;gap:6px;border:1px solid var(--line);background:var(--s2);border-radius:min(10px,var(--round));padding:10px 12px;margin:0 0 8px;font-size:13px}.pinned .btn{justify-self:start}
</style>
