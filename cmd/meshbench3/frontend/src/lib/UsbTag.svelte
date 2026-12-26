<script lang="ts">
  // The cable from a node to this computer, drawn on the bench: the serial
  // port the system gave it, which is what an editor or a flasher asks for.
  let { x, y, port }: { x: number; y: number; port: string } = $props();
  const w = $derived(port.length * 6.4 + 34);
</script>

<g pointer-events="none">
  <rect x={x - w / 2} y={y - 9} width={w} height="18" rx="9" fill="#12261b" stroke="#2EBD6B" />
  <path d="M{x - w / 2 + 9} {y - 3}h7v6h-7zM{x - w / 2 + 16} {y - 1.8}h4M{x - w / 2 + 16} {y + 1.8}h4" fill="none" stroke="#2EBD6B" stroke-width="1.3" />
  <text x={x - w / 2 + 25} y={y + 3.6} font-size="10.5" font-family="var(--mono)" fill="#BDF5D3">{port}</text>
</g>
