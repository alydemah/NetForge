import type {
  FirewallRule,
  SimulateRuleInput,
  SimulationResult,
  RuleAuditResult,
} from '@netforge/shared-types'
import { ApiClient } from './client'

export class RulesApi {
  constructor(private client: ApiClient) {}

  async list(firewallId: string, params?: {
    interface?: string
    action?: string
    search?: string
  }): Promise<FirewallRule[]> {
    return this.client.get<FirewallRule[]>(
      `/api/v1/firewalls/${firewallId}/rules`,
      params as Record<string, unknown>
    )
  }

  async get(firewallId: string, ruleId: string): Promise<FirewallRule> {
    return this.client.get<FirewallRule>(
      `/api/v1/firewalls/${firewallId}/rules/${ruleId}`
    )
  }

  async simulate(firewallId: string, input: SimulateRuleInput): Promise<SimulationResult> {
    return this.client.post<SimulationResult>(
      `/api/v1/firewalls/${firewallId}/rules/simulate`,
      input
    )
  }

  async audit(firewallId: string): Promise<RuleAuditResult> {
    return this.client.get<RuleAuditResult>(
      `/api/v1/firewalls/${firewallId}/rules/audit`
    )
  }
}
