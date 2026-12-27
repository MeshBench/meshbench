<script lang="ts">
  // A node's own command line and wiring, where its build is a program for a
  // Linux board: shown only then. Unticked, the node runs as its build says.
  import { B } from './api';
  import { BV } from './board.svelte';
  import { toast } from './store.svelte';
  import LinuxLaunch from './LinuxLaunch.svelte';

  // A bench node's wiring is part of its board, so there it is handed over
  // rather than set here: api is the bench's session and onset keeps it.
  let { node, build = '', heading = '', api = B, own, onset }: { node: string; build?: string; heading?: string; api?: any; own?: any; onset?: (l: any) => void } = $props();
  let d = $state<any>(null);
  let presets = $state<any[]>([]);
  let placeholders = $state<string[]>([]);

  // A bench tells its session of a new build a moment after it is chosen, so
  // an answer about another build is asked for again.
  let gone = false;
  async function read(tries = 6) {
    const r = await api.Do('node.linux', { node });
    d = r.ok ? r.value : null;
    if (build && d?.build !== build && tries > 0 && !gone) { d = null; setTimeout(() => read(tries - 1), 700); return; }
    if (d?.build_linux && !placeholders.length) {
      const det = await api.Do('firmware.details', { version: d.build });
      if (det.ok) { presets = det.value.linux_presets ?? []; placeholders = det.value.linux_placeholders ?? []; }
    }
  }
  // A part is on the drawing a moment before its session has it.
  const placed = $derived(api === B || !!BV.view?.nodes?.some(n => n.name === node));
  $effect(() => { gone = false; void build; if (placed) read(); return () => (gone = true); });
  async function save(l: any) {
    if (onset) { onset(l); toast(`${node}'s Linux wiring is changed`); return; }
    const r = await B.Ask('node.linux', { node, linux: l });
    toast(r.said); read();
  }
</script>

{#if d?.build_linux}
  {#if heading}<h4>{heading}</h4>{/if}
  <dl class="nl">
    <LinuxLaunch term="Wiring" label="Own wiring" base={d.build_linux}
      tip="Give this node its own command line, SPI device and radio lines instead of its build's: for two of one program on different radio hats.{onset ? ' Changing it restarts the node.' : ' Takes effect at its next start.'}"
      launch={(onset ? own : d.own) ?? null} {presets} {placeholders} onsave={save} />
  </dl>
{/if}

<style>
  .nl{margin:0;font-size:13px}
  .nl :global(dt){display:none}
  .nl :global(dd){margin:0}
</style>
