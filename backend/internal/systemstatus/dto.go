package systemstatus

type Status struct {
	UptimeSeconds     int64  `json:"uptime_seconds"`
	DatabaseSizeBytes int64  `json:"database_size_bytes"`
	AppVersion        string `json:"app_version"`
}
