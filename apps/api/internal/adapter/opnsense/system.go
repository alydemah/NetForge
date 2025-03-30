package opnsense

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alydemah/netforge/apps/api/internal/adapter"
	"github.com/alydemah/netforge/apps/api/internal/model"
)

func (c *Client) GetSystemInfo() (*model.SystemMetrics, error) {
	metrics := &model.SystemMetrics{}

	// Get CPU and memory from activity headers
	actData, err := c.post("/api/diagnostics/activity/getActivity", nil)
	if err == nil {
		var actResp SystemActivityResponse
		if decodeResponse(actData, &actResp) == nil {
			for _, header := range actResp.Headers {
				// Parse CPU line: "CPU: 10.4% user, 0.0% nice, 5.7% system, 0.0% interrupt, 83.8% idle"
				if strings.HasPrefix(header, "CPU:") {
					parts := strings.Split(header, ",")
					for _, p := range parts {
						p = strings.TrimSpace(p)
						if strings.HasSuffix(p, "idle") {
							idleStr := strings.TrimSuffix(strings.TrimSpace(strings.Fields(p)[0]), "%")
							if idle, err := strconv.ParseFloat(idleStr, 64); err == nil {
								metrics.CPU = 100.0 - idle
							}
						}
					}
				}
				// Parse Mem line: "Mem: 357M Active, 1059M Inact, 13G Wired, 56K Buf, 16G Free"
				if strings.HasPrefix(header, "Mem:") {
					metrics.Memory = parseMemoryUsage(header)
				}
			}
		}
	}

	// Get version from firmware status
	fwData, err := c.post("/api/core/firmware/status", nil)
	if err == nil {
		var fwResp FirmwareStatusResponse
		if decodeResponse(fwData, &fwResp) == nil {
			metrics.Version = fwResp.ProductVersion
		}
	}

	return metrics, nil
}

func (c *Client) GetGateways() ([]model.GatewayMetrics, error) {
	data, err := c.post("/api/routes/gateway/status", nil)
	if err != nil {
		return nil, fmt.Errorf("fetching gateways: %w", err)
	}

	var resp GatewayStatusResponse
	if err := decodeResponse(data, &resp); err != nil {
		return nil, err
	}

	var gateways []model.GatewayMetrics
	for _, item := range resp.Items {
		delay := 0.0
		loss := 0.0

		// Delay and loss can be "~" when not measured
		if item.Delay != "~" && item.Delay != "" {
			delay, _ = strconv.ParseFloat(strings.TrimSuffix(item.Delay, " ms"), 64)
		}
		if item.Loss != "~" && item.Loss != "" {
			loss, _ = strconv.ParseFloat(strings.TrimSuffix(item.Loss, " %"), 64)
		}

		gateways = append(gateways, model.GatewayMetrics{
			Name:      item.Name,
			Address:   item.Address,
			LatencyMs: delay,
			LossPct:   loss,
			Status:    item.StatusTranslated,
		})
	}

	return gateways, nil
}

func (c *Client) GetInterfaceTraffic(ifname string) (*adapter.TrafficStats, error) {
	path := fmt.Sprintf("/api/diagnostics/traffic/top/%s", ifname)
	data, err := c.post(path, nil)
	if err != nil {
		return nil, fmt.Errorf("fetching traffic for %s: %w", ifname, err)
	}

	var raw map[string]interface{}
	if err := decodeResponse(data, &raw); err != nil {
		return nil, err
	}

	return &adapter.TrafficStats{
		Interface: ifname,
	}, nil
}

// parseMemoryUsage parses the "Mem:" header from activity output.
// Format: "Mem: 357M Active, 1059M Inact, 13G Wired, 56K Buf, 16G Free"
func parseMemoryUsage(header string) float64 {
	header = strings.TrimPrefix(header, "Mem: ")
	parts := strings.Split(header, ",")

	var totalMB, freeMB float64
	for _, p := range parts {
		p = strings.TrimSpace(p)
		fields := strings.Fields(p)
		if len(fields) < 2 {
			continue
		}
		val := parseSizeToMB(fields[0])
		totalMB += val
		if fields[1] == "Free" {
			freeMB = val
		}
	}

	if totalMB > 0 {
		return ((totalMB - freeMB) / totalMB) * 100.0
	}
	return 0
}

func parseSizeToMB(s string) float64 {
	s = strings.TrimSpace(s)
	if len(s) == 0 {
		return 0
	}
	suffix := s[len(s)-1]
	numStr := s[:len(s)-1]
	val, _ := strconv.ParseFloat(numStr, 64)

	switch suffix {
	case 'K':
		return val / 1024.0
	case 'M':
		return val
	case 'G':
		return val * 1024.0
	case 'T':
		return val * 1024.0 * 1024.0
	}
	return val
}
