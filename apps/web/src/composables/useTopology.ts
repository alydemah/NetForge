import { computed, watch } from 'vue'
import { useTopologyStore } from '@/stores/topology'
import { useFirewallStore } from '@/stores/firewalls'
import type { TopologyNode } from '@netforge/shared-types'

export function useTopology() {
  const topologyStore = useTopologyStore()
  const firewallStore = useFirewallStore()

  const interfaceNodes = computed(() =>
    topologyStore.nodes.filter((n) => n.type === 'interface')
  )

  const vlanNodes = computed(() =>
    topologyStore.nodes.filter((n) => n.type === 'vlan')
  )

  const deviceNodes = computed(() =>
    topologyStore.nodes.filter((n) => n.type === 'device')
  )

  const gatewayNodes = computed(() =>
    topologyStore.nodes.filter((n) => n.type === 'gateway')
  )

  const vpnNodes = computed(() =>
    topologyStore.nodes.filter((n) => n.type === 'vpn')
  )

  function getNodesByInterface(ifaceName: string): TopologyNode[] {
    return topologyStore.nodes.filter(
      (n) => n.type === 'device' && (n.data as Record<string, unknown>).interface === ifaceName
    )
  }

  async function refresh() {
    const fwId = firewallStore.activeFirewallId
    if (fwId) {
      await topologyStore.fetchTopology(fwId)
    }
  }

  // Auto-refresh when active firewall changes
  watch(
    () => firewallStore.activeFirewallId,
    (newId) => {
      if (newId) topologyStore.fetchTopology(newId)
    }
  )

  return {
    interfaceNodes,
    vlanNodes,
    deviceNodes,
    gatewayNodes,
    vpnNodes,
    getNodesByInterface,
    refresh,
  }
}
