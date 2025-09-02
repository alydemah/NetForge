import { ref, onMounted, onUnmounted, watch } from 'vue'
import { useMetricsStore } from '@/stores/metrics'
import { useFirewallStore } from '@/stores/firewalls'

export function useMetrics(pollIntervalMs = 5000) {
  const metricsStore = useMetricsStore()
  const firewallStore = useFirewallStore()
  let pollTimer: ReturnType<typeof setInterval> | null = null

  function startPolling() {
    stopPolling()
    const fwId = firewallStore.activeFirewallId
    if (!fwId) return

    // Initial fetch
    metricsStore.fetchMetrics(fwId)

    pollTimer = setInterval(() => {
      const currentId = firewallStore.activeFirewallId
      if (currentId) {
        metricsStore.fetchMetrics(currentId)
      }
    }, pollIntervalMs)
  }

  function stopPolling() {
    if (pollTimer) {
      clearInterval(pollTimer)
      pollTimer = null
    }
  }

  watch(
    () => firewallStore.activeFirewallId,
    () => startPolling()
  )

  onMounted(startPolling)
  onUnmounted(stopPolling)

  return {
    startPolling,
    stopPolling,
  }
}
