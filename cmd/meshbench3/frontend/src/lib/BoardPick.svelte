<script lang="ts">
  // Which board something is for: one MeshBench has, or none of them.
  import { EMU, boardLabel, loadProfiles } from './emu.svelte';
  import { NO_BOARD } from './fwwords';

  // usual is the board MeshBench takes it for by itself.
  let { value, usual = '', none = true, label, onpick }: { value: string; usual?: string; none?: boolean; label: string; onpick: (device: string) => void } = $props();
  $effect(() => { if (!EMU.profiles.length) loadProfiles(); });
  const names = $derived([...new Set([...EMU.profiles.map(p => p.board), ...[value, usual].filter(b => b && b !== NO_BOARD)])].sort((a, b) => boardLabel(a).localeCompare(boardLabel(b))));
</script>

<select aria-label={label} {value} onchange={e => onpick(e.currentTarget.value)}>
  {#if !value}<option value="">Choose a board…</option>{/if}
  {#each names as b (b)}<option value={b}>{boardLabel(b)}{b === usual ? ' (matched by name)' : ''}</option>{/each}
  {#if none}<option value={NO_BOARD}>Not a board here</option>{/if}
</select>

<style>
  select{background:var(--sunk);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:6px 9px;font-size:min(13.5px,var(--ctl));color:var(--ink);min-width:0;width:100%;max-width:300px}
</style>
