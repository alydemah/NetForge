import type { TopologyResponse, TopologySnapshot } from '@netforge/shared-types'
import { ApiClient } from './client'

export class TopologyApi {
  constructor(private client: ApiClient) {}

  async getTopology(firewallId: string): Promise<TopologyResponse> {
    return this.client.get<TopologyResponse>(
      `/api/v1/firewalls/${firewallId}/topology`
    )
  }

  async listSnapshots(firewallId: string): Promise<TopologySnapshot[]> {
    return this.client.get<TopologySnapshot[]>(
      `/api/v1/firewalls/${firewallId}/topology/snapshots`
    )
  }

  async getSnapshot(firewallId: string, snapshotId: string): Promise<TopologySnapshot> {
    return this.client.get<TopologySnapshot>(
      `/api/v1/firewalls/${firewallId}/topology/snapshots/${snapshotId}`
    )
  }

  async saveSnapshot(firewallId: string, label?: string): Promise<TopologySnapshot> {
    return this.client.post<TopologySnapshot>(
      `/api/v1/firewalls/${firewallId}/topology/snapshots`,
      { label }
    )
  }

  async saveLayout(
    firewallId: string,
    positions: Record<string, { x: number; y: number }>
  ): Promise<void> {
    return this.client.put(
      `/api/v1/firewalls/${firewallId}/topology/layout`,
      { positions }
    )
  }
}
