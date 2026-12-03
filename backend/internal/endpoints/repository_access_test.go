package endpoints_test

import (
	"errors"
	"testing"

	"confiq/internal/endpoints"
	"confiq/internal/users"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestUngroupedEndpointsAreAccessibleToAllUsers(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	if err := db.AutoMigrate(&endpoints.Endpoint{}, &endpoints.GroupEndpoint{}, &users.User{}); err != nil {
		t.Fatal(err)
	}

	repo := endpoints.NewRepository(db)
	service := endpoints.NewService(repo, nil)
	globalEndpoint := &endpoints.Endpoint{Name: "global", Address: "global.example", Port: 443}
	restrictedEndpoint := &endpoints.Endpoint{Name: "restricted", Address: "restricted.example", Port: 443}
	if err := repo.Create(globalEndpoint); err != nil {
		t.Fatal(err)
	}
	if err := repo.Create(restrictedEndpoint); err != nil {
		t.Fatal(err)
	}
	if err := repo.AddGroupEndpoint(10, restrictedEndpoint.ID); err != nil {
		t.Fatal(err)
	}

	group10 := uint(10)
	group20 := uint(20)
	assignedUser := users.User{Username: "assigned", PasswordHash: "hash", GroupID: &group10}
	otherUser := users.User{Username: "other", PasswordHash: "hash", GroupID: &group20}
	noGroupUser := users.User{Username: "legacy-no-group", PasswordHash: "hash"}
	for _, user := range []*users.User{&assignedUser, &otherUser, &noGroupUser} {
		if err := db.Create(user).Error; err != nil {
			t.Fatal(err)
		}
	}

	for _, test := range []struct {
		name          string
		userID        uint
		wantEndpoints int
	}{
		{name: "matching group", userID: assignedUser.ID, wantEndpoints: 2},
		{name: "different group", userID: otherUser.ID, wantEndpoints: 1},
		{name: "legacy user without group", userID: noGroupUser.ID, wantEndpoints: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := repo.ListForUser(test.userID)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != test.wantEndpoints {
				t.Fatalf("ListForUser() returned %d endpoints, want %d", len(got), test.wantEndpoints)
			}

			if err := repo.ValidateUserEndpoint(test.userID, globalEndpoint.ID); err != nil {
				t.Errorf("global endpoint should be accessible: %v", err)
			}
		})
	}

	if err := repo.ValidateUserEndpoint(otherUser.ID, restrictedEndpoint.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("restricted endpoint access error = %v, want record not found", err)
	}
	if _, err := service.GetForUser(otherUser.ID, restrictedEndpoint.ID, false); !errors.Is(err, endpoints.ErrEndpointNotFound) {
		t.Fatalf("GetForUser() error = %v, want endpoint not found", err)
	}
	if _, err := service.GetForUser(otherUser.ID, restrictedEndpoint.ID, true); err != nil {
		t.Fatalf("admin should be allowed to get restricted endpoint: %v", err)
	}
}
