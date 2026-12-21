<script lang="ts">
  // A node's own command line and wiring, where its build is a program for a
  // Linux board: shown only then. Unticked, the node runs as its build says.
  import { B } from './api';
  import { toast } from './store.svelte';
  import LinuxLaunch from './LinuxLaunch.svelte';

  let { node, build = '', heading = '' }: { node: string; build?: string; heading?: string } = $props();
  let d = $state<any>(null);
  let presets = $state<any[]>([]);
  let placeholders = $state<string[]>([]);

  async function read() {
    const r = await B.Ask('node.linux', { node });
    d = r.ok ? r.value : null;
    if (d?.build_linux && !placeholders.length) {
      const det = await B.Ask('firmware.details', { version: d.build });
      if (det.ok) { presets = det.value.linux_presets ?? []; placeholders = det.value.linux_placeholders ?? []; }
    }
  }
  $effect(() => { void build; read(); });
  async function save(l: any) {
    const r = await B.Ask('node.linux', { node, linux: l });
    toast(r.said); read();
  }
</script>

{#if d?.build_linux}
  {#if heading}<h4>{heading}</h4>{/if}
  <dl class="nl">
    <LinuxLaunch term="Wiring" label="Own wiring" base={d.build_linux}
      tip="Give this node its own command line, SPI device and radio lines instead of its build's: for two of one program on different radio hats. Takes effect at its next start."
      launch={d.own ?? null} {presets} {placeholders} onsave={save} />
  </dl>
{/if}

<style>
  .nl{margin:0;font-size:13px}
  .nl :global(dt){display:none}
  .nl :global(dd){margin:0}
</style>
