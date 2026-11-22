package auth

import (
	"time"

	"confiq/internal/identity"

	"github.com/golang-jwt/jwt/v5"
)

const (
	stepUpPurpose = "step_up"
	stepUpTTL     = 5 * time.Minute
)

type JWT struct {
	secret []byte
	expire time.Duration
}

func NewJWT(secret string, expire time.Duration) *JWT {
	return &JWT{
		secret: []byte(secret),
		expire: expire,
	}
}

func (j *JWT) GenerateToken(userID uint, username string, isAdmin bool, tokenVersion uint) (string, error) {
	now := time.Now()

	claims := identity.Claims{
		UserID:       userID,
		Username:     username,
		IsAdmin:      isAdmin,
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   username,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.expire)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(j.secret)
}

// GenerateStepUpToken выпускает короткоживущий токен, который подтверждает,
// что пароль (и TOTP) были введены повторно незадолго до действия.
func (j *JWT) GenerateStepUpToken(userID uint, username string, tokenVersion uint) (string, error) {
	now := time.Now()

	claims := identity.Claims{
		UserID:       userID,
		Username:     username,
		TokenVersion: tokenVersion,
		Purpose:      stepUpPurpose,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   username,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(stepUpTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(j.secret)
}

// ValidateStepUpToken отличает step-up токен от обычного токена доступа:
// последний не принимается как подтверждение чувствительного действия.
func (j *JWT) ValidateStepUpToken(tokenString string) (*identity.Claims, error) {
	claims, err := j.ParseToken(tokenString)
	if err != nil {
		return nil, err
	}

	if claims.Purpose != stepUpPurpose {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}

func (j *JWT) ParseToken(tokenString string) (*identity.Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&identity.Claims{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenSignatureInvalid
			}

			return j.secret, nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*identity.Claims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}

func (j *JWT) ValidateToken(tokenString string) (*identity.Claims, error) {
	return j.ParseToken(tokenString)
}

func (j *JWT) ExpiresIn() time.Duration {
	return j.expire
}
