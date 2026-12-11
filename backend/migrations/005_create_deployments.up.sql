CREATE TABLE deployments (
    id          UUID PRIMARY KEY,
    project_id  UUID NOT NULL REFERENCES projects(id),
    version     TEXT NOT NULL,
    commit      TEXT NOT NULL,
    environment TEXT DEFAULT 'production',
    deployed_at TIMESTAMPTZ DEFAULT NOW(),
    deployed_by TEXT
);

CREATE INDEX idx_deployments_project_deployed_at
ON deployments (project_id, deployed_at DESC);


