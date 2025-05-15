<script setup lang="ts">
import { onMounted, computed } from 'vue'
import { useFirewallStore } from '@/stores/firewalls'
import { useMetricsStore } from '@/stores/metrics'
import StatusBadge from '@/components/common/StatusBadge.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import FirewallCard from '@/components/firewall/FirewallCard.vue'

const firewallStore = useFirewallStore()
const metricsStore = useMetricsStore()

const hasFirewalls = computed(() => firewallStore.firewalls.length > 0)

onMounted(async () => {
  await firewallStore.fetchFirewalls()
  if (firewallStore.activeFirewallId) {
    await metricsStore.fetchMetrics(firewallStore.activeFirewallId)
  }
})
</script>

<template>
  <div class="space-y-6">
    <LoadingSpinner v-if="firewallStore.loading" size="lg" />

    <EmptyState
      v-else-if="!hasFirewalls"
      title="No firewalls configured"
      description="Add your first OPNsense firewall to get started."
    >
      <RouterLink to="/settings" class="btn-primary">
        Add Firewall
      </RouterLink>
    </EmptyState>

    <template v-else>
      <!-- System Overview -->
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="card">
          <div class="text-sm text-surface-300">Firewalls</div>
          <div class="mt-1 text-2xl font-bold text-white">{{ firewallStore.firewalls.length }}</div>
          <div class="mt-1 text-xs text-surface-300">
            {{ firewallStore.firewalls.filter(f => f.status === 'online').length }} online
          </div>
        </div>

        <div class="card">
          <div class="text-sm text-surface-300">CPU Usage</div>
          <div class="mt-1 text-2xl font-bold text-white">
            {{ metricsStore.systemMetrics?.cpu.toFixed(1) ?? '—' }}%
          </div>
          <div class="mt-1 h-1.5 rounded-full bg-surface-800">
            <div
              class="h-1.5 rounded-full bg-primary-500 transition-all"
              :style="{ width: `${metricsStore.systemMetrics?.cpu ?? 0}%` }"
            />
          </div>
        </div>

        <div class="card">
          <div class="text-sm text-surface-300">Memory</div>
          <div class="mt-1 text-2xl font-bold text-white">
            {{ metricsStore.systemMetrics?.memory.toFixed(1) ?? '—' }}%
          </div>
          <div class="mt-1 h-1.5 rounded-full bg-surface-800">
            <div
              class="h-1.5 rounded-full bg-emerald-500 transition-all"
              :style="{ width: `${metricsStore.systemMetrics?.memory ?? 0}%` }"
            />
          </div>
        </div>

        <div class="card">
          <div class="text-sm text-surface-300">Version</div>
          <div class="mt-1 text-2xl font-bold text-white">
            {{ metricsStore.systemMetrics?.version ?? '—' }}
          </div>
        </div>
      </div>

      <!-- Firewalls Grid -->
      <div>
        <h2 class="mb-4 text-lg font-semibold text-white">Firewalls</h2>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <FirewallCard
            v-for="fw in firewallStore.firewalls"
            :key="fw.id"
            :firewall="fw"
          />
        </div>
      </div>

      <!-- Gateways -->
      <div v-if="metricsStore.gatewayMetrics.length">
        <h2 class="mb-4 text-lg font-semibold text-white">Gateways</h2>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div v-for="gw in metricsStore.gatewayMetrics" :key="gw.name" class="card">
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-white">{{ gw.name }}</span>
              <StatusBadge :status="gw.status.toLowerCase()" />
            </div>
            <div class="mt-2 text-xs text-surface-300">{{ gw.address }}</div>
            <div class="mt-2 flex gap-4 text-xs">
              <span class="text-surface-300">
                Latency: <span class="text-surface-100">{{ gw.latency_ms.toFixed(1) }}ms</span>
              </span>
              <span class="text-surface-300">
                Loss: <span class="text-surface-100">{{ gw.loss_pct.toFixed(1) }}%</span>
              </span>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
