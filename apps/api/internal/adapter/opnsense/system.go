package opnsense

import (
	"fmt"
	"strconv"

	"github.com/alydemah/netforge/apps/api/internal/adapter"
	"github.com/alydemah/netforge/apps/api/internal/model"
)

func (c *Client) GetSystemInfo() (*model.SystemMetrics, error) {
	data, err := c.get("/api/core/system/status")
	if err != nil {
		return nil, fmt.Errorf("fetching system status: %w", err)
	}

	var resp SystemStatusResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	cpu, _ := strconv.ParseFloat(resp.CPU.Used, 64)
	mem, _ := strconv.ParseFloat(resp.Memory.Used, 64)
	disk, _ := strconv.ParseFloat(resp.Disk.Used, 64)

	return &model.SystemMetrics{
		CPU:     cpu,
		Memory:  mem,
		Disk:    disk,
		Version: resp.Versions.OPNsense,
	}, nil
}

func (c *Client) GetGateways() ([]model.GatewayMetrics, error) {
	data, err := c.get("/api/routes/gateway/searchItem")
	if err != nil {
		return nil, fmt.Errorf("fetching gateways: %w", err)
	}

	var resp GatewaySearchResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	var gateways []model.GatewayMetrics
	for _, row := range resp.Rows {
		delay, _ := strconv.ParseFloat(row.Delay, 64)
		loss, _ := strconv.ParseFloat(row.Loss, 64)

		gateways = append(gateways, model.GatewayMetrics{
			Name:      row.Name,
			Address:   row.Address,
			LatencyMs: delay,
			LossPct:   loss,
			Status:    row.Status,
		})
	}

	return gateways, nil
}

func (c *Client) GetInterfaceTraffic(ifname string) (*adapter.TrafficStats, error) {
	path := fmt.Sprintf("/api/diagnostics/traffic/top/%s", ifname)
	data, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("fetching traffic for %s: %w", ifname, err)
	}

	// OPNsense returns a complex nested structure for traffic data,
	// we simplify it into our model
	var raw map[string]interface{}
	if err := decodeResponse(data, &raw); err != nil {
		return nil, err
	}

	// TODO: parse the nested traffic structure properly
	return &adapter.TrafficStats{
		Interface: ifname,
	}, nil
}
