<script setup lang="ts">
import { computed } from 'vue'
import type { InterfaceMetrics } from '@netforge/shared-types'

const props = defineProps<{
  metrics: InterfaceMetrics[]
}>()

function formatBps(bytes: number): string {
  const bits = bytes * 8
  if (bits >= 1e9) return `${(bits / 1e9).toFixed(1)} Gbps`
  if (bits >= 1e6) return `${(bits / 1e6).toFixed(1)} Mbps`
  if (bits >= 1e3) return `${(bits / 1e3).toFixed(1)} Kbps`
  return `${bits} bps`
}

const sortedMetrics = computed(() =>
  [...props.metrics].sort((a, b) => (b.bytes_in + b.bytes_out) - (a.bytes_in + a.bytes_out))
)
</script>

<template>
  <div v-if="metrics.length" class="space-y-2">
    <h4 class="text-xs font-medium text-surface-300 uppercase">Interface Traffic</h4>
    <div v-for="m in sortedMetrics" :key="m.interface_name" class="rounded bg-surface-800 px-3 py-2">
      <div class="flex items-center justify-between">
        <span class="text-xs font-medium text-surface-100">{{ m.interface_name }}</span>
      </div>
      <div class="mt-1 flex gap-4 text-xs text-surface-300">
        <span>
          <span class="text-emerald-400">&#x2191;</span> {{ formatBps(m.bytes_in) }}
        </span>
        <span>
          <span class="text-blue-400">&#x2193;</span> {{ formatBps(m.bytes_out) }}
        </span>
      </div>
    </div>
  </div>
</template>
