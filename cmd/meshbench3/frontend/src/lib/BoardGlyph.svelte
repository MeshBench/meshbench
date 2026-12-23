<script lang="ts">
  // A small drawing of what a build runs on: a computer, or a board with the
  // screen its profile says it has.
  let { screen = '', host = false, size = 28 }: { screen?: string; host?: boolean; size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 28 28" aria-hidden="true">
  {#if host}<rect x="3" y="5" width="22" height="14" rx="2" fill="#1A1826" stroke="#C3B0FF" stroke-opacity=".7" /><path d="M10 23h8M14 19v4" stroke="#C3B0FF" stroke-opacity=".7" /><path d="M7 14l3-4 3 3 4-6 4 5" fill="none" stroke="#FF7A3D" stroke-width="1.5" stroke-linejoin="round" />
  {:else if screen === 'colour' || screen === 'tft'}<rect x="2" y="5" width="24" height="19" rx="3" fill="#1c1a24" stroke="#4a4370" /><rect x="5" y="8" width="18" height="10" rx="1" fill="#14324d" /><path d="M7 15l3-3 3 2 5-4" fill="none" stroke="#7fc4ff" /><circle cx="8" cy="21" r="1" fill="#2EBD6B" />
  {:else if screen}<rect x="2" y="7" width="24" height="14" rx="2" fill="#0f2a1e" stroke="#2c5a44" /><rect x="5" y="10" width="13" height="8" fill="#000" /><path d="M7 13h8M7 15.5h5" stroke="#BFE9FF" /><circle cx="22" cy="11" r="1.2" fill="#FF7A3D" />
  {:else}<rect x="3" y="7" width="22" height="15" rx="3" fill="#1d1f24" stroke="#4a4370" /><rect x="7" y="10" width="7" height="7" rx="1" fill="#0B0A12" stroke="#3a3d45" /><circle cx="19" cy="12" r="1.7" fill="#FF7A3D" /><circle cx="19" cy="17" r="1.7" fill="#2EBD6B" />{/if}
</svg>
