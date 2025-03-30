package opnsense

// OPNsense API response types
// These map directly to the JSON structures returned by the OPNsense REST API

// Interface config: GET /api/diagnostics/interface/getInterfaceConfig
// Returns map of device name -> config (e.g. "igc0": {...})
type InterfaceConfigResponse map[string]InterfaceConfig

type InterfaceConfig struct {
	Flags       []string `json:"flags"`
	MacAddr     string   `json:"macaddr"`
	MTU         string   `json:"mtu"`
	Media       string   `json:"media"`
	IPv4        []IPv4Config `json:"ipv4"`
	IPv6        []IPv6Config `json:"ipv6"`
	Description string   `json:"description"`
	Device      string   `json:"device"`
	Enabled     string   `json:"enabled"`
	Status      string   `json:"status"`
	Gateway     string   `json:"gateway"`
}

type IPv4Config struct {
	IPAddr     string `json:"ipaddr"`
	SubnetBits int    `json:"subnetbits"`
	Tunnel     bool   `json:"tunnel"`
}

type IPv6Config struct {
	IPAddr     string `json:"ipaddr"`
	SubnetBits int    `json:"subnetbits"`
	LinkLocal  bool   `json:"link-local"`
	Tunnel     bool   `json:"tunnel"`
}

// VLAN search: POST /api/interfaces/vlan_settings/searchItem
type VLANSearchResponse struct {
	Rows     []VLANRow `json:"rows"`
	RowCount int       `json:"rowCount"`
	Total    int       `json:"total"`
	Current  int       `json:"current"`
}

type VLANRow struct {
	UUID        string `json:"uuid"`
	VLANID      string `json:"vlanif"`
	ParentIface string `json:"if"`
	Tag         string `json:"tag"`
	Description string `json:"descr"`
}

// Rule search: POST /api/firewall/filter/searchRule
type RuleSearchResponse struct {
	Rows     []RuleRow `json:"rows"`
	RowCount int       `json:"rowCount"`
	Total    int       `json:"total"`
}

type RuleRow struct {
	UUID        string `json:"uuid"`
	Interface   string `json:"interface"`
	Action      string `json:"action"`
	Direction   string `json:"direction"`
	Protocol    string `json:"protocol"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	DstPort     string `json:"dst_port"`
	Description string `json:"description"`
	Enabled     string `json:"enabled"`
	Log         string `json:"log"`
	Sequence    string `json:"sequence"`
}

// DHCP leases: POST /api/dhcpv4/leases/searchLease
type DHCPLeaseSearchResponse struct {
	Rows     []DHCPLeaseRow `json:"rows"`
	RowCount int            `json:"rowCount"`
	Total    int            `json:"total"`
}

type DHCPLeaseRow struct {
	Address  string `json:"address"`
	MAC      string `json:"mac"`
	Hostname string `json:"hostname"`
	Start    string `json:"starts"`
	End      string `json:"ends"`
	Status   string `json:"state"`
	Type     string `json:"type"`
}

// ARP table: POST /api/diagnostics/interface/getArp
// Returns a plain JSON array (not wrapped in an object)
type ARPRow struct {
	IP              string `json:"ip"`
	MAC             string `json:"mac"`
	Interface       string `json:"intf"`
	IntfDescription string `json:"intf_description"`
	Hostname        string `json:"hostname"`
	Manufacturer    string `json:"manufacturer"`
	Expired         bool   `json:"expired"`
	Permanent       bool   `json:"permanent"`
}

// Routes: POST /api/routes/routes/searchRoute
type RouteSearchResponse struct {
	Rows     []RouteRow `json:"rows"`
	RowCount int        `json:"rowCount"`
	Total    int        `json:"total"`
}

type RouteRow struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
	Flags       string `json:"flags"`
	Type        string `json:"type"`
}

// Gateways: POST /api/routes/gateway/status
type GatewayStatusResponse struct {
	Items  []GatewayItem `json:"items"`
	Status string        `json:"status"`
}

type GatewayItem struct {
	Name             string `json:"name"`
	Address          string `json:"address"`
	Status           string `json:"status"`
	StatusTranslated string `json:"status_translated"`
	Delay            string `json:"delay"`
	Loss             string `json:"loss"`
	StdDev           string `json:"stddev"`
}

// System activity: POST /api/diagnostics/activity/getActivity
type SystemActivityResponse struct {
	Headers []string `json:"headers"`
}

// Firmware status: POST /api/core/firmware/status
type FirmwareStatusResponse struct {
	ProductVersion string `json:"product_version"`
	OSVersion      string `json:"os_version"`
	Connection     string `json:"connection"`
}

// System resources: POST /api/diagnostics/system/systemResources
type SystemResourcesResponse struct {
	Memory struct {
		Total     string `json:"total"`
		TotalFrmt string `json:"total_frmt"`
		Used      int64  `json:"used"`
		UsedFrmt  string `json:"used_frmt"`
	} `json:"memory"`
}

// VPN instances: POST /api/openvpn/instances/searchItem
type VPNInstanceResponse struct {
	Rows []VPNInstanceRow `json:"rows"`
}

type VPNInstanceRow struct {
	UUID       string `json:"uuid"`
	Role       string `json:"role"`
	Enabled    string `json:"enabled"`
	Protocol   string `json:"proto"`
	DevType    string `json:"dev_type"`
	LocalPort  string `json:"local_port"`
	RemoteAddr string `json:"server_addr"`
}

// WireGuard: POST /api/wireguard/general/get
// Returns an empty array [] when not configured,
// or the WireGuard config when active
type WireGuardPeer struct {
	Name         string `json:"name"`
	Enabled      string `json:"enabled"`
	Endpoint     string `json:"serveraddress"`
	EndpointPort string `json:"serverport"`
	AllowedIPs   string `json:"allowedips"`
	TransferRx   string `json:"transfer_rx"`
	TransferTx   string `json:"transfer_tx"`
}
