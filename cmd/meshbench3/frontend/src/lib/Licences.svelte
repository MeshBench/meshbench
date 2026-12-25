<script lang="ts">
  // What MeshBench ships under: each group folded to a line with its count,
  // each entry its licence and a link, and the full text behind a click
  // where the inventory carries one. Read from the build, so it works offline.
  import { B } from './api';
  let file = $state<any>(null);
  let q = $state('');
  $effect(() => { B.Licences().then(f => (file = f)); });
  const match = (e: any) => !q || `${e.name} ${e.licence} ${e.detail ?? ''}`.toLowerCase().includes(q.toLowerCase());
</script>

<h3>Licences and credits</h3>
<p>MeshBench is free software under the GPL, version 3 or later. These are the projects it carries or downloads, and the terms each comes under.</p>
<input class="q" type="search" placeholder="Find a project or licence" aria-label="Find a project or licence" bind:value={q} />
{#if !file}<p>Reading the list…</p>
{:else}
  {#each file.sections ?? [] as s (s.key)}
    {@const rows = (s.entries ?? []).filter(match)}
    {#if rows.length}
      <details class="sec" open={!!q}>
        <summary><b>{s.title}</b><span>{rows.length}</span></summary>
        {#if s.blurb}<p class="blurb">{s.blurb}</p>{/if}
        <ul>
          {#each rows as e (e.name)}
            <li>
              <div class="row"><b>{e.name}</b><span class="lic">{e.licence}</span></div>
              {#if e.detail}<small>{e.detail}</small>{/if}
              {#if e.link}<a href={e.link} target="_blank" rel="noreferrer">{e.link.replace(/^https?:\/\//, '')}</a>{/if}
              {#if e.text}<details class="txt"><summary>The licence text</summary><pre>{e.text}</pre></details>{/if}
            </li>
          {/each}
        </ul>
      </details>
    {/if}
  {/each}
{/if}

<style>
  .q{width:min(360px,100%);margin:4px 0 12px;background:var(--sunk);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:7px 9px;color:var(--ink);font-size:min(13.5px,var(--ctl))}
  .sec{border:1px solid var(--line);border-radius:min(10px,var(--round));background:var(--s1);margin-bottom:8px}
  .sec>summary{display:flex;justify-content:space-between;padding:10px 14px;cursor:pointer;font-size:min(14px,var(--ctl))}
  .sec>summary span{color:var(--faint);font-variant-numeric:tabular-nums}
  .blurb{margin:0 14px 8px}
  ul{list-style:none;margin:0;padding:0 14px 10px;display:grid;gap:8px}
  li{display:grid;gap:2px;border-top:1px solid var(--line);padding-top:8px;font-size:13px}
  .row{display:flex;justify-content:space-between;gap:12px}
  .lic{color:var(--dim);font-size:12.5px}
  small{color:var(--faint);font-size:12px}
  a{font-size:12px;color:var(--crest);word-break:break-all}
  .txt summary{font-size:12px;color:var(--dim);cursor:pointer}
  pre{white-space:pre-wrap;font:11.5px/1.5 var(--mono);color:var(--dim);max-height:320px;overflow:auto;background:var(--sunk);padding:10px;border-radius:min(8px,var(--round))}
</style>
