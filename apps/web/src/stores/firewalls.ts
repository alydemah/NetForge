import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import type {
  Firewall,
  CreateFirewallInput,
  UpdateFirewallInput,
  ConnectionTestResult,
} from '@netforge/shared-types'
import { api } from '@/lib/api'

export const useFirewallStore = defineStore('firewalls', () => {
  const firewalls = ref<Firewall[]>([])
  const activeFirewallId = ref<string | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  const activeFirewall = computed(() =>
    firewalls.value.find((fw) => fw.id === activeFirewallId.value) ?? null
  )

  function setActive(id: string) {
    activeFirewallId.value = id
    localStorage.setItem('netforge:activeFirewall', id)
  }

  async function fetchFirewalls() {
    loading.value = true
    error.value = null
    try {
      firewalls.value = (await api.firewalls.list()) ?? []
      if (!activeFirewallId.value && firewalls.value.length > 0) {
        const savedId = localStorage.getItem('netforge:activeFirewall')
        const found = firewalls.value.find((fw) => fw.id === savedId)
        setActive(found ? found.id : firewalls.value[0].id)
      }
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch firewalls'
    } finally {
      loading.value = false
    }
  }

  async function createFirewall(input: CreateFirewallInput): Promise<Firewall> {
    const fw = await api.firewalls.create(input)
    firewalls.value.push(fw)
    if (firewalls.value.length === 1) {
      setActive(fw.id)
    }
    return fw
  }

  async function updateFirewall(id: string, input: UpdateFirewallInput): Promise<Firewall> {
    const fw = await api.firewalls.update(id, input)
    const idx = firewalls.value.findIndex((f) => f.id === id)
    if (idx !== -1) firewalls.value[idx] = fw
    return fw
  }

  async function deleteFirewall(id: string) {
    await api.firewalls.delete(id)
    firewalls.value = firewalls.value.filter((f) => f.id !== id)
    if (activeFirewallId.value === id) {
      activeFirewallId.value = firewalls.value[0]?.id ?? null
    }
  }

  async function testConnection(id: string): Promise<ConnectionTestResult> {
    return api.firewalls.testConnection(id)
  }

  async function syncFirewall(id: string) {
    await api.firewalls.sync(id)
  }

  return {
    firewalls,
    activeFirewallId,
    activeFirewall,
    loading,
    error,
    setActive,
    fetchFirewalls,
    createFirewall,
    updateFirewall,
    deleteFirewall,
    testConnection,
    syncFirewall,
  }
})
