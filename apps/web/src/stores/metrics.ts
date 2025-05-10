import { ref } from 'vue'
import { defineStore } from 'pinia'
import type { InterfaceMetrics, SystemMetrics, GatewayMetrics } from '@netforge/shared-types'
import { api } from '@/lib/api'

export const useMetricsStore = defineStore('metrics', () => {
  const interfaceMetrics = ref<InterfaceMetrics[]>([])
  const systemMetrics = ref<SystemMetrics | null>(null)
  const gatewayMetrics = ref<GatewayMetrics[]>([])
  const loading = ref(false)

  async function fetchMetrics(firewallId: string) {
    loading.value = true
    try {
      const data = await api.getHttpClient().get<{
        interfaces: InterfaceMetrics[]
        system: SystemMetrics
        gateways: GatewayMetrics[]
      }>(`/api/v1/firewalls/${firewallId}/metrics`)

      interfaceMetrics.value = data.interfaces || []
      systemMetrics.value = data.system || null
      gatewayMetrics.value = data.gateways || []
    } catch {
      // metrics are non-critical
    } finally {
      loading.value = false
    }
  }

  function updateFromWebSocket(data: {
    interfaces?: InterfaceMetrics[]
    system?: SystemMetrics
    gateways?: GatewayMetrics[]
  }) {
    if (data.interfaces) interfaceMetrics.value = data.interfaces
    if (data.system) systemMetrics.value = data.system
    if (data.gateways) gatewayMetrics.value = data.gateways
  }

  return {
    interfaceMetrics,
    systemMetrics,
    gatewayMetrics,
    loading,
    fetchMetrics,
    updateFromWebSocket,
  }
})
