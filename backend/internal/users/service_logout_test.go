package users_test

import (
	"testing"

	"confiq/internal/audit"
	"confiq/internal/config"
	"confiq/internal/groups"
	"confiq/internal/users"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestLogoutBumpsTokenVersionAndWritesAudit(t *testing.T) {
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
		&config.Config{PasswordMinLength: 10},
		auditService,
	)

	user := &users.User{
		Username:     "logout-user",
		PasswordHash: "hash",
		ConfigLimit:  1,
		TokenVersion: 3,
	}
	if err := userRepo.Create(user); err != nil {
		t.Fatal(err)
	}

	if err := service.Logout(user.ID); err != nil {
		t.Fatal(err)
	}

	updated, err := userRepo.GetByID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.TokenVersion != 4 {
		t.Fatalf("token_version = %d, want 4", updated.TokenVersion)
	}

	var entry audit.AuditLog
	if err := db.Where("action = ?", "auth.logout").First(&entry).Error; err != nil {
		t.Fatal(err)
	}
	if entry.UserID == nil || *entry.UserID != user.ID {
		t.Fatalf("audit user_id = %v, want %d", entry.UserID, user.ID)
	}
}
