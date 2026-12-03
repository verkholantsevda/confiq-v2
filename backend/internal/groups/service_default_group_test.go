package groups_test

import (
	"errors"
	"testing"

	"confiq/internal/endpoints"
	"confiq/internal/groups"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestDefaultGroupCannotBeRenamedOrDeleted(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&endpoints.Endpoint{}, &groups.Group{}); err != nil {
		t.Fatal(err)
	}

	defaultGroup := &groups.Group{Name: groups.DefaultGroupName}
	if err := db.Create(defaultGroup).Error; err != nil {
		t.Fatal(err)
	}
	service := groups.NewService(groups.NewRepository(db), endpoints.NewRepository(db), nil)

	if _, err := service.Update(1, defaultGroup.ID, groups.UpdateGroupRequest{Name: "Renamed"}); !errors.Is(err, groups.ErrDefaultGroupProtected) {
		t.Fatalf("Update() error = %v, want protected default group", err)
	}
	if err := service.Delete(1, defaultGroup.ID); !errors.Is(err, groups.ErrDefaultGroupProtected) {
		t.Fatalf("Delete() error = %v, want protected default group", err)
	}
	if _, err := service.Create(1, groups.CreateGroupRequest{Name: "default"}); !errors.Is(err, groups.ErrDefaultGroupProtected) {
		t.Fatalf("Create() error = %v, want reserved default group name", err)
	}
}
