<script lang="ts">
  // How a build for this machine is started when it is a program made for a
  // Linux board: its command line and the radio wiring it expects. Ticking
  // it starts from a preset; nothing is saved until Save.
  type Launch = { args: string; env: string; spidev: string; gpiochip: string; dio1: number; busy: number; nss: number; reset: number };
  type Preset = { name: string; launch: Launch };
  const TIP = "Run this as an unmodified program built for a Linux board with an SX1262 on spidev. MeshBench answers its radio and clock through virtual-sx1262's preload library. On Windows and macOS it runs in a small Linux virtual machine.";
  let { launch, presets, placeholders, onsave, term = 'Linux', label = 'Linux program', tip = TIP, base = null }: {
    launch: Launch | null; presets: Preset[]; placeholders: string[];
    onsave: (l: Launch | false) => void;
    term?: string; label?: string; tip?: string; base?: Launch | null;
  } = $props();

  let on = $state(false);
  let l = $state<Launch>({ args: '', env: '', spidev: '', gpiochip: '', dio1: 0, busy: 0, nss: 0, reset: 0 });
  $effect(() => {
    on = !!launch;
    if (launch) l = { ...launch };
  });
  const pins = ['dio1', 'busy', 'nss', 'reset'] as const;
  const pinName = { dio1: 'DIO1', busy: 'BUSY', nss: 'NSS', reset: 'RESET' };

  function toggle(e: Event) {
    on = (e.currentTarget as HTMLInputElement).checked;
    if (on && !launch) l = base ? { ...base } : presets.length ? { ...presets[0].launch } : l;
    if (!on && launch) onsave(false);
  }
  function usePreset(e: Event) {
    const p = presets.find(x => x.name === (e.currentTarget as HTMLSelectElement).value);
    if (p) l = { ...p.launch };
  }
</script>

<dt>{term}</dt>
<dd>
  <label class="sw" title={tip}>
    <input type="checkbox" checked={on} onchange={toggle} /> {label}
  </label>
  {#if on}
    <div class="lx">
      {#if presets.length}
        <label><span>Start from</span>
          <select onchange={usePreset}><option value="">Choose…</option>{#each presets as p}<option>{p.name}</option>{/each}</select>
        </label>
      {/if}
      <label><span>Arguments</span><textarea rows="3" bind:value={l.args} title={placeholders.join('\n')}></textarea></label>
      <label><span>Environment</span><textarea rows="2" bind:value={l.env} placeholder="KEY=value, one a line"></textarea></label>
      <label><span>SPI device</span><input bind:value={l.spidev} /></label>
      <label><span>GPIO chip</span><input bind:value={l.gpiochip} /></label>
      <div class="pins">
        {#each pins as k}<label><span>{pinName[k]}</span><input type="number" min="0" bind:value={l[k]} /></label>{/each}
      </div>
      <p class="hint">Names in braces are filled in per node: {placeholders.join('; ')}.</p>
      <div><button type="button" class="btn" onclick={() => onsave({ ...l })}>Save</button></div>
    </div>
  {/if}
</dd>

<style>
  .sw{display:flex;gap:6px;align-items:center}
  .lx{display:flex;flex-direction:column;gap:6px;margin-top:6px;container-type:inline-size}
  .lx label{display:grid;grid-template-columns:86px 1fr;gap:8px;align-items:center}
  @container (max-width:300px){.lx > label{grid-template-columns:1fr;gap:2px}}
  .lx span{color:var(--dim)}
  .pins{display:grid;grid-template-columns:repeat(auto-fit,minmax(104px,1fr));gap:6px}
  .pins label{grid-template-columns:48px 1fr}
  input,textarea,select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;color:var(--ink);font:inherit;font-size:13px;min-width:0}
  textarea{font-family:var(--mono);font-size:11.5px}
  .hint{margin:0;color:var(--dim);font-size:11.5px}
</style>
