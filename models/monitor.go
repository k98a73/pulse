package models

import "time"

const (
	MonitorTypeHTTP = "http"
	MonitorTypeTCP  = "tcp"
	MonitorTypeSSL  = "ssl"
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
	// SSLExpiresAt is the certificate expiry seen by the latest successful ssl check.
	SSLExpiresAt *time.Time `json:"ssl_expires_at"`
	// SSLWarnedWithinDays is the tightest warning threshold already reported for the
	// current certificate, or 0 when none has been. A renewal resets it.
	SSLWarnedWithinDays int64     `json:"-" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to"`
}
