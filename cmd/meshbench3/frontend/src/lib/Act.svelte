<script lang="ts">
  // One action: an icon and a short word in Full, and the whole phrase in
  // Guided. What it does is its title, which the Info box reads.
  import type { Snippet } from 'svelte';
  import { S } from './store.svelte';
  import Icon from './Icon.svelte';
  let { icon, word, long = '', tip = '', verb = '', pri = false, disabled = false, pressed, onclick, children }: {
    icon: string; word: string; long?: string; tip?: string; verb?: string; pri?: boolean; disabled?: boolean; pressed?: boolean; onclick: () => unknown; children?: Snippet;
  } = $props();
</script>

<button type="button" class="btn act" class:pri {disabled} aria-pressed={pressed} title={tip || long || word} aria-label={long || word} data-verb={verb || undefined} onclick={() => onclick()}>
  {#if !S.guided}<Icon name={icon} size={14} />{/if}{S.guided ? long || word : word}{@render children?.()}
</button>

<style>.act{white-space:nowrap}.act[aria-pressed=true]{border-color:var(--crest)}</style>
