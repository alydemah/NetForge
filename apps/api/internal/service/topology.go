package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alydemah/netforge/apps/api/internal/adapter"
	"github.com/alydemah/netforge/apps/api/internal/model"
)

type TopologyBuilder struct {
	fw adapter.FirewallAdapter
}

func NewTopologyBuilder(fw adapter.FirewallAdapter) *TopologyBuilder {
	return &TopologyBuilder{fw: fw}
}

// BuildTopology fetches all data from the firewall and constructs a full
// topology graph with nodes and edges.
func (tb *TopologyBuilder) BuildTopology(firewallName string) (*model.TopologyGraph, *model.TopologySummary, error) {
	graph := &model.TopologyGraph{
		Nodes: []model.TopologyNode{},
		Edges: []model.TopologyEdge{},
	}
	summary := &model.TopologySummary{}

	// 1. Fetch and add interfaces
	interfaces, err := tb.fw.GetInterfaces()
	if err != nil {
		return nil, nil, fmt.Errorf("fetching interfaces: %w", err)
	}

	for _, iface := range interfaces {
		node := tb.interfaceToNode(iface)
		graph.Nodes = append(graph.Nodes, node)
		summary.Interfaces++
	}

	// 2. Fetch and add VLANs
	vlans, err := tb.fw.GetVLANs()
	if err != nil {
		// Non-fatal: some setups don't have VLANs
		fmt.Printf("warning: could not fetch vlans: %v\n", err)
	} else {
		for _, vlan := range vlans {
			node := tb.vlanToNode(vlan)
			graph.Nodes = append(graph.Nodes, node)
			summary.VLANs++

			// Edge from parent interface to VLAN
			parentID := findInterfaceNodeID(interfaces, vlan.ParentIface)
			if parentID != "" {
				graph.Edges = append(graph.Edges, model.TopologyEdge{
					Source: parentID,
					Target: node.ID,
					Type:   model.EdgeVLANTrunk,
				})
			}
		}
	}

	// 3. Fetch and add DHCP leases as device nodes
	leases, err := tb.fw.GetDHCPLeases()
	if err != nil {
		fmt.Printf("warning: could not fetch dhcp leases: %v\n", err)
	} else {
		for _, lease := range leases {
			node := tb.leaseToNode(lease)
			graph.Nodes = append(graph.Nodes, node)
			summary.Devices++

			// Try to link device to its interface/VLAN based on subnet
			ifaceID := matchDeviceToInterface(lease.IP, interfaces)
			if ifaceID != "" {
				graph.Edges = append(graph.Edges, model.TopologyEdge{
					Source: ifaceID,
					Target: node.ID,
					Type:   model.EdgeConnected,
				})
			}
		}
	}

	// 4. Fetch gateways
	gateways, err := tb.fw.GetGateways()
	if err != nil {
		fmt.Printf("warning: could not fetch gateways: %v\n", err)
	} else {
		for _, gw := range gateways {
			node := tb.gatewayToNode(gw)
			graph.Nodes = append(graph.Nodes, node)
			summary.Gateways++

			// Link gateway to WAN interface (heuristic: look for interfaces with a gateway set)
			for _, iface := range interfaces {
				if iface.Gateway != "" && iface.Gateway == gw.Address {
					graph.Edges = append(graph.Edges, model.TopologyEdge{
						Source: fmt.Sprintf("iface-%s", strings.ToLower(iface.Name)),
						Target: node.ID,
						Type:   model.EdgeUpstream,
					})
				}
			}
		}
	}

	// 5. Fetch VPN tunnels
	vpns, err := tb.fw.GetVPNStatus()
	if err != nil {
		fmt.Printf("warning: could not fetch vpn status: %v\n", err)
	} else {
		for _, vpn := range vpns {
			node := tb.vpnToNode(vpn)
			graph.Nodes = append(graph.Nodes, node)
			summary.VPNTunnels++
		}
	}

	// 6. Count firewall rules (attach as metadata, not nodes)
	rules, err := tb.fw.GetFirewallRules()
	if err != nil {
		fmt.Printf("warning: could not fetch firewall rules: %v\n", err)
	} else {
		summary.FirewallRules = len(rules)
	}

	return graph, summary, nil
}

func (tb *TopologyBuilder) interfaceToNode(iface adapter.InterfaceInfo) model.TopologyNode {
	data, _ := json.Marshal(map[string]interface{}{
		"interface":   iface.Name,
		"device":      iface.Device,
		"ipv4":        iface.IPv4,
		"ipv6":        iface.IPv6,
		"status":      iface.Status,
		"mac_address": iface.MacAddress,
		"media":       iface.Media,
		"mtu":         iface.MTU,
		"gateway":     iface.Gateway,
		"enabled":     iface.Enabled,
	})

	return model.TopologyNode{
		ID:    fmt.Sprintf("iface-%s", strings.ToLower(iface.Name)),
		Type:  model.NodeInterface,
		Label: fmt.Sprintf("%s (%s)", iface.Description, iface.Device),
		Data:  data,
	}
}

