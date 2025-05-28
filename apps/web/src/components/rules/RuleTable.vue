<script setup lang="ts">
import type { FirewallRule } from '@netforge/shared-types'

defineProps<{
  rules: FirewallRule[]
}>()

function actionColor(action: string): string {
  switch (action) {
    case 'pass': return 'bg-emerald-400/20 text-emerald-400'
    case 'block': return 'bg-red-400/20 text-red-400'
    case 'reject': return 'bg-orange-400/20 text-orange-400'
    default: return 'bg-surface-700 text-surface-300'
  }
}
</script>

<template>
  <div class="overflow-x-auto">
    <table class="w-full text-sm">
      <thead>
        <tr class="border-b border-surface-800 text-left text-xs text-surface-300">
          <th class="pb-3 font-medium">#</th>
          <th class="pb-3 font-medium">Action</th>
          <th class="pb-3 font-medium">Interface</th>
          <th class="pb-3 font-medium">Direction</th>
          <th class="pb-3 font-medium">Protocol</th>
          <th class="pb-3 font-medium">Source</th>
          <th class="pb-3 font-medium">Destination</th>
          <th class="pb-3 font-medium">Port</th>
          <th class="pb-3 font-medium">Description</th>
          <th class="pb-3 font-medium">Status</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-surface-800">
        <tr v-for="rule in rules" :key="rule.uuid" class="text-surface-100">
          <td class="py-3 text-xs text-surface-300">{{ rule.sequence }}</td>
          <td class="py-3">
            <span :class="['inline-flex rounded-full px-2 py-0.5 text-xs font-medium', actionColor(rule.action)]">
              {{ rule.action }}
            </span>
          </td>
          <td class="py-3">{{ rule.interface }}</td>
          <td class="py-3 text-xs capitalize">{{ rule.direction }}</td>
          <td class="py-3 font-mono text-xs">{{ rule.protocol || 'any' }}</td>
          <td class="py-3 font-mono text-xs max-w-[150px] truncate">{{ rule.source || 'any' }}</td>
          <td class="py-3 font-mono text-xs max-w-[150px] truncate">{{ rule.destination || 'any' }}</td>
          <td class="py-3 font-mono text-xs">{{ rule.dst_port || '*' }}</td>
          <td class="py-3 text-xs max-w-[200px] truncate">{{ rule.description || '—' }}</td>
          <td class="py-3">
            <span
              :class="[
                'inline-block h-2 w-2 rounded-full',
                rule.enabled ? 'bg-emerald-400' : 'bg-surface-300',
              ]"
            />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
