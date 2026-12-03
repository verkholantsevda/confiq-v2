package configs_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"confiq/internal/audit"
	"confiq/internal/configs"
	"confiq/internal/configtypes"
	"confiq/internal/endpoints"
	"confiq/internal/identity"
	"confiq/internal/users"
	"confiq/internal/warp"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type fakeConfigGenerator struct {
	generateCalls int
}

func (g *fakeConfigGenerator) Generate(warp.GenerateRequest) (*warp.Config, error) {
	g.generateCalls++
	return &warp.Config{
		Device:     warp.Device{ID: "test-device", Token: "test-token"},
		PrivateKey: "private-key",
		PublicKey:  "public-key",
		Interface:  warp.Interface{PeerPublicKey: "peer-key", ClientIPv4: "192.0.2.1", ClientIPv6: "2001:db8::1"},
	}, nil
}

func (g *fakeConfigGenerator) DeleteDevice(string, string) error { return nil }

func TestCreateRejectsEndpointOutsideUserGroupsBeforeWARPGeneration(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&users.User{}, &endpoints.Endpoint{}, &endpoints.GroupEndpoint{}, &configtypes.ConfigType{}, &configs.Config{}, &audit.AuditLog{}); err != nil {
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

	generator := &fakeConfigGenerator{}
	service := configs.NewService(
		configs.NewRepository(db),
		userRepo,
		endpointRepo,
		configtypes.NewRepository(db),
		generator,
		audit.NewService(audit.NewRepository(db)),
	)
	requestBody := fmt.Sprintf(`{"name":"blocked","endpoint_id":%d}`, endpoint.ID)
	request := httptest.NewRequest(http.MethodPost, "/api/configs", strings.NewReader(requestBody))
	request = identity.WithClaims(request, &identity.Claims{UserID: user.ID})
	response := httptest.NewRecorder()
	configs.NewHandler(service).Create(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), endpoints.ErrEndpointNotFound.Error()) {
		t.Fatalf("POST restricted endpoint status/body = %d/%q, want 400 with endpoint not found", response.Code, response.Body.String())
	}
	if generator.generateCalls != 0 {
		t.Fatalf("WARP generator was called %d times for denied endpoint", generator.generateCalls)
	}

	memberGroupID := uint(10)
	member := &users.User{Username: "member", PasswordHash: "hash", ConfigLimit: 5, GroupID: &memberGroupID}
	if err := userRepo.Create(member); err != nil {
		t.Fatal(err)
	}
	created, err := service.Create(member.ID, false, configs.CreateConfigRequest{
		Name:       "member-config",
		EndpointID: endpoint.ID,
	})
	if err != nil {
		t.Fatalf("group member should be able to create config: %v", err)
	}
	if created.UserID != member.ID || generator.generateCalls != 1 {
		t.Fatalf("created config user = %d, WARP calls = %d; want user %d, one call", created.UserID, generator.generateCalls, member.ID)
	}
}

func TestCreateRejectsWhenUserHasReachedConfigLimit(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&users.User{}, &endpoints.Endpoint{}, &endpoints.GroupEndpoint{}, &configtypes.ConfigType{}, &configs.Config{}, &audit.AuditLog{}); err != nil {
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
