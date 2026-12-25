package models

import "time"

// UptimeDaily is one monitor's check tally for a UTC day, kept after the raw checks are pruned.
type UptimeDaily struct {
	ID         int64     `json:"id"`
	MonitorID  int64     `json:"monitor_id"`
	Date       time.Time `json:"date"`
	OKCount    int64     `json:"ok_count"`
	TotalCount int64     `json:"total_count"`

	Monitor *Monitor `json:"monitor,omitzero" model:"belongs_to"`
}

func (UptimeDaily) TableName() string {
	return "uptime_daily"
}
