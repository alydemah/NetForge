package opnsense

// OPNsense API response types
// These map directly to the JSON structures returned by the OPNsense REST API

type InterfaceConfigResponse map[string]InterfaceConfig

type InterfaceConfig struct {
	Device      string `json:"device"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Enabled     string `json:"enabled"`
	IPv4        []struct {
		IPAddr  string `json:"ipaddr"`
		SubnetBits string `json:"subnetbits"`
	} `json:"ipv4"`
	IPv6        []struct {
		IPAddr     string `json:"ipaddr"`
		SubnetBits string `json:"subnetbits"`
	} `json:"ipv6"`
	MacAddr string `json:"macaddr"`
	Media   string `json:"media"`
	MTU     string `json:"mtu"`
	Gateway string `json:"gateway"`
}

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

type ARPResponse struct {
	Rows []ARPRow `json:"rows"`
}

type ARPRow struct {
	IP        string `json:"ip"`
	MAC       string `json:"mac"`
	Interface string `json:"intf"`
	Hostname  string `json:"hostname"`
}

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

type GatewaySearchResponse struct {
	Rows []GatewayRow `json:"rows"`
}

type GatewayRow struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Status  string `json:"status_translated"`
	Delay   string `json:"delay"`
	Loss    string `json:"loss"`
}

type SystemStatusResponse struct {
	CPU    struct {
		Used string `json:"used"`
	} `json:"cpu"`
	Memory struct {
		Used string `json:"used"`
	} `json:"memory"`
	Disk struct {
		Used string `json:"used"`
	} `json:"disk"`
	Uptime string `json:"uptime"`
	Versions struct {
		OPNsense string `json:"OPNsense"`
	} `json:"versions"`
}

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

type WireGuardResponse struct {
	General struct {
		Peers []WireGuardPeer `json:"peers"`
	} `json:"general"`
}

type WireGuardPeer struct {
	Name           string `json:"name"`
	Enabled        string `json:"enabled"`
	Endpoint       string `json:"serveraddress"`
	EndpointPort   string `json:"serverport"`
	AllowedIPs     string `json:"allowedips"`
	LastHandshake  string `json:"last_handshake"`
	TransferRx     string `json:"transfer_rx"`
	TransferTx     string `json:"transfer_tx"`
}
