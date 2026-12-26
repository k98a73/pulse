package events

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
