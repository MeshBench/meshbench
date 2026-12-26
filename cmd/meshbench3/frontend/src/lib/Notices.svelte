<script lang="ts">
  // The lines at the foot of the window: one that fades for what was done, and
  // a strip that stays for what went wrong. The strip takes room of its own
  // rather than lying over the window: a stack in the corner covered the
  // panel's buttons until every message had been closed.
  import { T, close, type Notice } from './messages.svelte';
  import { B, BB } from './api';
  function put(n: Notice) { (n.from === 'board' ? BB : B).Do('warnings.dismiss', { id: n.warning }); }
  let all = $state(false), tall = $state(0);
  const more = $derived(T.failures.length - 1);
  const said = $derived(all ? T.failures : T.failures.slice(-1));
  $effect(() => { if (more < 1) all = false; });
  $effect(() => { document.documentElement.style.setProperty('--fails', `${T.failures.length ? tall : 0}px`); });
  function shut(n: Notice) { close(n, put); }
</script>

{#if T.failures.length}
  <div class="fails" role="alert" bind:clientHeight={tall}>
    {#each said as n (n.key)}
      <div class="fl"><span>{n.text}</span><button type="button" aria-label="Close this message" onclick={() => shut(n)}>×</button></div>
    {/each}
    {#if more > 0}<div class="row"><button type="button" class="all" aria-expanded={all} onclick={() => (all = !all)}>{all ? 'Show the last one' : `${more} more`}</button><button type="button" class="all" onclick={() => [...T.failures].forEach(shut)}>Close all</button></div>{/if}
  </div>
{/if}
{#if T.msg}<div class="toast" role="status">{T.msg}{#if T.act}<button type="button" onclick={() => { const f = T.act; T.msg = ''; T.act = null; f?.(); }}>{T.label}</button>{/if}</div>{/if}

<style>
  .toast{position:fixed;bottom:calc(40px + var(--fails,0px));left:50%;transform:translateX(-50%);z-index:60;background:var(--ink);color:var(--bg);padding:8px 8px 8px 16px;border-radius:min(10px,var(--round));font-size:min(13.5px,var(--ctl));max-width:80vw;display:flex;align-items:center;gap:12px;min-height:min(40px,var(--row))}
  .toast button{border:0;background:var(--bg);color:var(--ink);border-radius:min(7px,var(--round));padding:5px 12px;font-weight:600;font-size:13px}
  .fails{position:fixed;z-index:70;left:0;right:0;bottom:0;max-height:40vh;overflow:auto;display:flex;flex-wrap:wrap;align-items:center;gap:0 10px;background:var(--s3);border-top:2px solid var(--fail);padding:4px 10px}
  .fl{flex:1 1 60%;display:flex;align-items:center;gap:10px;padding:4px 0;font-size:min(13.5px,var(--ctl));line-height:1.4;color:var(--ink)}
  .row{display:flex;gap:6px;margin-left:auto}
  .fl span{flex:1;overflow-wrap:anywhere;user-select:text}
  .fl button{border:0;background:none;color:var(--dim);font-size:18px;line-height:1;padding:2px 6px;border-radius:min(6px,var(--round))}
  .fl button:hover{color:var(--ink);background:var(--s2)}
  .all{border:1px solid var(--line2);background:var(--s2);color:var(--dim);border-radius:min(8px,var(--round));padding:3px 10px;font-size:12.5px}
</style>
