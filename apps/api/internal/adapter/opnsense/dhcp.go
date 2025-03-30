package opnsense

import (
	"fmt"

	"github.com/alydemah/netforge/apps/api/internal/adapter"
)

func (c *Client) GetDHCPLeases() ([]adapter.DHCPLease, error) {
	data, err := c.post("/api/dhcpv4/leases/searchLease", nil)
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
	data, err := c.post("/api/diagnostics/interface/getArp", nil)
	if err != nil {
		return nil, fmt.Errorf("fetching arp table: %w", err)
	}

	// ARP endpoint returns a plain JSON array, not wrapped in an object
	var rows []ARPRow
	if err := decodeResponse(data, &rows); err != nil {
		return nil, err
	}

	var entries []adapter.ARPEntry
	for _, row := range rows {
		entries = append(entries, adapter.ARPEntry{
			IP:        row.IP,
			MAC:       row.MAC,
			Interface: row.IntfDescription,
			Hostname:  row.Hostname,
		})
	}

	return entries, nil
}

func (c *Client) GetRoutes() ([]adapter.RouteEntry, error) {
	data, err := c.post("/api/routes/routes/searchRoute", nil)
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
