<script lang="ts">
  // The way from a Breadboard part's build to every build there is for its
  // board, whoever publishes it. One picked there comes back to the part.
  import Act from './Act.svelte';
  import { MB, type BNode } from './bench.svelte';
  import { loadLibrary } from './emu.svelte';
  import { takeImage } from './boardimage';
  import { findBuild } from './files.svelte';
  import { HOST, HOST_ROLE, type Build } from './fwwords';

  let { n }: { n: BNode } = $props();
  async function use(b: Build) {
    if (!MB.nodes.includes(n)) return `${n.name} is no longer on the breadboard.`;
    if ((n.board ?? '') !== b.board) return `${n.name} is on another board now.`;
    await loadLibrary(1);
    if (b.board) takeImage(n, { role: b.role, version: b.label }); else n.build = b.label;
    return '';
  }
</script>

<Act icon="get" word="More firmware" tip="Every build there is for {n.board ? 'this board' : 'this computer'}, from MeshCore and everyone else, and where to add your own." onclick={() => findBuild({ who: n.name, device: n.board || HOST, role: HOST_ROLE[n.k] ?? '', only: true, use })} />
