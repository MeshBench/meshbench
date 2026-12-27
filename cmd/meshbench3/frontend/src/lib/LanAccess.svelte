<script lang="ts">
  // Whether this computer's firewall lets a phone in, shown only when it does
  // not, with the button that has Windows ask again. The session's
  // firewall.state says; on Linux and macOS there is nothing to show.
  import { toast } from './store.svelte';

  let { api }: { api: { Do: (verb: string, p: Record<string, string>) => Promise<{ ok: boolean; said: string; value: unknown }> } } = $props();
  type St = { asks: boolean; allowed: string[]; blocked: string[] };
  let st = $state<St | null>(null);
  async function read() { const r = await api.Do('firewall.state', {}); if (r.ok) st = r.value as St; }
  $effect(() => { read(); const t = setInterval(read, 2000); return () => clearInterval(t); });
  async function allow() { toast((await api.Do('firewall.allow', {})).said); }

  const NAMES: Record<string, string> = { public: 'public', private: 'private', domain: 'work' };
  const where = $derived((st?.blocked.length ?? 0) > 2 ? 'every network' : `${(st?.blocked ?? []).map(b => NAMES[b] ?? b).join(' and ')} networks`);
</script>

{#if st?.asks && (st.blocked.length || !st.allowed.length)}
  <div class="lan" role="status">
    <p><b>Windows Firewall is keeping phones out</b>
      <span>{st.blocked.length ? `It blocks MeshBench on ${where}, which is what pressing Cancel on its question does. Most home Wi-Fi counts as public until it is changed.` : 'It has not been told to let other devices reach MeshBench. If it is asking now, press Allow access.'}</span></p>
    <div class="row"><button type="button" class="btn pri" onclick={allow}>Let phones in</button><span class="dim">Windows asks for permission. Apps on this computer connect without it.</span></div>
  </div>
{/if}

<style>
  .lan{display:flex;flex-direction:column;gap:8px;border:1px solid var(--line);border-left:3px solid var(--warn);border-radius:min(8px,var(--round));padding:10px 12px;font-size:13px}
  .lan p{margin:0;display:flex;flex-direction:column;gap:2px}
  span{color:var(--dim)}
  .row{display:flex;flex-direction:column;gap:6px;align-items:flex-start}
</style>
