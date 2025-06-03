<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useFirewallStore } from '@/stores/firewalls'
import { api } from '@/lib/api'
import type { InterfaceInfo, DHCPLease, ARPEntry, RouteEntry } from '@netforge/shared-types'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import InterfaceList from '@/components/network/InterfaceList.vue'
import DhcpLeases from '@/components/network/DhcpLeases.vue'
import ArpTable from '@/components/network/ArpTable.vue'
import RoutingTable from '@/components/network/RoutingTable.vue'

const route = useRoute()
const firewallStore = useFirewallStore()

type Tab = 'interfaces' | 'dhcp' | 'arp' | 'routes'
const activeTab = ref<Tab>('interfaces')
const loading = ref(false)

const interfaces = ref<InterfaceInfo[]>([])
const leases = ref<DHCPLease[]>([])
const arpEntries = ref<ARPEntry[]>([])
const routes = ref<RouteEntry[]>([])

const firewallId = computed(() => {
  return (route.params.firewallId as string) || firewallStore.activeFirewallId
})

const tabs: { key: Tab; label: string }[] = [
  { key: 'interfaces', label: 'Interfaces' },
  { key: 'dhcp', label: 'DHCP Leases' },
  { key: 'arp', label: 'ARP Table' },
  { key: 'routes', label: 'Routes' },
]

async function loadTab() {
  if (!firewallId.value) return
  loading.value = true

  try {
    const id = firewallId.value
    switch (activeTab.value) {
      case 'interfaces':
        interfaces.value = await api.getHttpClient().get(`/api/v1/firewalls/${id}/interfaces`)
        break
      case 'dhcp':
        leases.value = await api.getHttpClient().get(`/api/v1/firewalls/${id}/dhcp/leases`)
        break
      case 'arp':
        arpEntries.value = await api.getHttpClient().get(`/api/v1/firewalls/${id}/arp`)
        break
      case 'routes':
        routes.value = await api.getHttpClient().get(`/api/v1/firewalls/${id}/routes`)
        break
    }
  } catch {
    // handled by empty states
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  if (!firewallStore.firewalls.length) {
    await firewallStore.fetchFirewalls()
  }
  await loadTab()
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex gap-1 rounded-lg bg-surface-900 p-1">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        :class="[
          'rounded-md px-4 py-2 text-sm font-medium transition-colors',
          activeTab === tab.key
            ? 'bg-surface-700 text-white'
            : 'text-surface-300 hover:text-surface-100',
        ]"
        @click="activeTab = tab.key; loadTab()"
      >
        {{ tab.label }}
      </button>
    </div>

    <LoadingSpinner v-if="loading" size="lg" />

    <template v-else>
      <InterfaceList v-if="activeTab === 'interfaces'" :interfaces="interfaces" />
      <DhcpLeases v-else-if="activeTab === 'dhcp'" :leases="leases" />
      <ArpTable v-else-if="activeTab === 'arp'" :entries="arpEntries" />
      <RoutingTable v-else-if="activeTab === 'routes'" :routes="routes" />
    </template>
  </div>
</template>
