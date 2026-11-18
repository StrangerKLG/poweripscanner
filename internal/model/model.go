package model

import "time"

type Status string

const (
	StatusOnline  Status = "online"
	StatusOffline Status = "offline"
	StatusUnknown Status = "unknown"
)

type Host struct {
	IP       string `json:"ip"`
	Status   Status `json:"status"`
	Hostname string `json:"hostname,omitempty"`
	MAC      string `json:"mac,omitempty"`
	OpenTCP  []int  `json:"open_tcp,omitempty"`
	Latency  int64  `json:"latency_ms,omitempty"`
	Selected bool   `json:"selected,omitempty"`
	Error    string `json:"error,omitempty"`
}

type Snapshot struct {
	ID        string    `json:"id"`
	Network   string    `json:"network"`
	StartedAt time.Time `json:"started_at"`
	EndedAt   time.Time `json:"ended_at"`
	Hosts     []Host    `json:"hosts"`
}

type Diff struct {
	Appeared    []Host `json:"appeared"`
	Disappeared []Host `json:"disappeared"`
	Changed     []Host `json:"changed"`
}
