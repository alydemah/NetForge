export type NodeType = 'firewall' | 'interface' | 'vlan' | 'device' | 'gateway' | 'vpn'
export type EdgeType = 'physical' | 'vlan_trunk' | 'connected' | 'upstream' | 'tunnel'

export interface TopologyNode {
  id: string
  type: NodeType
  label: string
  data: Record<string, unknown>
  position?: { x: number; y: number }
}

export interface TopologyEdge {
  source: string
  target: string
  type: EdgeType
  label?: string
  data?: Record<string, unknown>
}

export interface TopologyGraph {
  nodes: TopologyNode[]
  edges: TopologyEdge[]
}

export interface TopologySummary {
  interfaces: number
  vlans: number
  devices: number
  firewall_rules: number
  gateways: number
  vpn_tunnels: number
}

export interface TopologySnapshot {
  id: string
  firewall_id: string
  graph: TopologyGraph
  summary: TopologySummary
  node_positions: Record<string, { x: number; y: number }>
  label?: string
  auto_saved: boolean
  created_at: string
}

export interface TopologyResponse {
  firewall_id: string
  firewall_name: string
  last_sync: string
  graph: TopologyGraph
  summary: TopologySummary
}
