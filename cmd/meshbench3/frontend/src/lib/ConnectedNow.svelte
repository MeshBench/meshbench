<script lang="ts">
  // Everything on the other end of a node now, on the map and on the
  // Breadboard alike: apps, ports, phones and networks, with the way to end
  // each. The rows are the session's connect.list.
  import { B, BB } from './api';
  import { S, toast } from './store.svelte';
  import { F, fieldOpen } from './files.svelte';
  import { MB } from './bench.svelte';
  import Act from './Act.svelte';
  import Fix from './Fix.svelte';

  type Row = { node: string; over: string; attached: boolean; at: string; end?: string; bench: boolean };
  const OVER: Record<string, [string, string]> = {
    tcp: ['TCP', 'An app on this computer or your network, at this address.'], serial: ['Serial', 'A serial port on this computer.'],
    usb: ['USB', 'Your computer sees it as a board on a cable.'], phone: ['Phone', 'Shown to phones by this computer\'s own Bluetooth.'],
    bluetooth: ['Bluetooth', 'MeshBench is paired with the board, as a phone would be.'], wifi: ['Wi-Fi', 'The board has joined the bench\'s network.'],
    meshbench: ['MeshBench', 'Its messages and contacts are open here.'],
  };
  let rows = $state<Row[]>([]), asked = $state(false);
  async function from(api: typeof B, bench: boolean) {
    const r = await api.Do('connect.list', {});
    return r.ok ? ((r.value as any).connections as Row[]).map(c => ({ ...c, bench })) : [];
  }
  async function read() {
    const [a, b] = await Promise.all([fieldOpen() ? from(B, false) : [], F.board ? from(BB as unknown as typeof B, true) : []]);
    rows = [...a, ...b]; asked = true;
  }
  $effect(() => { read(); const t = setInterval(read, 2000); return () => clearInterval(t); });
  async function end(r: Row) { toast((await (r.bench ? BB : B).Do(r.end!, { node: r.node })).said); await read(); }
  const says = (r: Row) => (r.attached ? 'Connected' : 'Waiting');
  // Picking a row shows the node, on whichever bench it is.
  function show(r: Row) {
    S.lens = r.bench ? 'bench' : 'map';
    if (r.bench) MB.sel = MB.nodes.findIndex(n => n.name === r.node);
    else void B.Do('nodes.select', { node: r.node });
  }
</script>

{#if rows.length}
  <table aria-label="Connected now">
    <thead><tr><th>Node</th><th>Over</th><th>At</th><th></th></tr></thead>
    <tbody>
      {#each rows as r (`${r.bench} ${r.node} ${r.over} ${r.at}`)}
        <tr>
          <td><button type="button" class="nm" title="Show it on the {r.bench ? 'Breadboard' : 'map'}" onclick={() => show(r)}><i class:on={r.attached} title={says(r)}></i>{r.node}</button></td>
          <td title={OVER[r.over]?.[1]}>{OVER[r.over]?.[0] ?? r.over}{#if !r.attached}<small>waiting</small>{/if}</td>
          <td class="at" title={r.at}>{r.at || '-'}</td>
          <td>{#if r.end}<Act icon="close" word="End" tip={r.attached ? `Ends this connection to ${r.node}.` : `Stops waiting for something to connect to ${r.node}.`} verb={r.end} onclick={() => end(r)} />{/if}</td>
        </tr>
      {/each}
    </tbody>
  </table>
{:else if asked}<Fix status="Nothing is connected" why="A running node's Connect group opens it to an app, a serial or USB port, or a phone. Whatever is connected is listed here." />{/if}

<style>
  table{width:100%;border-collapse:collapse;font-size:12.5px}
  th{text-align:left;font-weight:400;color:var(--dim);border-bottom:1px solid var(--line);padding:3px 4px}
  td{padding:3px 4px;border-bottom:1px solid var(--line);vertical-align:middle}
  td:last-child{text-align:right;width:1%}small{display:block;color:var(--faint)}
  .nm{border:0;background:none;padding:0;color:inherit;font:inherit;text-align:left;display:flex;align-items:center;gap:6px}.nm:hover{color:var(--crest)}
  .at{font:12px var(--mono);max-width:110px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
  i{width:8px;height:8px;border-radius:50%;border:1.5px solid var(--faint);flex:none}i.on{background:var(--pass);border-color:var(--pass)}
</style>
