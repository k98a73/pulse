package events

import (
	"fmt"
	"time"

	"go.laravel.com/broadcast"
)

// MonitorChecked tells a team's dashboards that a monitor has a new check result.
// It is dispatched after the check and any incident change are committed, so a
// reload triggered by it shows the incident too.
type MonitorChecked struct {
	MonitorID int64 `json:"monitor_id"`
	TeamID    int64 `json:"-"`
	Ok        bool  `json:"ok"`
}

func (e MonitorChecked) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{TeamChannel(e.TeamID)}
}

// BroadcastNow publishes at once. The database queue drains once a minute, which
// would delay a dashboard's live update by up to that long.
func (MonitorChecked) BroadcastNow() bool {
	return true
}

// TeamChannel is the private channel a team's dashboards subscribe to. routes/channels.go authorizes it.
func TeamChannel(teamID int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("teams.%d", teamID))
}

// MonitorDown is dispatched when a monitor's incident opens.
type MonitorDown struct {
	MonitorID  int64
	IncidentID int64
}

// MonitorRecovered is dispatched when a monitor's open incident resolves.
type MonitorRecovered struct {
	MonitorID  int64
	IncidentID int64
}

type SSLExpiringSoon struct {
	MonitorID int64
	TeamID    int64
	ExpiresAt time.Time
	DaysLeft  int64
}

// SSLCheckFailed is dispatched when an ssl check fails right after a passing one, or as the first check.
type SSLCheckFailed struct {
	MonitorID int64
	TeamID    int64
	Expired   bool
}

// SSLCheckRecovered is dispatched when an ssl check passes right after a failed one.
type SSLCheckRecovered struct {
	MonitorID int64
	TeamID    int64
}
