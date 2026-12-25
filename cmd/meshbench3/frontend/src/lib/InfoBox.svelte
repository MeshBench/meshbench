<script lang="ts">
  // Describes whatever the pointer or the keyboard is on, in one place that
  // never moves, so nothing has to stand on the panel to explain itself.
  import { INFO } from './info.svelte';
</script>

<div class="info" role="note" aria-label="Info">
  {#if INFO.text || INFO.name}{#if INFO.name}<b>{INFO.name}</b>{/if}<p>{INFO.text}</p>
  {:else}<b>Info</b><p class="rest">Point at anything and it is described here.</p>{/if}
</div>

<style>
  .info{flex:none;height:88px;overflow:auto;border-top:1px solid var(--line);background:var(--sunk);padding:7px 11px;font-size:12.5px;line-height:1.45}
  b{font-weight:600;display:block}p{margin:1px 0 0;color:var(--dim)}.rest{color:var(--faint)}
</style>
