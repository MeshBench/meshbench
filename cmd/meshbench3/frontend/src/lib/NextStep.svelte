<script lang="ts">
  // Why a panel about the run is empty, and the button that would fill it:
  // place a node, press Play, or wait.
  import { front, onBoard, playing, starting, toggle } from './drive.svelte';
  import { openForm } from './store.svelte';
  import Fix from './Fix.svelte';

  // status is what the panel has none of; once is what to wait for as it runs.
  let { status, once = 'The run is going: it shows here as soon as there is one.' }: { status: string; once?: string } = $props();
  const none = $derived(!(front()?.nodes ?? []).length);
</script>

{#if none}<Fix {status} why={onBoard() ? 'There is nothing on the bench. Drag a part on, or pick Start from.' : 'There are no nodes on the map to run.'} icon="canvas" word="Place a node" verb="nodes.place" go={onBoard() ? undefined : () => openForm('nodes.place')} />
{:else if playing()}<Fix {status} why={once} />
{:else if starting()}<Fix status="{status}: starting" why="The firmware is still starting." />
{:else}<Fix {status} why="Nothing happens until the run is played." icon="play" word="Play" verb="sim.play" go={toggle} />{/if}
