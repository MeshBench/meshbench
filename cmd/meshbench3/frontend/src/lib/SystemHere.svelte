<script lang="ts">
  // Settings that belong to System, which is a whole screen of them: what
  // they are now, in a line each, and the way in.
  import { B } from './api';
  import { F } from './files.svelte';
  import { ACCENTS, L, THEMES } from './look.svelte';
  import { docking } from './docks.svelte';

  let { section, what }: { section: 'sim' | 'firmware' | 'machine' | 'resources' | 'map' | 'ui'; what: 'physics' | 'library' | 'machine' | 'look' } = $props();
  let lines = $state<[string, string][]>([]);
  const NAME: Record<string, string> = { sim: 'Simulation', boot: 'Boot settings', firmware: 'Firmware', machine: 'This computer', resources: 'Resources', map: 'Map and ground', ui: 'Interface' };
  const get = async (v: string, p: Record<string, any> = {}) => ((await B.Ask(v, p)).value as any) ?? {};
  async function read() {
    if (what === 'physics') {
      const [m, l, s, g] = await Promise.all([get('rf.mode'), get('rf.excess_loss'), get('sim.seed'), get('gpu.state')]);
      lines = [['Reception physics', m.mode === 'waveform' ? 'Full chain' : 'Fast'], ['Excess loss', `${l.db ?? 0} dB`], ['Seed', String(s.seed ?? '')], ['GPU', g.enabled ? (g.device || 'on') : 'off']];
    } else if (what === 'library') {
      const r = await get('firmware.library');
      const b = (r.builds ?? []) as { on_disk: boolean }[];
      lines = [['Builds on this computer', String(b.filter(x => x.on_disk).length)], ['Published, not downloaded', String(b.filter(x => !x.on_disk).length)]];
    } else if (what === 'look') {
      lines = [['Theme', THEMES.find(t => t[0] === L.theme)?.[1] ?? ''], ['Accent colour', ACCENTS.find(a => a[0] === L.accent)?.[1] ?? ''], ['Dock panels anywhere', docking() ? 'On' : 'Off']];
    } else {
      const [u, c] = await Promise.all([get('update.status'), get('setup.check')]);
      lines = [['Updates', u.available ? `${u.latest} is out` : u.checked ? 'up to date' : 'not checked'], ['Setup', c.ready === false ? 'something is missing' : 'ready']];
    }
  }
  $effect(() => { read(); });
</script>

<dl class="kv">{#each lines as [k, v]}<dt>{k}</dt><dd>{v}</dd>{/each}</dl>
<button type="button" class="btn pri" onclick={() => (F.system = section)}>Open Settings › {NAME[section]}</button>
<p class="note">System is a screen of its own for settings that belong to the whole session or this computer. Esc comes back here.</p>

<style>.kv{display:grid;grid-template-columns:max-content minmax(0,1fr);gap:4px 14px;margin:0 0 12px}.kv dt{color:var(--dim)}.kv dd{margin:0;text-align:right;overflow-wrap:anywhere}</style>
