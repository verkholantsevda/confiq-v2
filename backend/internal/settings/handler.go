package settings

import (
	"net/http"

	"confiq/internal/config"
	"confiq/internal/httpx"
)

type Response struct {
	PasswordMinLength int    `json:"password_min_length"`
	DonateYooMoneyURL string `json:"yoomoney_url"`
	DonateCloudTipURL string `json:"cloudtip_url"`
}

type Handler struct {
	passwordMinLength int
	yooMoneyURL       string
	cloudTipURL       string
}

func NewHandler(cfg *config.Config) *Handler {
	return &Handler{
		passwordMinLength: cfg.PasswordMinLength,
		yooMoneyURL:       cfg.DonateYooMoneyURL,
		cloudTipURL:       cfg.DonateCloudTipURL,
	}
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, Response{
		PasswordMinLength: h.passwordMinLength,
		DonateYooMoneyURL: h.yooMoneyURL,
		DonateCloudTipURL: h.cloudTipURL,
	})
}
