import type {
  Firewall,
  CreateFirewallInput,
  UpdateFirewallInput,
  ConnectionTestResult,
} from '@netforge/shared-types'
import { ApiClient } from './client'

export class FirewallsApi {
  constructor(private client: ApiClient) {}

  async list(): Promise<Firewall[]> {
    return this.client.get<Firewall[]>('/api/v1/firewalls')
  }

  async get(id: string): Promise<Firewall> {
    return this.client.get<Firewall>(`/api/v1/firewalls/${id}`)
  }

  async create(input: CreateFirewallInput): Promise<Firewall> {
    return this.client.post<Firewall>('/api/v1/firewalls', input)
  }

  async update(id: string, input: UpdateFirewallInput): Promise<Firewall> {
    return this.client.put<Firewall>(`/api/v1/firewalls/${id}`, input)
  }

  async delete(id: string): Promise<void> {
    return this.client.delete(`/api/v1/firewalls/${id}`)
  }

  async testConnection(id: string): Promise<ConnectionTestResult> {
    return this.client.post<ConnectionTestResult>(`/api/v1/firewalls/${id}/test`)
  }

  async sync(id: string): Promise<void> {
    return this.client.post(`/api/v1/firewalls/${id}/sync`)
  }
}
