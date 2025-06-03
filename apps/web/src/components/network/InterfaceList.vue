<script setup lang="ts">
import type { InterfaceInfo } from '@netforge/shared-types'
import StatusBadge from '@/components/common/StatusBadge.vue'

defineProps<{
  interfaces: InterfaceInfo[]
}>()
</script>

<template>
  <div class="overflow-x-auto">
    <table class="w-full text-sm">
      <thead>
        <tr class="border-b border-surface-800 text-left text-xs text-surface-300">
          <th class="pb-3 font-medium">Name</th>
          <th class="pb-3 font-medium">Device</th>
          <th class="pb-3 font-medium">IPv4</th>
          <th class="pb-3 font-medium">Status</th>
          <th class="pb-3 font-medium">MAC</th>
          <th class="pb-3 font-medium">MTU</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-surface-800">
        <tr v-for="iface in interfaces" :key="iface.device" class="text-surface-100">
          <td class="py-3 font-medium text-white">{{ iface.name }}</td>
          <td class="py-3 font-mono text-xs">{{ iface.device }}</td>
          <td class="py-3 font-mono text-xs">{{ iface.ipv4 || '—' }}</td>
          <td class="py-3"><StatusBadge :status="iface.status" /></td>
          <td class="py-3 font-mono text-xs">{{ iface.mac_address || '—' }}</td>
          <td class="py-3">{{ iface.mtu || '—' }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
