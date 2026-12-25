<script lang="ts">
  // What a first build costs, said before it is pressed: the session
  // downloads the build tools itself when this computer has none.
  import { B } from './api';
  let mb = $state(0);
  B.Ask('resource.list', {}).then(r => {
    const t = (((r.value as any)?.resources ?? []) as { name: string; state: string; bytes: number }[]).find(x => x.name === 'zig');
    if (t?.state === 'available') mb = Math.round(t.bytes / 1e6);
  });
</script>

{#if mb}<p class="dim">The first build also downloads the build tools, about {mb} MB, so it takes a few minutes longer.</p>{/if}

<style>.dim{color:var(--dim);font-size:13px;margin:0}</style>
