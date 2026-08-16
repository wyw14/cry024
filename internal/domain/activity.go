package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	ServiceDeskID string         `json:"serviceDesk_id"`
	ActorID     string         `json:"actor_id"`
	ServiceApplicationID      string         `json:"serviceApplication_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	ServiceDeskID string         `json:"serviceDesk_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	ServiceDesks    int            `json:"active_serviceDesks"`
	Published     int            `json:"published_serviceApplications"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisibleServiceApplications  int            `json:"visible_serviceApplications"`
	PrivateHidden int            `json:"-"`
}
