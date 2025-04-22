export interface Firewall {
  id: string
  name: string
  hostname: string
  api_url: string
  firewall_type: 'opnsense' | 'pfsense'
  verify_tls: boolean
  poll_interval: number
  status: FirewallStatus
  last_sync_at: string | null
  last_error: string | null
  created_at: string
  updated_at: string
}

export type FirewallStatus = 'online' | 'offline' | 'error' | 'unknown'

export interface CreateFirewallInput {
  name: string
  api_url: string
  api_key: string
  api_secret: string
  firewall_type?: string
  verify_tls?: boolean
  poll_interval?: number
}

export interface UpdateFirewallInput {
  name?: string
  api_url?: string
  api_key?: string
  api_secret?: string
  verify_tls?: boolean
  poll_interval?: number
}

export interface ConnectionTestResult {
  status: string
  version: string
  latency_ms?: number
}
