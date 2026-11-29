
    package incident

    import "time"

    type Incident struct {
        ID         string     `json:"id"`
        EndpointID string     `json:"endpoint_id"`
        Status     string     `json:"status"`
        StartedAt  time.Time  `json:"started_at"`
        ResolvedAt *time.Time `json:"resolved_at,omitempty"`
    }