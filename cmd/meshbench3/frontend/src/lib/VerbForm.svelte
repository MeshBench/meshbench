<script lang="ts">
  import { goTo } from './goto.svelte';
  import { untrack } from 'svelte';
  import { B } from './api';
  import { pickOpen, pickSave } from './parts.svelte';
  import type { Field, Suggestion } from './api';
  import { D, S, selectedNames, did, toast } from './store.svelte';
  import Answer from './Answer.svelte';
  import { worthShowing } from './answer';

  let fields = $state<Field[]>([]);
  let vals = $state<Record<string, string>>({});
  let src = $state<Record<string, string>>({});
  let open = $state('');
  let opts = $state<Suggestion[]>([]);
  let missing = $state<string[]>([]);
  let refused = $state('');
  // What the last run answered, shown in the form's place until it is put away.
  let got = $state.raw<null | { value: unknown; said: string }>(null);
  let showAll = $state(false);
  // Which suggestion the arrow keys are on. Enter takes that one, and with
  // none chosen it runs the form as typed.
  let at = $state(0), moved = $state(false);

  let verb = $derived(D.verbs.find(v => v.name === S.form));
  let home = $derived.by(() => {
    for (const m of D.modes) for (const g of m.groups) for (const it of g.items) if (it.verbs.includes(S.form)) return { m, it };
    return null;
  });

  $effect(() => {
    const v = S.form; if (!v) return;
    missing = []; refused = ''; open = ''; showAll = false;
    // Only another command starts the form afresh: following the selection and
    // the network too, a node changing state emptied what was half typed.
    let given: Record<string, string> = {};
    const ctx = untrack(() => { got = S.answer; S.answer = null; given = S.given; S.given = {}; return { selected: selectedNames(), mode: S.mode }; });
    B.Form(v, ctx).then(fs => {
      if (S.form !== v) return;
      fields = fs.map(f => (f.name in given ? { ...f, value: given[f.name], source: 'you picked' } : f));
      // An example is a hint to type over, never a value: filled in, it was run
      // as if somebody had meant it.
      vals = Object.fromEntries(fields.map(f => [f.name, f.source === 'example' ? '' : f.value]));
      src = Object.fromEntries(fields.map(f => [f.name, f.source === 'example' ? '' : f.source]));
      const first = fields.find(f => !vals[f.name] && f.required) ?? fields[0];
      if (first) setTimeout(() => (document.getElementById('vf-' + first.name) as HTMLInputElement | null)?.focus(), 30);
    });
  });

  async function suggest(f: Field, typed: string) {
    open = f.name; at = 0;
    opts = await B.Suggest(S.form, f.name, typed, { selected: selectedNames(), mode: S.mode });
  }
  function choose(f: Field, s: Suggestion) { vals[f.name] = s.value; src[f.name] = 'you picked'; open = ''; moved = false; }
  async function go() {
    // A refusal that is not about a missing field has no list of them; it
    // was read as one and the form threw, so the reason never showed.
    refused = '';
    const verb = S.form, r = await B.Do(verb, vals);
    if (!r.ok) { missing = r.missing ?? []; refused = r.said; return; }
    S.playing = await B.Playing();
    if (worthShowing(r.value, r.said)) { got = { value: r.value, said: r.said }; return; }
    S.form = '';
    did(verb, r);
  }
  async function copy() {
    await navigator.clipboard.writeText(typeof got?.value === 'string' ? got.value : JSON.stringify(got?.value, null, 2));
    toast('Copied the whole answer');
  }
  const away = (e: KeyboardEvent) => { if (e.key === 'Escape' && S.form && !e.defaultPrevented) S.form = ''; };
  // A file is chosen with the system's own dialog, to write or to read.
  const WRITES: Record<string, [string, string]> = { 'capture.file': ['meshbench-capture.pcapng', '*.pcapng'], 'events.dump': ['meshbench-events.ndjson', '*.ndjson'], 'experiment.export': ['meshbench-experiment.json', '*.json'] };
  // Some files are ones the library holds, picked from its own list.
  const LISTED = ['firmware.delete', 'firmware.source.fetch', 'node.card'];
  const pathOf = (p: string) => (p === 'path' || p === 'file') && !LISTED.includes(S.form);
  const choosePath = (_: string) => (WRITES[S.form] ? pickSave('Save as', ...WRITES[S.form]) : pickOpen('Choose a file', '*'));
  const human = (n: string) => n.replace(/_/g, ' ').replace(/\bms\b/, '(ms)').replace(/\bdb\b/, '(dB)').replace(/\bkm\b/, '(km)').replace(/^./, c => c.toUpperCase());
  const badge: Record<string, string> = { 'your selection': 'from your selection', example: 'example, change it', current: 'current value', remembered: 'remembered', 'you picked': '' };
  let shown = $derived(showAll ? fields : fields.filter(f => f.required || f.primary || vals[f.name]));
  let hidden = $derived(fields.length - shown.length);
  let preview = $derived(S.form + Object.entries(vals).filter(([, v]) => v).map(([k, v]) => ` ${k}=${/\s/.test(v) ? JSON.stringify(v) : v}`).join(''));
