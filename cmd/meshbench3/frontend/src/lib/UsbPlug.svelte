<script lang="ts">
  // A node served as a USB device: whether this computer has it plugged in,
  // the button that plugs it in, and the command behind the button, written
  // out so it can be run by hand. Every fact is the session's usb.state.
  import { toast } from './store.svelte';

  let { node, api }: { node: string; api: { Do: (verb: string, p: Record<string, string>) => Promise<{ ok: boolean; said: string; value: unknown }> } } = $props();
  type St = { served: boolean; busid?: string; server?: string; attached?: boolean; plugging?: boolean; failed?: string; command?: string; cannot?: string };
  let st = $state<St>({ served: false });

  async function read() { const r = await api.Do('usb.state', { node }); if (r.ok) st = r.value as St; }
  $effect(() => { node; read(); const t = setInterval(read, 2000); return () => clearInterval(t); });
  async function plug() { const r = await api.Do('usb.plug', { node }); toast(r.said); await read(); }
  async function instead() { await api.Do('bench.drop', { node }); toast((await api.Do('bench.serve', { node, kind: 'serial' })).said); await read(); }
  async function unplug() { toast((await api.Do('bench.drop', { node })).said); await read(); }
</script>

{#if st.served}
  <div class="usb">
    <p><i class:on={st.attached}></i><b>{st.attached ? 'Plugged in' : st.plugging ? 'Plugging in…' : 'Ready to plug in'}</b>
      <span>{st.attached ? `This computer sees ${node} as a USB serial device. Open it from a browser's Web Serial, a flasher or a MeshCore app.` : `Served as USB device ${st.busid} on ${st.server}.`}</span></p>
    {#if st.failed}<p class="err">Not plugged in: {st.failed}</p>{/if}
    {#if st.cannot && !st.attached}<p class="err">{st.cannot}.</p>
      <div class="row"><button type="button" class="btn pri" onclick={instead}>Use a serial port instead</button><span class="dim">The same node, on a port a terminal, a flasher script or a MeshCore app can open.</span></div>
    {:else if !st.attached}
      <div class="row"><button type="button" class="btn pri" disabled={st.plugging} onclick={plug}>Plug it in</button><span class="dim">The system asks for an administrator's password, as attaching any USB device does.</span></div>
      {#if st.command}<details><summary>Run it yourself</summary><code>{st.command}</code></details>{/if}
    {/if}
    <button type="button" class="btn" onclick={unplug}>{st.attached ? 'Unplug' : 'Stop serving'}</button>
  </div>
{/if}

<style>
  .usb{display:flex;flex-direction:column;gap:8px;border:1px solid var(--line);border-radius:10px;padding:10px 12px;font-size:13px}
  .usb p{margin:0;display:flex;flex-direction:column;gap:2px}
  .usb p b{display:flex;align-items:center;gap:6px}
  i{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--faint);margin-right:6px}
  i.on{background:#2EBD6B}
  .usb span,.dim{color:var(--dim)}
  .row{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
  .err{color:#FF5C6C}
  code{display:block;font:11.5px var(--mono);overflow-wrap:anywhere;background:var(--sunk);padding:6px 8px;border-radius:6px;margin-top:4px}
  summary{cursor:pointer;color:var(--dim)}
  .btn{align-self:flex-start}
</style>
