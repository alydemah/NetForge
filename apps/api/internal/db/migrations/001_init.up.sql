-- NetForge initial schema

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Firewall connections
CREATE TABLE firewalls (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(200) NOT NULL,
    hostname        VARCHAR(500) NOT NULL,
    api_url         VARCHAR(500) NOT NULL,
    api_key         VARCHAR(200) NOT NULL,
    api_secret      VARCHAR(200) NOT NULL,
    firewall_type   VARCHAR(20) NOT NULL DEFAULT 'opnsense',
    verify_tls      BOOLEAN DEFAULT true,
    poll_interval   INTEGER DEFAULT 30,
    status          VARCHAR(20) DEFAULT 'unknown',
    last_sync_at    TIMESTAMPTZ,
    last_error      TEXT,
    metadata        JSONB DEFAULT '{}',
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- Topology snapshots
CREATE TABLE topology_snapshots (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firewall_id     UUID NOT NULL REFERENCES firewalls(id) ON DELETE CASCADE,
    graph           JSONB NOT NULL,
    summary         JSONB DEFAULT '{}',
    node_positions  JSONB DEFAULT '{}',
    label           VARCHAR(200),
    auto_saved      BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_snapshots_firewall_id ON topology_snapshots(firewall_id);
CREATE INDEX idx_snapshots_created_at ON topology_snapshots(created_at DESC);

-- Firewall rule change history
CREATE TABLE rule_changes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firewall_id     UUID NOT NULL REFERENCES firewalls(id) ON DELETE CASCADE,
    action          VARCHAR(20) NOT NULL,
    rule_data       JSONB NOT NULL,
    previous_data   JSONB,
    simulation_id   VARCHAR(100),
    applied         BOOLEAN DEFAULT false,
    applied_at      TIMESTAMPTZ,
    applied_by      VARCHAR(200),
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_rule_changes_firewall_id ON rule_changes(firewall_id);

-- Interface metrics (time series)
CREATE TABLE interface_metrics (
    id              BIGSERIAL PRIMARY KEY,
    firewall_id     UUID NOT NULL REFERENCES firewalls(id) ON DELETE CASCADE,
    interface_name  VARCHAR(100) NOT NULL,
    bytes_in        BIGINT DEFAULT 0,
    bytes_out       BIGINT DEFAULT 0,
    packets_in      BIGINT DEFAULT 0,
    packets_out     BIGINT DEFAULT 0,
    errors_in       INTEGER DEFAULT 0,
    errors_out      INTEGER DEFAULT 0,
    recorded_at     TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_metrics_firewall_iface ON interface_metrics(firewall_id, interface_name);
CREATE INDEX idx_metrics_recorded_at ON interface_metrics(recorded_at DESC);
