package models

import "time"

// An incident is open from the second consecutive failed check until a check succeeds.
type Incident struct {
	ID         int64      `json:"id"`
	MonitorID  int64      `json:"monitor_id"`
	StartedAt  time.Time  `json:"started_at"`
	ResolvedAt *time.Time `json:"resolved_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Monitor *Monitor `json:"monitor,omitzero" model:"belongs_to"`
}
