<script lang="ts">
  // The lines at the foot of the window: one that fades for what was done, and
  // a stack that stays for what went wrong.
  import { T, close, type Notice } from './messages.svelte';
  import { B, BB } from './api';
  function put(n: Notice) { (n.from === 'board' ? BB : B).Do('warnings.dismiss', { id: n.warning }); }
  function shut(n: Notice) { close(n, put); }
</script>

{#if T.failures.length}
  <div class="fails" role="alert">
    {#each T.failures as n (n.key)}
      <div class="fl"><span>{n.text}</span><button type="button" aria-label="Close this message" onclick={() => shut(n)}>×</button></div>
    {/each}
    {#if T.failures.length > 1}<button type="button" class="all" onclick={() => [...T.failures].forEach(shut)}>Close all</button>{/if}
  </div>
{/if}
{#if T.msg}<div class="toast" role="status">{T.msg}{#if T.act}<button type="button" onclick={() => { const f = T.act; T.msg = ''; T.act = null; f?.(); }}>{T.label}</button>{/if}</div>{/if}

<style>
  .toast{position:fixed;bottom:40px;left:50%;transform:translateX(-50%);z-index:60;background:var(--ink);color:var(--bg);padding:8px 8px 8px 16px;border-radius:10px;font-size:13.5px;max-width:80vw;display:flex;align-items:center;gap:12px;min-height:40px}
  .toast button{border:0;background:var(--bg);color:var(--ink);border-radius:7px;padding:5px 12px;font-weight:600;font-size:13px}
  .fails{position:fixed;z-index:70;right:16px;bottom:44px;width:min(420px,calc(100% - 32px));display:flex;flex-direction:column;gap:6px;align-items:stretch}
  .fl{display:flex;align-items:flex-start;gap:10px;background:var(--s3);border:1px solid var(--line2);border-left:4px solid var(--fail);border-radius:10px;padding:10px 8px 10px 12px;font-size:13.5px;line-height:1.45;color:var(--ink);box-shadow:0 14px 40px rgba(0,0,0,.5)}
  .fl span{flex:1;overflow-wrap:anywhere;user-select:text}
  .fl button{border:0;background:none;color:var(--dim);font-size:18px;line-height:1;padding:2px 6px;border-radius:6px}
  .fl button:hover{color:var(--ink);background:var(--s2)}
  .all{align-self:flex-end;border:1px solid var(--line2);background:var(--s2);color:var(--dim);border-radius:8px;padding:3px 10px;font-size:12.5px}
</style>
