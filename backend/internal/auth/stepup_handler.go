package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"confiq/internal/audit"
	"confiq/internal/httpx"
	"confiq/internal/identity"
	"confiq/internal/ratelimit"
)

type StepUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	TOTPCode string `json:"totp_code"`
}

type StepUpResponse struct {
	Token string `json:"token"`
}

type StepUpHandler struct {
	service *Service
	jwt     *JWT
	guard   *ratelimit.LoginGuard
	audit   *audit.Service
}

func NewStepUpHandler(
	service *Service,
	jwt *JWT,
	guard *ratelimit.LoginGuard,
	auditService *audit.Service,
) *StepUpHandler {
	return &StepUpHandler{
		service: service,
		jwt:     jwt,
		guard:   guard,
		audit:   auditService,
	}
}

func (h *StepUpHandler) StepUp(w http.ResponseWriter, r *http.Request) {
	var req StepUpRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.BadRequest(w, httpx.ErrInvalidJSON)
		return
	}

	claims := identity.GetClaims(r)
	if claims == nil {
		httpx.Unauthorized(w)
		return
	}

	// Подтверждать можно только свою учётку: step-up не должен повышать
	// права украденного токена паролем другого пользователя.
	if !strings.EqualFold(strings.TrimSpace(req.Username), claims.Username) {
		h.logFailure("auth.stepup_failed", claims.Username, clientIP(r))
		httpx.Unauthorized(w)
		return
	}

	ip := clientIP(r)

	if allowed, retryAfter := h.guard.Check(claims.Username, ip); !allowed {
		h.logFailure("auth.stepup_rate_limited", claims.Username, ip)
		w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())+1))
		httpx.Error(w, http.StatusTooManyRequests, "too many requests")
		return
	}

	if err := h.service.Verify(claims.Username, req.Password, req.TOTPCode); err != nil {
		totpFailure := errors.Is(err, ErrTOTPRequired) || errors.Is(err, ErrInvalidTOTP)
		h.guard.Fail(claims.Username, ip, totpFailure)

		if totpFailure {
			h.logFailure("auth.stepup_totp_failed", claims.Username, ip)
		} else {
			h.logFailure("auth.stepup_failed", claims.Username, ip)
		}

		httpx.Unauthorized(w)
		return
	}

	h.guard.Success(claims.Username, ip)

	token, err := h.jwt.GenerateStepUpToken(claims.UserID, claims.Username, claims.TokenVersion)
	if err != nil {
		httpx.InternalServerError(w, err)
		return
	}

	httpx.OK(w, StepUpResponse{Token: token})
}

func (h *StepUpHandler) logFailure(action, username, ip string) {
	if h.audit == nil {
		return
	}

	if err := h.audit.Log(
		nil,
		action,
		"user",
		nil,
		fmt.Sprintf("%s (IP: %s)", username, ip),
	); err != nil {
		slog.Error("failed to write step-up audit log", "error", err)
	}
}
