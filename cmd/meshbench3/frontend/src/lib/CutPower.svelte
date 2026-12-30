<script lang="ts">
  // Takes an emulated board's power away at once, as if its battery came out.
  import { toast } from './store.svelte';

  let { node, api }: { node: string; api: any } = $props();
  async function cut() {
    const r = await api.Do('node.cut_power', { node });
    if (!r.ok) { toast(r.said); return; }
    toast(r.value?.during ? `${node} lost power in the middle of ${r.value.during}` : `${node} lost power. It was not saving.`);
  }
</script>

<button type="button" class="btn" title="As if its battery came out: no warning, no tidying up. It stays off until you start it." onclick={cut}>Cut power</button>
