import { ref } from 'vue'
import { defineStore } from 'pinia'
import type {
  FirewallRule,
  SimulateRuleInput,
  SimulationResult,
  RuleAuditResult,
} from '@netforge/shared-types'
import { api } from '@/lib/api'

export const useRulesStore = defineStore('rules', () => {
  const rules = ref<FirewallRule[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const auditResult = ref<RuleAuditResult | null>(null)
  const simulationResult = ref<SimulationResult | null>(null)

  const filterInterface = ref<string>('')
  const filterAction = ref<string>('')
  const searchQuery = ref<string>('')

  async function fetchRules(firewallId: string) {
    loading.value = true
    error.value = null
    try {
      rules.value = (await api.rules.list(firewallId, {
        interface: filterInterface.value || undefined,
        action: filterAction.value || undefined,
        search: searchQuery.value || undefined,
      })) ?? []
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch rules'
    } finally {
      loading.value = false
    }
  }

  async function simulateRule(firewallId: string, input: SimulateRuleInput) {
    simulationResult.value = await api.rules.simulate(firewallId, input)
    return simulationResult.value
  }

  async function auditRules(firewallId: string) {
    auditResult.value = await api.rules.audit(firewallId)
    return auditResult.value
  }

  return {
    rules,
    loading,
    error,
    auditResult,
    simulationResult,
    filterInterface,
    filterAction,
    searchQuery,
    fetchRules,
    simulateRule,
    auditRules,
  }
})
