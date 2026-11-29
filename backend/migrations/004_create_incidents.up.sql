CREATE TABLE incidents (
    id UUID PRIMARY KEY,
    endpoint_id UUID REFERENCES endpoints(id),
    status TEXT NOT NULL CHECK (status IN ('open', 'investigating', 'resolved')),
    started_at TIMESTAMPTZ DEFAULT NOW(),
    resolved_at TIMESTAMPTZ NULL
);