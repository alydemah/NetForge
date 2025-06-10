<script setup lang="ts">
const nodeTypes = [
  { type: 'firewall', color: 'bg-red-400', label: 'Firewall' },
  { type: 'interface', color: 'bg-blue-400', label: 'Interface' },
  { type: 'vlan', color: 'bg-purple-400', label: 'VLAN' },
  { type: 'device', color: 'bg-green-400', label: 'Device' },
  { type: 'gateway', color: 'bg-gray-400', label: 'Gateway' },
  { type: 'vpn', color: 'bg-teal-400', label: 'VPN' },
]

const edgeTypes = [
  { type: 'physical', style: 'border-surface-300', label: 'Physical' },
  { type: 'vlan_trunk', style: 'border-purple-400', label: 'VLAN Trunk' },
  { type: 'tunnel', style: 'border-teal-400 border-dashed', label: 'Tunnel' },
]
</script>

<template>
  <div class="rounded-lg border border-surface-800 bg-surface-900 p-3">
    <h4 class="text-xs font-medium text-surface-300 uppercase mb-2">Legend</h4>
    <div class="space-y-1.5">
      <div v-for="nt in nodeTypes" :key="nt.type" class="flex items-center gap-2">
        <span :class="['h-2.5 w-2.5 rounded-full', nt.color]" />
        <span class="text-xs text-surface-300">{{ nt.label }}</span>
      </div>
    </div>
    <div class="mt-3 space-y-1.5">
      <div v-for="et in edgeTypes" :key="et.type" class="flex items-center gap-2">
        <span :class="['h-0 w-4 border-t-2', et.style]" />
        <span class="text-xs text-surface-300">{{ et.label }}</span>
      </div>
    </div>
  </div>
</template>
