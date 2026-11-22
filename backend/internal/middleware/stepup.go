package middleware

import (
	"net/http"
	"strings"

	"confiq/internal/auth"
	"confiq/internal/identity"
)

const stepUpTokenHeader = "X-Step-Up-Token"

// RequireStepUp пропускает запрос только при наличии свежего step-up токена,
// выданного после повторного ввода пароля и TOTP. Токен привязан к текущему
// пользователю и версии его токенов.
func RequireStepUp(jwt *auth.JWT) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			current := identity.GetClaims(r)
			if current == nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			token := strings.TrimSpace(r.Header.Get(stepUpTokenHeader))
			if token == "" {
				http.Error(w, "step-up confirmation required", http.StatusForbidden)
				return
			}

			stepClaims, err := jwt.ValidateStepUpToken(token)
			if err != nil ||
				stepClaims.UserID != current.UserID ||
				stepClaims.TokenVersion != current.TokenVersion {
				http.Error(w, "step-up confirmation required", http.StatusForbidden)
				return
			}

			next(w, r)
		})
	}
}
