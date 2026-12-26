<script lang="ts">
  import { iconOf } from './icons';
  let { name, size = 16 }: { name: string; size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d={iconOf(name)} /></svg>

<style>svg{flex:none;display:block}</style>
