package models

import "time"

type Check struct {
	ID         int64     `json:"id"`
	MonitorID  int64     `json:"monitor_id"`
	CheckedAt  time.Time `json:"checked_at"`
	Ok         bool      `json:"ok"`
	StatusCode *int64    `json:"status_code"`
	LatencyMS  int64     `json:"latency_ms"`
	Error      *string   `json:"error"`
	Target     *string   `json:"target"`
	// The monitor's type when the check ran. Checks saved before this column existed have none.
	MonitorType *string   `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Monitor *Monitor `json:"monitor,omitzero" model:"belongs_to"`
}
