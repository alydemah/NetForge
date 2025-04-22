export interface InterfaceMetrics {
  firewall_id: string
  interface_name: string
  bytes_in: number
  bytes_out: number
  packets_in: number
  packets_out: number
  errors_in: number
  errors_out: number
  recorded_at: string
}

export interface SystemMetrics {
  cpu: number
  memory: number
  disk: number
  uptime: number
  version: string
}

export interface GatewayMetrics {
  name: string
  address: string
  latency_ms: number
  loss_pct: number
  status: string
}

export interface InterfaceInfo {
  name: string
  device: string
  description: string
  status: string
  ipv4: string
  ipv6: string
  mac_address: string
  mtu: number
  media: string
  gateway: string
  enabled: boolean
}

export interface DHCPLease {
  ip: string
  mac: string
  hostname: string
  start: string
  end: string
  status: string
  type: string
}

export interface ARPEntry {
  ip: string
  mac: string
  interface: string
  hostname: string
}

export interface RouteEntry {
  destination: string
  gateway: string
  interface: string
  flags: string
  type: string
}
