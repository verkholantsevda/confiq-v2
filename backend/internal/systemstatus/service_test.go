package systemstatus

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGetReturnsUptimeDatabaseSizeAndVersion(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "confiq.db")
	if err := os.WriteFile(databasePath, []byte("sqlite"), 0600); err != nil {
		t.Fatal(err)
	}

	service := NewService(time.Now().Add(-75*time.Second), databasePath, "0.1.0")
	status, err := service.Get()
	if err != nil {
		t.Fatal(err)
	}
	if status.UptimeSeconds < 75 {
		t.Errorf("uptime = %d, want at least 75 seconds", status.UptimeSeconds)
	}
	if status.DatabaseSizeBytes != int64(len("sqlite")) {
		t.Errorf("database size = %d, want %d", status.DatabaseSizeBytes, len("sqlite"))
	}
	if status.AppVersion != "0.1.0" {
		t.Errorf("app version = %q, want %q", status.AppVersion, "0.1.0")
	}
}
