package models

import "time"

const (
	MonitorTypeHTTP = "http"
	MonitorTypeTCP  = "tcp"
)

const (
	MaxTargetLength    = 2048
	MaxIntervalSeconds = 86400
	MaxTimeoutSeconds  = 60
	MaxMonitorsPerTeam = 50
)

type Monitor struct {
	ID              int64      `json:"id"`
	TeamID          int64      `json:"team_id"`
	Name            string     `json:"name"`
	Type            string     `json:"type"`
	Target          string     `json:"target"`
	IntervalSeconds int64      `json:"interval_seconds"`
	TimeoutSeconds  int64      `json:"timeout_seconds"`
	ExpectedStatus  int64      `json:"expected_status"`
	Keyword         *string    `json:"keyword"`
	IsPaused        bool       `json:"is_paused" db:",default"`
	NextCheckAt     *time.Time `json:"next_check_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Team        *Team  `json:"team,omitzero" model:"belongs_to"`
	LatestCheck *Check `json:"latest_check,omitzero" model:"has_one,of_many=max:checked_at"`
}
