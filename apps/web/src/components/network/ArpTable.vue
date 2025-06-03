<script setup lang="ts">
import type { ARPEntry } from '@netforge/shared-types'

defineProps<{
  entries: ARPEntry[]
}>()
</script>

<template>
  <div class="overflow-x-auto">
    <table class="w-full text-sm">
      <thead>
        <tr class="border-b border-surface-800 text-left text-xs text-surface-300">
          <th class="pb-3 font-medium">IP Address</th>
          <th class="pb-3 font-medium">MAC Address</th>
          <th class="pb-3 font-medium">Interface</th>
          <th class="pb-3 font-medium">Hostname</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-surface-800">
        <tr v-for="entry in entries" :key="entry.ip" class="text-surface-100">
          <td class="py-3 font-mono text-xs text-white">{{ entry.ip }}</td>
          <td class="py-3 font-mono text-xs">{{ entry.mac }}</td>
          <td class="py-3">{{ entry.interface }}</td>
          <td class="py-3">{{ entry.hostname || '—' }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
