<script setup lang="ts">
import type { TopologyNode } from '@netforge/shared-types'
import StatusBadge from '@/components/common/StatusBadge.vue'

defineProps<{
  node: TopologyNode
}>()

const emit = defineEmits<{
  close: []
}>()

function formatValue(value: unknown): string {
  if (value === null || value === undefined) return '—'
  if (typeof value === 'boolean') return value ? 'Yes' : 'No'
  return String(value)
}
</script>

<template>
  <div class="card overflow-y-auto">
    <div class="flex items-start justify-between">
      <div>
        <div class="flex items-center gap-2">
          <span
            :class="[
              'inline-block h-3 w-3 rounded-full',
              node.type === 'firewall' ? 'bg-red-400' :
              node.type === 'interface' ? 'bg-blue-400' :
              node.type === 'vlan' ? 'bg-purple-400' :
              node.type === 'device' ? 'bg-green-400' :
              node.type === 'gateway' ? 'bg-gray-400' :
              node.type === 'vpn' ? 'bg-teal-400' : 'bg-gray-400'
            ]"
          />
          <span class="text-xs font-medium uppercase text-surface-300">{{ node.type }}</span>
        </div>
        <h3 class="mt-1 font-medium text-white">{{ node.label }}</h3>
      </div>
      <button class="text-surface-300 hover:text-white" @click="emit('close')">
        <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <line x1="18" y1="6" x2="6" y2="18" />
          <line x1="6" y1="6" x2="18" y2="18" />
        </svg>
      </button>
    </div>

    <div class="mt-4 space-y-3">
      <div v-if="(node.data as Record<string, unknown>).status" class="flex items-center gap-2">
        <span class="text-sm text-surface-300">Status</span>
        <StatusBadge :status="String((node.data as Record<string, unknown>).status)" />
      </div>

      <div class="space-y-2">
        <div
          v-for="(value, key) in (node.data as Record<string, unknown>)"
          :key="String(key)"
          class="flex justify-between text-sm"
        >
          <span class="text-surface-300 capitalize">{{ String(key).replace(/_/g, ' ') }}</span>
          <span class="text-surface-100 text-right max-w-[60%] truncate">{{ formatValue(value) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
