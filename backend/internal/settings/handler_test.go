package settings_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"confiq/internal/config"
	"confiq/internal/settings"
)

func TestGetReturnsSettings(t *testing.T) {
	handler := settings.NewHandler(&config.Config{
		PasswordMinLength: 12,
		DonateYooMoneyURL: "https://yoomoney.example",
		DonateCloudTipURL: "https://cloudtips.example",
	})

	recorder := httptest.NewRecorder()
	handler.Get(recorder, httptest.NewRequest(http.MethodGet, "/settings", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var body struct {
		PasswordMinLength int    `json:"password_min_length"`
		YooMoneyURL       string `json:"yoomoney_url"`
		CloudTipURL       string `json:"cloudtip_url"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}

	if body.PasswordMinLength != 12 {
		t.Fatalf("password_min_length = %d, want 12", body.PasswordMinLength)
	}
	if body.YooMoneyURL != "https://yoomoney.example" {
		t.Fatalf("yoomoney_url = %q", body.YooMoneyURL)
	}
	if body.CloudTipURL != "https://cloudtips.example" {
		t.Fatalf("cloudtip_url = %q", body.CloudTipURL)
	}
}
