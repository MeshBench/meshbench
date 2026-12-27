<script lang="ts">
  // A node served as a USB device: whether this computer has it plugged in,
  // the button that plugs it in, and the command behind the button, written
  // out so it can be run by hand. Every fact is the session's usb.state.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { leaf } from './paths';
  import { DL, fetchFor } from './downloads.svelte';
  import { WINDOWS } from './system';
  import DownloadBar from './DownloadBar.svelte';

  // seen is what a browser's port list calls it: the device's own name, then
  // the port the system gave it.
  let { node, api, flash = false, seen = $bindable('') }: { node: string; flash?: boolean; seen?: string; api: { Do: (verb: string, p: Record<string, string>) => Promise<{ ok: boolean; said: string; value: unknown }> } } = $props();
  type St = { served: boolean; busid?: string; server?: string; attached?: boolean; plugging?: boolean; failed?: string; command?: string; cannot?: string; needs_driver?: boolean; asks?: boolean; port?: string; label?: string; waiting?: string; driver_page?: string; unplugged?: boolean };
  let st = $state<St>({ served: false });

  async function read() { const r = await api.Do('usb.state', { node }); if (r.ok) { st = r.value as St; seen = st.attached && st.port ? `MeshBench ${node} (${leaf(st.port)})` : ''; } }
  $effect(() => { node; read(); const t = setInterval(read, 2000); return () => clearInterval(t); });
  async function plug() { const r = await api.Do('usb.plug', { node }); toast(r.said); await read(); }
  // The driver Windows needs: downloaded here, then its own installer opens.
  const driver = { kind: 'driver', name: 'usbip-win2' }, dk = 'driver|usbip-win2|';
  const fetching = $derived(!!DL[dk] && !DL[dk].finished);
  async function getDriver() {
    const got = await fetchFor(B, 'resource.fetch', driver, dk);
    if (!got.ok) return toast(got.said);
    toast((await B.Ask('resource.install', { name: driver.name })).said);
  }
  async function instead() { await api.Do('bench.drop', { node }); toast((await api.Do('bench.serve', { node, kind: WINDOWS ? 'tcp' : 'serial' })).said); await read(); }
  async function unplug() { toast((await api.Do('bench.drop', { node })).said); await read(); }
</script>

{#if st.served}
  <div class="usb">
    <p><b><i class:on={st.attached}></i>{st.attached ? 'Plugged in' : st.plugging ? 'Plugging in…' : 'Ready to plug in'}</b>
      <span>{st.attached ? (st.port ? `This computer sees ${node} as ${st.label || st.port}. ${flash ? 'Upload to that port from your editor or a web flasher, or open it from a terminal or a MeshCore app.' : 'Open that port from a web flasher, a terminal or a MeshCore app.'}` : st.waiting ? '' : `This computer sees ${node} as a USB serial device.`) : `Served as USB device ${st.busid} on ${st.server}.`}</span></p>
    {#if flash && st.attached && st.port}<details><summary>For PlatformIO</summary><code>upload_port = {st.port}</code></details>{/if}
    {#if st.attached && !st.port && st.waiting}<p class="wait">{st.waiting}.</p>
      {#if st.driver_page}<div class="row"><a class="btn pri" href={st.driver_page} target="_blank" rel="noreferrer">Get CP2102 driver</a></div>{/if}{/if}
    {#if st.failed}<p class="err">Not plugged in: {st.failed}</p>{/if}
    {#if st.cannot && !st.attached}<p class="err">{st.cannot}.</p>
      {#if st.needs_driver}
        <div class="row"><button type="button" class="btn pri" disabled={fetching} onclick={getDriver}>{fetching ? 'Downloading…' : 'Get USB driver'}</button><span class="dim">Downloads a signed driver, usbip-win2 (26 MB), and opens its installer. Windows asks for permission first. At the end, choose not to restart and come back here.</span></div>
        <DownloadBar k={dk} retry={getDriver} />
      {/if}
      <div class="row"><button type="button" class="btn" class:pri={!st.needs_driver} onclick={instead}>{WINDOWS ? 'Use Wi-Fi instead' : 'Use a serial port instead'}</button><span class="dim">{WINDOWS ? 'The same node, at an address a MeshCore app can connect to. A web flasher needs the USB driver.' : 'The same node, on a port a terminal, a flasher script or a MeshCore app can open.'}</span></div>
    {:else if !st.attached}
      <div class="row"><button type="button" class="btn pri" disabled={st.plugging} onclick={plug}>Plug it in</button>{#if st.asks}<span class="dim">The system asks for an administrator's password, as attaching any USB device does.</span>{/if}</div>
      {#if st.command}<details><summary>Run it yourself</summary><code>{st.command}</code></details>{/if}
    {/if}
    <button type="button" class="btn" onclick={unplug}>{st.attached ? 'Unplug' : 'Stop serving'}</button>
  </div>
{:else if st.unplugged}
  <div class="usb"><p><b><i></i>Unplugged</b><span>The board is still powered up.</span></p>
    <div class="row"><button type="button" class="btn pri" onclick={plug}>Plug it in</button></div></div>
{/if}

<style>
  .usb{display:flex;flex-direction:column;gap:8px;border:1px solid var(--line);border-radius:min(10px,var(--round));padding:10px 12px;font-size:13px}
  .usb p{margin:0;display:flex;flex-direction:column;gap:2px}
  .usb p b{display:flex;align-items:center;gap:6px}
  i{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--faint)}
  i.on{background:var(--pass)}
  .usb span,.dim{color:var(--dim)}
  .row{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
  .err{color:var(--fail)}
  .wait{color:var(--warn)}
  a.btn{text-decoration:none}
  code{display:block;font:11.5px var(--mono);overflow-wrap:anywhere;background:var(--sunk);padding:6px 8px;border-radius:min(6px,var(--round));margin-top:4px}
  summary{cursor:pointer;color:var(--dim)}
  .btn{align-self:flex-start}
</style>
