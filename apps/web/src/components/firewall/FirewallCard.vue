<script setup lang="ts">
import type { Firewall } from '@netforge/shared-types'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { useFirewallStore } from '@/stores/firewalls'

const props = defineProps<{
  firewall: Firewall
}>()

const firewallStore = useFirewallStore()

const isActive = props.firewall.id === firewallStore.activeFirewallId

function formatDate(date: string | null): string {
  if (!date) return 'Never'
  return new Date(date).toLocaleString()
}
</script>

<template>
  <div
    :class="[
      'card cursor-pointer transition-all hover:border-primary-600/50',
      isActive && 'border-primary-600/50 ring-1 ring-primary-600/20',
    ]"
    @click="firewallStore.setActive(firewall.id)"
  >
    <div class="flex items-start justify-between">
      <div>
        <h3 class="font-medium text-white">{{ firewall.name }}</h3>
        <p class="mt-0.5 text-xs text-surface-300">{{ firewall.api_url }}</p>
      </div>
      <StatusBadge :status="firewall.status" />
    </div>

    <div class="mt-4 flex items-center justify-between text-xs text-surface-300">
      <span>Last sync: {{ formatDate(firewall.last_sync_at) }}</span>
      <span class="capitalize">{{ firewall.firewall_type }}</span>
    </div>

    <div v-if="firewall.last_error" class="mt-2 rounded bg-red-900/20 px-2 py-1 text-xs text-red-400">
      {{ firewall.last_error }}
    </div>

    <div class="mt-3 flex gap-2">
      <RouterLink
        :to="`/topology/${firewall.id}`"
        class="btn-secondary text-xs"
        @click.stop
      >
        Topology
      </RouterLink>
      <RouterLink
        :to="`/rules/${firewall.id}`"
        class="btn-secondary text-xs"
        @click.stop
      >
        Rules
      </RouterLink>
    </div>
  </div>
</template>
