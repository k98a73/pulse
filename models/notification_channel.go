package models

import "time"

const NotificationChannelTypeSlack = "slack"

// A notification channel sends a team's incident notifications to one destination.
// For slack, Target is the Incoming Webhook URL, which is a secret, so it is never rendered.
type NotificationChannel struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	Type      string    `json:"type"`
	Target    string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to"`
}
