<script lang="ts">
  // An emulated board's own display, read from its framebuffer a few times a
  // second while it runs, with its buttons and what can be done with a frame.
  // A read still in flight is not doubled up, and a hidden window reads nothing.
  import { untrack } from 'svelte';
  import { B } from './api';
  import { toast } from './store.svelte';
  import { pickSave } from './parts.svelte';
  import type { Profile } from './emu.svelte';
  import BoardHands from './BoardHands.svelte';

  let { node, api, prof, running, fit = false }: { node: string; api: any; prof?: Profile; running: boolean; fit?: boolean } = $props();
  let shot = $state(''), paused = $state(false), busy = false;
  const named = $derived(node);
  async function look() {
    if (busy || document.hidden) return;
    busy = true;
    const at = named;
    try {
      const r = await api.Do('board.screenshot', { node: at });
      const path = r.ok ? (r.value as any)?.path : '';
      const data = path ? await B.ImageData(path) : '';
      if (data && at === named) shot = data;
    } finally { busy = false; }
  }
  $effect(() => { named; untrack(() => { shot = ''; paused = false; }); });
  $effect(() => {
    if (!running || paused) return;
    look();
    const t = setInterval(look, 400);
    return () => clearInterval(t);
  });
  async function keep() {
    const p = await pickSave(`Save ${node}'s screen`, `${node.replace(/[^\w .-]+/g, '-')}-screen.png`, '*.png');
    if (!p) return;
    const r = await api.Do('board.screenshot', { node, to: p });
    toast(r.ok ? `Saved to ${r.value?.path}` : r.said);
  }
</script>

<BoardHands {node} {api} {prof} {running} {shot} {fit} screen>{#if running}<button type="button" class="btn" onclick={() => (paused = !paused)}>{paused ? 'Follow it live' : 'Hold this frame'}</button>{/if}<button type="button" class="btn ghost" disabled={!running} onclick={keep}>Save a copy…</button></BoardHands>
