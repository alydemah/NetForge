package opnsense

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/alydemah/netforge/apps/api/internal/adapter"
)

func (c *Client) GetVPNStatus() ([]adapter.VPNTunnel, error) {
	var tunnels []adapter.VPNTunnel

	// Fetch OpenVPN instances
	ovpnTunnels, err := c.getOpenVPNTunnels()
	if err != nil {
		// Non-fatal: OpenVPN might not be configured/installed
		fmt.Printf("warning: could not fetch openvpn status: %v\n", err)
	} else {
		tunnels = append(tunnels, ovpnTunnels...)
	}

	// Fetch WireGuard peers
	wgTunnels, err := c.getWireGuardTunnels()
	if err != nil {
		fmt.Printf("warning: could not fetch wireguard status: %v\n", err)
	} else {
		tunnels = append(tunnels, wgTunnels...)
	}

	return tunnels, nil
}

func (c *Client) getOpenVPNTunnels() ([]adapter.VPNTunnel, error) {
	data, err := c.post("/api/openvpn/instances/searchItem", nil)
	if err != nil {
		return nil, err
	}

	var resp VPNInstanceResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	var tunnels []adapter.VPNTunnel
	for _, row := range resp.Rows {
		status := "down"
		if row.Enabled == "1" {
			status = "up"
		}

		tunnels = append(tunnels, adapter.VPNTunnel{
			Name:       row.UUID,
			Type:       "openvpn",
			Status:     status,
			LocalAddr:  fmt.Sprintf(":%s", row.LocalPort),
			RemoteAddr: row.RemoteAddr,
		})
	}

	return tunnels, nil
}

func (c *Client) getWireGuardTunnels() ([]adapter.VPNTunnel, error) {
	data, err := c.post("/api/wireguard/general/get", nil)
	if err != nil {
		return nil, err
	}

	// WireGuard endpoint returns [] when not configured
	// First try to detect empty array
	var raw json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	// Check if response is an empty array
	trimmed := string(raw)
	if trimmed == "[]" || trimmed == "null" {
		return nil, nil
	}

	// Try parsing as object with peers
	var resp struct {
		General struct {
			Peers []WireGuardPeer `json:"peers"`
		} `json:"general"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		// Might be a different format, skip silently
		return nil, nil
	}

	var tunnels []adapter.VPNTunnel
	for _, peer := range resp.General.Peers {
		status := "down"
		if peer.Enabled == "1" {
			status = "up"
		}

		rxBytes, _ := strconv.ParseInt(peer.TransferRx, 10, 64)
		txBytes, _ := strconv.ParseInt(peer.TransferTx, 10, 64)

		tunnels = append(tunnels, adapter.VPNTunnel{
			Name:       peer.Name,
			Type:       "wireguard",
			Status:     status,
			RemoteAddr: fmt.Sprintf("%s:%s", peer.Endpoint, peer.EndpointPort),
			Subnet:     peer.AllowedIPs,
			BytesIn:    rxBytes,
			BytesOut:   txBytes,
		})
	}

	return tunnels, nil
}
