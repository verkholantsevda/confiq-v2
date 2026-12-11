package users_test

import (
	"testing"
	"time"

	"confiq/internal/audit"
	"confiq/internal/config"
	"confiq/internal/groups"
	"confiq/internal/users"

	"github.com/pquerna/otp/totp"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestTOTPChangesBumpTokenVersionAndWriteAudit(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	if err := db.AutoMigrate(&users.User{}, &audit.AuditLog{}); err != nil {
		t.Fatal(err)
	}

	userRepo := users.NewRepository(db)
	auditService := audit.NewService(audit.NewRepository(db))
	service := users.NewService(
		userRepo,
		groups.NewRepository(db),
		&config.Config{OTPUserEnabled: true, PasswordMinLength: 10},
		auditService,
	)

	user := &users.User{Username: "totp-user", PasswordHash: "hash", ConfigLimit: 1}
	if err := userRepo.Create(user); err != nil {
		t.Fatal(err)
	}

	secret, err := service.CreateTOTP(user.ID)
	if err != nil {
		t.Fatal(err)
	}

	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	enabled, err := service.ConfirmTOTP(user.ID, code)
	if err != nil {
		t.Fatal(err)
	}

	if !enabled.TotpEnabled {
		t.Fatal("totp should be enabled")
	}
	if enabled.TokenVersion != 1 {
		t.Fatalf("token_version after enable = %d, want 1", enabled.TokenVersion)
	}

	disabled, err := service.DisableTOTP(user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if disabled.TotpEnabled {
		t.Fatal("totp should be disabled")
	}
	if disabled.TokenVersion != 2 {
		t.Fatalf("token_version after disable = %d, want 2", disabled.TokenVersion)
	}

	var logs []audit.AuditLog
	if err := db.Where("action LIKE 'totp.%'").Order("id").Find(&logs).Error; err != nil {
		t.Fatal(err)
	}

	wantActions := []string{"totp.setup", "totp.enabled", "totp.disabled"}
	if len(logs) != len(wantActions) {
		t.Fatalf("audit entries = %d, want %d", len(logs), len(wantActions))
	}

	for i, action := range wantActions {
		if logs[i].Action != action {
			t.Fatalf("audit[%d] = %q, want %q", i, logs[i].Action, action)
		}
	}
}
