<script lang="ts">
  // What a restart would lose, or has just lost, and the ways to keep it.
  import { typeAt, type Info } from './nodeinfo';
  let { n, bench, onstartup }: { n: Info; bench: boolean; onstartup?: (lines: string[]) => void } = $props();
  const command = (l: string) => typeAt(bench, n.name, l);
</script>

{#if n.unsaved?.length}
  <div class="keep" role="status"><b>{n.unsaved.length} {n.unsaved.length === 1 ? 'setting' : 'settings'} not saved</b><span>{n.name} holds {n.unsaved.length === 1 ? 'it' : 'them'} in memory only, so a restart loses {n.unsaved.length === 1 ? 'it' : 'them'}: {n.unsaved.join(' · ')}</span>
    <button type="button" class="btn" onclick={() => command('region save')}>Save on the node</button>{#if onstartup}<button type="button" class="btn" onclick={() => onstartup?.(n.unsaved ?? [])}>Add to its start-up script</button>{/if}</div>
{:else if n.lost?.length}
  <div class="keep" role="status"><b>Lost when {n.name} restarted</b><span>{n.lost.join(' · ')}</span>
    <button type="button" class="btn" onclick={async () => { for (const l of n.lost ?? []) await command(l); await command('region save'); }}>Type them again and save</button>{#if onstartup}<button type="button" class="btn" onclick={() => onstartup?.(n.lost ?? [])}>Add to its start-up script</button>{/if}</div>
{/if}

<style>
  .keep{display:flex;flex-wrap:wrap;gap:6px 8px;align-items:center;margin:8px 0;padding:8px 10px;border:1px solid var(--line);border-left:3px solid var(--warn);border-radius:min(6px,var(--round));font-size:12.5px}
  .keep b{width:100%}
  .keep span{width:100%;color:var(--dim);font-family:var(--mono);font-size:11.5px}
</style>