</script>

<svelte:window onkeydown={away} />
{#if S.form && verb}
  <div class="scrim" role="presentation" onclick={() => (S.form = '')}></div>
  <div class="form" class:wide={!!got} role="dialog" aria-modal="true" aria-label={verb.title}>
    <header>
      <h3>{verb.title}</h3>
      <p>{verb.what.replace(/^./, c => c.toUpperCase())}.</p>
      {#if home}<p class="where">Lives in {home.m.name} › {home.it.name} <button type="button" class="lnk" onclick={() => { const { m, it } = home!; S.form = ''; goTo(m.id, it.id); }}>Show me where</button></p>{/if}
    </header>
    <div class="body">
      {#if got}<Answer {...got} />{:else}
      {#if !fields.length}<p class="dim">Nothing to fill in. Press Run.</p>{/if}
      {#each shown as f (f.name)}
        <div class="f" class:bad={missing.includes(f.name)}>
          <label for="vf-{f.name}">{human(f.name)}{#if f.required}<span class="req" title="Required"> *</span>{/if}
            {#if src[f.name] && badge[src[f.name]]}<span class="src" class:ex={src[f.name] === 'example'}>{badge[src[f.name]]}</span>{/if}</label>
          {#if f.type === 'bool'}
            <div class="seg">{#each [['true', 'Yes'], ['false', 'No'], ['', 'Leave']] as [v, l]}<button type="button" aria-pressed={vals[f.name] === v} onclick={() => { vals[f.name] = v; src[f.name] = 'you picked'; }}>{l}</button>{/each}</div>
          {:else}
            <div class="inp">
              <input id="vf-{f.name}" value={vals[f.name] ?? ''} autocomplete="off" inputmode={f.type === 'number' ? 'decimal' : 'text'}
                placeholder={f.source === 'example' && f.value ? 'e.g. ' + f.value : f.options?.[0] ? 'e.g. ' + f.options[0].label : ''}
                onfocus={e => suggest(f, '')}
                oninput={e => { moved = false; vals[f.name] = (e.currentTarget as HTMLInputElement).value; src[f.name] = 'you picked'; suggest(f, vals[f.name]); }}
                onblur={() => setTimeout(() => { if (open === f.name) open = ''; }, 150)}
                onkeydown={e => { if ((e.key === 'ArrowDown' || e.key === 'ArrowUp') && open === f.name && opts.length) { at = moved ? (at + (e.key === 'ArrowDown' ? 1 : opts.length - 1)) % opts.length : 0; moved = true; e.preventDefault(); } if (e.key === 'Enter') { e.preventDefault(); if (moved && open === f.name && opts[at]) choose(f, opts[at]); else { open = ''; go(); } } if (e.key === 'Escape' && open && opts.length) { open = ''; e.stopPropagation(); } }} />
              {#if pathOf(f.name)}<button type="button" class="btn choose" onclick={async () => { const p = await choosePath(f.name); if (p) { vals[f.name] = p; src[f.name] = 'you picked'; } }}>Choose…</button>{/if}
              {#if open === f.name && opts.length}
                <div class="opts">{#each opts as o, i}<button type="button" class:at={moved && at === i} onmousedown={e => { e.preventDefault(); choose(f, o); }}><span>{o.label}</span>{#if o.why}<small>{o.why}</small>{/if}</button>{/each}</div>
              {/if}
            </div>
          {/if}
          <p class="help">{f.what}</p>
        </div>
      {/each}
      {#if hidden > 0}<button type="button" class="lnk more" onclick={() => (showAll = true)}>{hidden} more optional {hidden === 1 ? 'setting' : 'settings'}</button>{/if}
      {/if}
    </div>
    {#if refused}<p class="refused" role="alert">{refused}</p>{/if}
    <footer>
      <code class="prev" title="What this sends">{preview}</code>
      <div class="btns">
        {#if got}
          <button type="button" class="btn ghost" onclick={copy}>Copy</button>
          {#if fields.length}<button type="button" class="btn ghost" onclick={() => (got = null)}>Change…</button>{/if}
          <button type="button" class="btn ghost" onclick={go}>Run again</button>
          <button type="button" class="btn pri" onclick={() => (S.form = '')}>Close</button>
        {:else}
          <button type="button" class="btn ghost" onclick={() => (S.form = '')}>Cancel</button>
          <button type="button" class="btn pri" onclick={go}>Run</button>
        {/if}
      </div>
    </footer>
  </div>
{/if}

<style>
  .scrim{position:fixed;inset:0;z-index:40;background:rgba(5,4,10,.55)}
  .form{position:fixed;z-index:41;top:8vh;left:50%;transform:translateX(-50%);width:min(620px,calc(100% - 32px));max-height:84vh;display:flex;flex-direction:column;background:var(--s1);border:1px solid var(--line2);border-radius:min(14px,var(--round));box-shadow:0 30px 80px rgba(0,0,0,.6)}
  .form.wide{width:min(980px,calc(100% - 32px))}
  .btns{display:flex;gap:6px;flex:none}
  header{padding:18px 20px 10px;border-bottom:1px solid var(--line)}
  header h3{font-size:20px;margin-bottom:4px}
  header p{margin:0;color:var(--dim);font-size:min(13.5px,var(--ctl))}
  .where{margin-top:6px!important;font-size:12.5px!important;color:var(--faint)!important}
  .body{padding:12px 20px;overflow:auto;display:flex;flex-direction:column;gap:14px}
  .f label{display:flex;align-items:center;gap:6px;font-weight:600;font-size:min(13.5px,var(--ctl));margin-bottom:4px}
  .req{color:var(--sig)}
  .src{font-weight:400;font-size:11.5px;border:1px solid var(--line);border-radius:min(999px,var(--round));padding:0 8px;color:var(--crest)}
  .src.ex{color:var(--warn);border-color:#5a4a10}
  .inp{position:relative;display:flex;gap:6px}.choose{flex:none}
  .inp input{width:100%;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:9px 11px;font-size:min(15px,var(--ctl));min-height:min(40px,var(--row))}
  .inp input:focus{border-color:var(--crest);outline:none}
  .bad .inp input{border-color:var(--fail)}
  .help{margin:4px 0 0;color:var(--faint);font-size:12px;line-height:1.45}
  .opts{position:absolute;z-index:3;top:44px;left:0;right:0;max-height:240px;overflow:auto;background:var(--s2);border:1px solid var(--line2);border-radius:min(10px,var(--round));padding:4px;box-shadow:0 14px 40px rgba(0,0,0,.5)}
  .opts button{display:flex;justify-content:space-between;gap:10px;width:100%;border:0;background:none;text-align:left;padding:7px 10px;border-radius:min(7px,var(--round))}
  .opts button:hover,.opts button.at{background:var(--s3)}
  .opts small{color:var(--faint)}
  footer{display:flex;align-items:center;gap:10px;padding:12px 20px;border-top:1px solid var(--line)}
  .prev{flex:1;color:var(--dim);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;font-size:inherit}
  .more{align-self:flex-start}
  .refused{margin:0 20px 8px;color:var(--bad, var(--fail));font-size:12.5px}
</style>
