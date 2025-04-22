export type RuleAction = 'pass' | 'block' | 'reject'

export interface FirewallRule {
  uuid: string
  interface: string
  action: RuleAction
  direction: string
  protocol: string
  source: string
  destination: string
  dst_port: string
  description: string
  enabled: boolean
  log: boolean
  sequence: number
}

export interface SimulateRuleInput {
  action: 'add' | 'modify' | 'delete'
  rule: Partial<FirewallRule>
}

export interface SimulationResult {
  simulation_id: string
  status: string
  impact: SimulationImpact
}

export interface SimulationImpact {
  affected_devices: number
  conflicts: string[]
  warnings: string[]
}

export interface RuleAuditResult {
  total_rules: number
  issues: RuleAuditIssue[]
}

export interface RuleAuditIssue {
  type: 'shadow' | 'conflict' | 'broad_allow' | 'unused'
  severity: 'info' | 'warning' | 'error'
  rule_uuid: string
  message: string
}
