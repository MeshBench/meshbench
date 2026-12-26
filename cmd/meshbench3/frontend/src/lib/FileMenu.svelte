<script lang="ts">
  // The MeshBench mark at the far left is the File menu, where people look
  // for one.
  import { listProjects } from './files.svelte';
  import { fileItems } from './menuitems.svelte';
  import MenuButton from './MenuButton.svelte';
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<span class="file" onpointerenter={listProjects} onfocusin={listProjects}>
  <MenuButton items={fileItems} label="File" tip="File: new, open, save, quit" cls="logo"><img src="/mark.svg" alt="" width="22" height="22" /><svg class="caret" viewBox="0 0 10 6" aria-hidden="true"><path d="M1 1l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.6" /></svg></MenuButton>
</span>

<style>
  .file{display:inline-flex}
  .file :global(.logo){display:flex;align-items:center;gap:3px;border:1px solid transparent;background:none;border-radius:min(8px,var(--round));padding:4px 6px;margin:0 6px 4px 0;color:var(--dim)}
  .file :global(.logo:hover),.file :global(.logo[aria-expanded=true]){border-color:var(--line);background:var(--s2);color:var(--ink)}
  .caret{width:10px;height:6px}
</style>
