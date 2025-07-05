# NetForge

Network Topology Visualizer & Firewall Manager for OPNsense.

NetForge connects to your OPNsense firewall via its REST API, discovers your entire network topology (interfaces, VLANs, DHCP leases, gateways, VPN tunnels), and renders an interactive graph visualization. View and search firewall rules, simulate rule changes, and monitor real-time metrics — all from a single dashboard.

## Features

- **Auto-discovery** — Connect to OPNsense, automatically build network topology
- **Interactive topology map** — Force-directed graph with drag-and-drop, zoom/pan
- **Firewall rule browser** — Search, filter, and audit all firewall rules
- **Rule simulation** — Test rule changes in a sandbox before applying
- **Network overview** — Interfaces, DHCP leases, ARP table, routing table
- **Real-time metrics** — CPU, memory, gateway latency via WebSocket
- **Multi-firewall** — Manage multiple OPNsense instances
- **Export** — Download topology as JSON, SVG, or PNG
- **Self-hosted** — Single `docker compose up` to run everything

## Quick Start

```bash
git clone https://github.com/alydemah/netforge.git
cd netforge
cp .env.example .env
# Edit .env with your settings

docker compose up -d
```

- Frontend: http://localhost:3000
- API: http://localhost:8080

## Development

```bash
# Install dependencies
corepack enable
pnpm install

# Start infrastructure
docker compose up -d postgres redis

# Run everything in parallel
pnpm dev
```

### Prerequisites

- Node.js >= 20
- pnpm 9.x
- Go 1.23+
- Docker & Docker Compose

## Connecting to OPNsense

1. **Enable API** — OPNsense Web UI → System → Settings → Administration → Enable API
2. **Create API Key** — System → Access → Users → [your user] → API keys → "+"
3. **Add in NetForge** — Settings → Add Firewall, enter the URL and API credentials

NetForge only needs HTTPS access to the OPNsense API. It works from the same LAN, over VPN, through Tailscale, or via reverse proxy.

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Frontend | Vue 3, TypeScript, Tailwind CSS, Cytoscape.js, D3.js |
| Backend | Go, Gin, sqlx |
| Database | PostgreSQL 17 |
| Cache | Redis 7.2 |
| Monorepo | Turborepo, pnpm workspaces |

## Project Structure

```
netforge/
├── apps/
│   ├── web/          # Vue 3 frontend
│   └── api/          # Go backend
├── packages/
│   ├── shared-types/ # TypeScript type definitions
│   ├── api-client/   # TypeScript API client
│   └── ui/           # Shared Vue components
├── deploy/
│   └── docker/       # nginx config
├── docker-compose.yml
└── turbo.json
```

## API

Full REST API available at `/api/v1/`:

- `GET /api/v1/firewalls` — List firewalls
- `GET /api/v1/firewalls/:id/topology` — Get topology graph
- `GET /api/v1/firewalls/:id/rules` — List firewall rules
- `GET /api/v1/firewalls/:id/interfaces` — List interfaces
- `GET /api/v1/firewalls/:id/dhcp/leases` — DHCP leases
- `WS /ws/firewalls/:id/metrics` — Real-time metrics stream

## License

MIT License - see [LICENSE](LICENSE) for details.
