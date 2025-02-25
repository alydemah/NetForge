package adapter

import "github.com/alydemah/netforge/apps/api/internal/model"

// FirewallAdapter is the interface that all firewall backends must implement.
// Each method fetches a specific piece of network data from the firewall API.
type FirewallAdapter interface {
	// TestConnection verifies that the firewall API is reachable and credentials are valid
	TestConnection() (*ConnectionTestResult, error)

	// GetInterfaces returns all network interfaces
	GetInterfaces() ([]InterfaceInfo, error)

	// GetVLANs returns all configured VLANs
	GetVLANs() ([]VLANInfo, error)

	// GetFirewallRules returns all firewall filter rules
	GetFirewallRules() ([]model.FirewallRule, error)

	// GetDHCPLeases returns active DHCP leases
	GetDHCPLeases() ([]DHCPLease, error)

	// GetARPTable returns the ARP table
	GetARPTable() ([]ARPEntry, error)

	// GetRoutes returns the routing table
	GetRoutes() ([]RouteEntry, error)

	// GetGateways returns configured gateways with status
	GetGateways() ([]model.GatewayMetrics, error)

	// GetVPNStatus returns VPN tunnel status (OpenVPN + WireGuard)
	GetVPNStatus() ([]VPNTunnel, error)

	// GetSystemInfo returns system information (CPU, memory, version)
	GetSystemInfo() (*model.SystemMetrics, error)

	// GetInterfaceTraffic returns real-time traffic stats for an interface
	GetInterfaceTraffic(ifname string) (*TrafficStats, error)
}

type ConnectionTestResult struct {
	Status    string  `json:"status"`
	Version   string  `json:"version"`
	LatencyMs float64 `json:"latency_ms"`
}

type InterfaceInfo struct {
	Name        string `json:"name"`
	Device      string `json:"device"`
	Description string `json:"description"`
	IPv4        string `json:"ipv4"`
	IPv6        string `json:"ipv6,omitempty"`
	Status      string `json:"status"`
	Media       string `json:"media,omitempty"`
	MacAddress  string `json:"mac_address"`
	MTU         int    `json:"mtu"`
	Gateway     string `json:"gateway,omitempty"`
	Enabled     bool   `json:"enabled"`
}

type VLANInfo struct {
	VLANID      int    `json:"vlan_id"`
	ParentIface string `json:"parent_iface"`
	Description string `json:"description"`
	IPv4        string `json:"ipv4"`
	Device      string `json:"device"`
}

type DHCPLease struct {
	IP       string `json:"ip"`
	MAC      string `json:"mac"`
	Hostname string `json:"hostname"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Status   string `json:"status"`
	Type     string `json:"type"` // dynamic or static
}

type ARPEntry struct {
	IP        string `json:"ip"`
	MAC       string `json:"mac"`
	Interface string `json:"interface"`
	Hostname  string `json:"hostname,omitempty"`
}

type RouteEntry struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
	Flags       string `json:"flags"`
	Type        string `json:"type"`
}

type VPNTunnel struct {
	Name       string `json:"name"`
	Type       string `json:"type"` // openvpn or wireguard
	Status     string `json:"status"`
	LocalAddr  string `json:"local_addr"`
	RemoteAddr string `json:"remote_addr"`
	Subnet     string `json:"subnet,omitempty"`
	BytesIn    int64  `json:"bytes_in"`
	BytesOut   int64  `json:"bytes_out"`
}

type TrafficStats struct {
	Interface  string `json:"interface"`
	BytesIn    int64  `json:"bytes_in"`
	BytesOut   int64  `json:"bytes_out"`
	PacketsIn  int64  `json:"packets_in"`
	PacketsOut int64  `json:"packets_out"`
	ErrorsIn   int    `json:"errors_in"`
	ErrorsOut  int    `json:"errors_out"`
}
