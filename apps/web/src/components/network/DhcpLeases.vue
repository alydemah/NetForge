<script setup lang="ts">
import type { DHCPLease } from '@netforge/shared-types'

defineProps<{
  leases: DHCPLease[]
}>()
</script>

<template>
  <div class="overflow-x-auto">
    <table class="w-full text-sm">
      <thead>
        <tr class="border-b border-surface-800 text-left text-xs text-surface-300">
          <th class="pb-3 font-medium">IP Address</th>
          <th class="pb-3 font-medium">Hostname</th>
          <th class="pb-3 font-medium">MAC Address</th>
          <th class="pb-3 font-medium">Status</th>
          <th class="pb-3 font-medium">Type</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-surface-800">
        <tr v-for="lease in leases" :key="lease.mac" class="text-surface-100">
          <td class="py-3 font-mono text-xs text-white">{{ lease.ip }}</td>
          <td class="py-3">{{ lease.hostname || '—' }}</td>
          <td class="py-3 font-mono text-xs">{{ lease.mac }}</td>
          <td class="py-3">
            <span
              :class="[
                'inline-flex rounded-full px-2 py-0.5 text-xs',
                lease.status === 'active'
                  ? 'bg-emerald-400/20 text-emerald-400'
                  : 'bg-surface-700 text-surface-300',
              ]"
            >
              {{ lease.status }}
            </span>
          </td>
          <td class="py-3 text-xs capitalize">{{ lease.type }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
