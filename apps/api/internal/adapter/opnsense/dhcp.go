package opnsense

import (
	"fmt"

	"github.com/alydemah/netforge/apps/api/internal/adapter"
)

func (c *Client) GetDHCPLeases() ([]adapter.DHCPLease, error) {
	data, err := c.get("/api/dhcpv4/leases/searchLease")
	if err != nil {
		return nil, fmt.Errorf("fetching dhcp leases: %w", err)
	}

	var resp DHCPLeaseSearchResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	var leases []adapter.DHCPLease
	for _, row := range resp.Rows {
		leases = append(leases, adapter.DHCPLease{
			IP:       row.Address,
			MAC:      row.MAC,
			Hostname: row.Hostname,
			Start:    row.Start,
			End:      row.End,
			Status:   row.Status,
			Type:     row.Type,
		})
	}

	return leases, nil
}

func (c *Client) GetARPTable() ([]adapter.ARPEntry, error) {
	data, err := c.get("/api/diagnostics/interface/getArp")
	if err != nil {
		return nil, fmt.Errorf("fetching arp table: %w", err)
	}

	var resp ARPResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	var entries []adapter.ARPEntry
	for _, row := range resp.Rows {
		entries = append(entries, adapter.ARPEntry{
			IP:        row.IP,
			MAC:       row.MAC,
			Interface: row.Interface,
			Hostname:  row.Hostname,
		})
	}

	return entries, nil
}

func (c *Client) GetRoutes() ([]adapter.RouteEntry, error) {
	data, err := c.get("/api/routes/routes/searchRoute")
	if err != nil {
		return nil, fmt.Errorf("fetching routing table: %w", err)
	}

	var resp RouteSearchResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	var routes []adapter.RouteEntry
	for _, row := range resp.Rows {
		routes = append(routes, adapter.RouteEntry{
			Destination: row.Destination,
			Gateway:     row.Gateway,
			Interface:   row.Interface,
			Flags:       row.Flags,
			Type:        row.Type,
		})
	}

	return routes, nil
}
