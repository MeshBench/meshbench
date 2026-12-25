<script lang="ts">
  // The panel's one main action, with the other ways of doing it in a menu on
  // its edge.
  import Act from './Act.svelte';
  import MenuButton from './MenuButton.svelte';
  import type { Item } from './menus';
  let { icon, word, tip = '', verb = '', disabled = false, onclick, items }: { icon: string; word: string; tip?: string; verb?: string; disabled?: boolean; onclick: () => unknown; items: Item[] } = $props();
</script>

<span class="split" class:alone={disabled}><Act {icon} {word} {tip} {verb} {disabled} pri {onclick} />{#if !disabled}<MenuButton {items} label="Other ways to do this" cls="btn pri more">▾</MenuButton>{/if}</span>

<style>
  .split{display:inline-flex}
  .split :global(.act){border-radius:var(--round) 0 0 var(--round)}
  .alone :global(.act){border-radius:var(--round)}
  .split :global(.more){border-radius:0 var(--round) var(--round) 0;border-left:1px solid var(--line2);padding:4px 7px}
</style>
