<script lang="ts">
  // A panel about the network's nodes while there are too few, and the two
  // ways to have some.
  import { place } from './placenode.svelte';
  import { goToItem } from './goto.svelte';
  import Act from './Act.svelte';
  import Fix from './Fix.svelte';
  let { status = 'No nodes yet', why = 'Right-click the map to put one where you point, or import a real network.' }: { status?: string; why?: string } = $props();
</script>

<Fix {status} {why} icon="canvas" word="Add one" verb="nodes.place" go={() => place()} />
<div class="btns"><Act icon="import" word="Import" long="Import a network" tip="From a CoreScope or Beacon site, or a file of positions." onclick={() => goToItem('import')} /></div>
