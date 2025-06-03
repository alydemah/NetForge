<script setup lang="ts">
import type { RouteEntry } from '@netforge/shared-types'

defineProps<{
  routes: RouteEntry[]
}>()
</script>

<template>
  <div class="overflow-x-auto">
    <table class="w-full text-sm">
      <thead>
        <tr class="border-b border-surface-800 text-left text-xs text-surface-300">
          <th class="pb-3 font-medium">Destination</th>
          <th class="pb-3 font-medium">Gateway</th>
          <th class="pb-3 font-medium">Interface</th>
          <th class="pb-3 font-medium">Flags</th>
          <th class="pb-3 font-medium">Type</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-surface-800">
        <tr v-for="(route, idx) in routes" :key="idx" class="text-surface-100">
          <td class="py-3 font-mono text-xs text-white">{{ route.destination }}</td>
          <td class="py-3 font-mono text-xs">{{ route.gateway || '—' }}</td>
          <td class="py-3">{{ route.interface }}</td>
          <td class="py-3 font-mono text-xs">{{ route.flags }}</td>
          <td class="py-3 text-xs capitalize">{{ route.type }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