func (tb *TopologyBuilder) vlanToNode(vlan adapter.VLANInfo) model.TopologyNode {
	data, _ := json.Marshal(map[string]interface{}{
		"vlan_id":      vlan.VLANID,
		"parent_iface": vlan.ParentIface,
		"description":  vlan.Description,
		"ipv4":         vlan.IPv4,
		"device":       vlan.Device,
	})

	label := fmt.Sprintf("VLAN %d", vlan.VLANID)
	if vlan.Description != "" {
		label = fmt.Sprintf("VLAN %d (%s)", vlan.VLANID, vlan.Description)
	}

	return model.TopologyNode{
		ID:    fmt.Sprintf("vlan-%d", vlan.VLANID),
		Type:  model.NodeVLAN,
		Label: label,
		Data:  data,
	}
}

func (tb *TopologyBuilder) leaseToNode(lease adapter.DHCPLease) model.TopologyNode {
	data, _ := json.Marshal(map[string]interface{}{
		"ipv4":       lease.IP,
		"mac":        lease.MAC,
		"hostname":   lease.Hostname,
		"lease_type": lease.Type,
		"status":     lease.Status,
	})

	label := lease.Hostname
	if label == "" {
		label = lease.IP
	}

	// Create a stable ID from MAC address (remove colons)
	macID := strings.ReplaceAll(strings.ToLower(lease.MAC), ":", "")

	return model.TopologyNode{
		ID:    fmt.Sprintf("device-%s", macID),
		Type:  model.NodeDevice,
		Label: label,
		Data:  data,
	}
}

func (tb *TopologyBuilder) gatewayToNode(gw model.GatewayMetrics) model.TopologyNode {
	data, _ := json.Marshal(map[string]interface{}{
		"address":    gw.Address,
		"latency_ms": gw.LatencyMs,
		"loss_pct":   gw.LossPct,
		"status":     gw.Status,
	})

	return model.TopologyNode{
		ID:    fmt.Sprintf("gw-%s", strings.ReplaceAll(gw.Name, " ", "-")),
		Type:  model.NodeGateway,
		Label: gw.Name,
		Data:  data,
	}
}

func (tb *TopologyBuilder) vpnToNode(vpn adapter.VPNTunnel) model.TopologyNode {
	data, _ := json.Marshal(map[string]interface{}{
		"type":        vpn.Type,
		"status":      vpn.Status,
		"local_addr":  vpn.LocalAddr,
		"remote_addr": vpn.RemoteAddr,
		"subnet":      vpn.Subnet,
		"bytes_in":    vpn.BytesIn,
		"bytes_out":   vpn.BytesOut,
	})

	label := fmt.Sprintf("%s (%s)", vpn.Name, vpn.Type)

	return model.TopologyNode{
		ID:    fmt.Sprintf("vpn-%s", strings.ToLower(strings.ReplaceAll(vpn.Name, " ", "-"))),
		Type:  model.NodeVPN,
		Label: label,
		Data:  data,
	}
}

// findInterfaceNodeID returns the topology node ID for an interface device name
func findInterfaceNodeID(interfaces []adapter.InterfaceInfo, deviceName string) string {
	for _, iface := range interfaces {
		if iface.Device == deviceName {
			return fmt.Sprintf("iface-%s", strings.ToLower(iface.Name))
		}
	}
	return ""
}

// matchDeviceToInterface tries to match a device IP to the interface serving its subnet.
// This is a simplified heuristic — in production we'd do proper CIDR matching.
func matchDeviceToInterface(deviceIP string, interfaces []adapter.InterfaceInfo) string {
	parts := strings.Split(deviceIP, ".")
	if len(parts) < 3 {
		return ""
	}
	deviceSubnet := strings.Join(parts[:3], ".")

	for _, iface := range interfaces {
		if iface.IPv4 == "" {
			continue
		}
		ifaceParts := strings.Split(strings.Split(iface.IPv4, "/")[0], ".")
		if len(ifaceParts) >= 3 {
			ifaceSubnet := strings.Join(ifaceParts[:3], ".")
			if deviceSubnet == ifaceSubnet {
				return fmt.Sprintf("iface-%s", strings.ToLower(iface.Name))
			}
		}
	}
	return ""
}
