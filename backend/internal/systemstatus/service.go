package systemstatus

import (
	"os"
	"time"
)

type Service struct {
	startedAt    time.Time
	databasePath string
	appVersion   string
}

func NewService(startedAt time.Time, databasePath, appVersion string) *Service {
	return &Service{
		startedAt:    startedAt,
		databasePath: databasePath,
		appVersion:   appVersion,
	}
}

func (s *Service) Get() (Status, error) {
	info, err := os.Stat(s.databasePath)
	if err != nil {
		return Status{}, err
	}

	uptime := time.Since(s.startedAt).Seconds()
	if uptime < 0 {
		uptime = 0
	}

	return Status{
		UptimeSeconds:     int64(uptime),
		DatabaseSizeBytes: info.Size(),
		AppVersion:        s.appVersion,
	}, nil
}
