package opnsense

import (
	"fmt"
	"strconv"

	"github.com/alydemah/netforge/apps/api/internal/adapter"
)

func (c *Client) GetInterfaces() ([]adapter.InterfaceInfo, error) {
	data, err := c.get("/api/diagnostics/interface/getInterfaceConfig")
	if err != nil {
		return nil, fmt.Errorf("fetching interfaces: %w", err)
	}

	var resp InterfaceConfigResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	var interfaces []adapter.InterfaceInfo
	for name, iface := range resp {
		// Skip interfaces that have no device assigned — these are
		// placeholders or disabled entries in OPNsense config
		if iface.Device == "" {
			continue
		}

		info := adapter.InterfaceInfo{
			Name:        name,
			Device:      iface.Device,
			Description: iface.Description,
			Status:      iface.Status,
			MacAddress:  iface.MacAddr,
			Media:       iface.Media,
			Gateway:     iface.Gateway,
			Enabled:     iface.Enabled == "1",
		}

		// Disabled interfaces may report status as empty string
		if info.Status == "" {
			info.Status = "down"
		}

		if len(iface.IPv4) > 0 && iface.IPv4[0].IPAddr != "" {
			info.IPv4 = fmt.Sprintf("%s/%s", iface.IPv4[0].IPAddr, iface.IPv4[0].SubnetBits)
		}

		if len(iface.IPv6) > 0 && iface.IPv6[0].IPAddr != "" {
			info.IPv6 = fmt.Sprintf("%s/%s", iface.IPv6[0].IPAddr, iface.IPv6[0].SubnetBits)
		}

		if iface.MTU != "" {
			mtu, _ := strconv.Atoi(iface.MTU)
			info.MTU = mtu
		}

		interfaces = append(interfaces, info)
	}

	return interfaces, nil
}

func (c *Client) GetVLANs() ([]adapter.VLANInfo, error) {
	data, err := c.get("/api/interfaces/vlan_settings/searchItem")
	if err != nil {
		return nil, fmt.Errorf("fetching vlans: %w", err)
	}

	var resp VLANSearchResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	var vlans []adapter.VLANInfo
	for _, row := range resp.Rows {
		vlanID, _ := strconv.Atoi(row.Tag)
		vlans = append(vlans, adapter.VLANInfo{
			VLANID:      vlanID,
			ParentIface: row.ParentIface,
			Description: row.Description,
			Device:      row.VLANID,
		})
	}

	return vlans, nil
}

func (c *Client) TestConnection() (*adapter.ConnectionTestResult, error) {
	data, err := c.get("/api/core/system/status")
	if err != nil {
		return nil, fmt.Errorf("testing connection: %w", err)
	}

	var resp SystemStatusResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	return &adapter.ConnectionTestResult{
		Status:  "connected",
		Version: resp.Versions.OPNsense,
	}, nil
}
