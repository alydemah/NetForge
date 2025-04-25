import { ApiClient } from './client'
import { FirewallsApi } from './firewalls'
import { TopologyApi } from './topology'
import { RulesApi } from './rules'
export { WebSocketClient } from './websocket'

export class NetForgeClient {
  public firewalls: FirewallsApi
  public topology: TopologyApi
  public rules: RulesApi
  private client: ApiClient

  constructor(baseURL: string) {
    this.client = new ApiClient(baseURL)
    this.firewalls = new FirewallsApi(this.client)
    this.topology = new TopologyApi(this.client)
    this.rules = new RulesApi(this.client)
  }

  getHttpClient(): ApiClient {
    return this.client
  }
}

export { ApiClient } from './client'
export { FirewallsApi } from './firewalls'
export { TopologyApi } from './topology'
export { RulesApi } from './rules'
