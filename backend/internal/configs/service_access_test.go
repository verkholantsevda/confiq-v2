package configs_test

import (
	"errors"
	"testing"

	"confiq/internal/configs"
	"confiq/internal/configtypes"
	"confiq/internal/endpoints"
	"confiq/internal/users"
	"confiq/internal/warp"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestCreateRejectsEndpointOutsideUserGroupsBeforeWARPGeneration(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&users.User{}, &endpoints.Endpoint{}, &endpoints.GroupEndpoint{}, &configtypes.ConfigType{}, &configs.Config{}); err != nil {
		t.Fatal(err)
	}

	userRepo := users.NewRepository(db)
	endpointRepo := endpoints.NewRepository(db)
	userGroupID := uint(20)
	user := &users.User{Username: "user", PasswordHash: "hash", ConfigLimit: 5, GroupID: &userGroupID}
	if err := userRepo.Create(user); err != nil {
		t.Fatal(err)
	}

	endpoint := &endpoints.Endpoint{Name: "restricted", Address: "restricted.example", Port: 443}
	if err := endpointRepo.Create(endpoint); err != nil {
		t.Fatal(err)
	}
	if err := endpointRepo.AddGroupEndpoint(10, endpoint.ID); err != nil {
		t.Fatal(err)
	}

	service := configs.NewService(
		configs.NewRepository(db),
		userRepo,
		endpointRepo,
		configtypes.NewRepository(db),
		warp.NewGenerator(),
		nil,
	)
	_, err = service.Create(user.ID, false, configs.CreateConfigRequest{EndpointID: endpoint.ID})
	if !errors.Is(err, endpoints.ErrEndpointNotFound) {
		t.Fatalf("Create() error = %v, want endpoint not found", err)
	}
}

func TestCreateRejectsWhenUserHasReachedConfigLimit(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&users.User{}, &endpoints.Endpoint{}, &endpoints.GroupEndpoint{}, &configtypes.ConfigType{}, &configs.Config{}); err != nil {
		t.Fatal(err)
	}

	user := &users.User{Username: "limited", PasswordHash: "hash", ConfigLimit: 1}
	if err := db.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	endpoint := &endpoints.Endpoint{Name: "public", Address: "public.example", Port: 443}
	if err := db.Create(endpoint).Error; err != nil {
		t.Fatal(err)
	}
	existing := &configs.Config{
		Name: "existing", UserID: user.ID, EndpointID: endpoint.ID,
		CloudflareID: "device-1", CloudflareToken: "token-1",
		PrivateKey: "private", PublicKey: "public", PeerPublicKey: "peer",
		ClientIPv4: "192.0.2.1", ClientIPv6: "2001:db8::1", ConfigContent: "config",
	}
	if err := db.Create(existing).Error; err != nil {
		t.Fatal(err)
	}

	configRepo := configs.NewRepository(db)
	service := configs.NewService(
		configRepo,
		users.NewRepository(db),
		endpoints.NewRepository(db),
		configtypes.NewRepository(db),
		warp.NewGenerator(),
		nil,
	)
	_, err = service.Create(user.ID, false, configs.CreateConfigRequest{EndpointID: endpoint.ID})
	if !errors.Is(err, configs.ErrConfigLimitReached) {
		t.Fatalf("Create() error = %v, want config limit reached", err)
	}

	candidate := &configs.Config{
		Name: "candidate", UserID: user.ID, EndpointID: endpoint.ID,
		CloudflareID: "device-2", CloudflareToken: "token-2",
		PrivateKey: "private", PublicKey: "public", PeerPublicKey: "peer",
		ClientIPv4: "192.0.2.2", ClientIPv6: "2001:db8::2", ConfigContent: "config",
	}
	if err := configRepo.CreateIfBelowLimit(candidate, user.ConfigLimit); !errors.Is(err, configs.ErrConfigLimitReached) {
		t.Fatalf("CreateIfBelowLimit() error = %v, want config limit reached", err)
	}
}
