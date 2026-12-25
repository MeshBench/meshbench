<script lang="ts">
  // A button with a menu under it.
  import type { Snippet } from 'svelte';
  import { dismiss } from './dismiss';
  import Menu from './Menu.svelte';
  import type { Item } from './menus';
  let { items, label, tip = '', cls = 'btn', children }: { items: Item[] | (() => Item[]); label: string; tip?: string; cls?: string; children: Snippet } = $props();
  let open = $state(false), el = $state<HTMLButtonElement | null>(null);
  const list = $derived(open ? (typeof items === 'function' ? items() : items) : []);
</script>

<span class="mb" use:dismiss={() => (open = false)}>
  <button bind:this={el} type="button" class={cls} aria-haspopup="menu" aria-expanded={open} aria-label={label} title={tip || label} onclick={() => (open = !open)}>{@render children()}</button>
  {#if open}<Menu items={list} by={el} {label} close={() => { open = false; el?.focus(); }} />{/if}
</span>

<style>.mb{display:inline-flex}</style>
