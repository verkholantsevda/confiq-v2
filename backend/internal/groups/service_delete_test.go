package groups_test

import (
	"errors"
	"testing"

	"confiq/internal/endpoints"
	"confiq/internal/groups"
	"confiq/internal/users"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestGroupWithUsersCannotBeDeleted(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&endpoints.Endpoint{}, &groups.Group{}, &users.User{}); err != nil {
		t.Fatal(err)
	}

	group := &groups.Group{Name: "Test"}
	if err := db.Create(group).Error; err != nil {
		t.Fatal(err)
	}

	user := &users.User{Username: "user", PasswordHash: "hash", GroupID: &group.ID}
	if err := db.Create(user).Error; err != nil {
		t.Fatal(err)
	}

	service := groups.NewService(groups.NewRepository(db), endpoints.NewRepository(db), nil)

	if err := service.Delete(1, group.ID); !errors.Is(err, groups.ErrGroupHasUsers) {
		t.Fatalf("Delete() error = %v, want group has users", err)
	}

	var count int64
	if err := db.Model(&groups.Group{}).Where("id = ?", group.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("group was deleted despite having users")
	}
}
