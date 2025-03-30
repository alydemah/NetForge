package opnsense

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alydemah/netforge/apps/api/internal/adapter"
)

func (c *Client) GetInterfaces() ([]adapter.InterfaceInfo, error) {
	data, err := c.post("/api/diagnostics/interface/getInterfaceConfig", nil)
	if err != nil {
		return nil, fmt.Errorf("fetching interfaces: %w", err)
	}

	var resp InterfaceConfigResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	var interfaces []adapter.InterfaceInfo
	for deviceName, iface := range resp {
		// The map key is the device name (e.g. "igc0", "igc1")
		// Determine status from flags
		status := "down"
		for _, flag := range iface.Flags {
			if flag == "up" {
				status = "up"
				break
			}
		}

		name := iface.Description
		if name == "" {
			name = deviceName
		}

		info := adapter.InterfaceInfo{
			Name:       name,
			Device:     deviceName,
			Description: iface.Description,
			Status:     status,
			MacAddress: iface.MacAddr,
			Media:      iface.Media,
			Gateway:    iface.Gateway,
			Enabled:    status == "up",
		}

		if len(iface.IPv4) > 0 && iface.IPv4[0].IPAddr != "" {
			info.IPv4 = fmt.Sprintf("%s/%d", iface.IPv4[0].IPAddr, iface.IPv4[0].SubnetBits)
		}

		if len(iface.IPv6) > 0 && iface.IPv6[0].IPAddr != "" && !iface.IPv6[0].LinkLocal {
			info.IPv6 = fmt.Sprintf("%s/%d", iface.IPv6[0].IPAddr, iface.IPv6[0].SubnetBits)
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
	data, err := c.post("/api/interfaces/vlan_settings/searchItem", nil)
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
	// Use firmware status to get the OPNsense version
	data, err := c.post("/api/core/firmware/status", nil)
	if err != nil {
		return nil, fmt.Errorf("testing connection: %w", err)
	}

	var resp FirmwareStatusResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	version := resp.ProductVersion
	if version == "" {
		version = "unknown"
	}

	return &adapter.ConnectionTestResult{
		Status:  "connected",
		Version: fmt.Sprintf("OPNsense %s", strings.TrimSpace(version)),
	}, nil
}
