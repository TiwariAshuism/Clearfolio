package utils

import (
	"errors"
	"slices"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

type JWTManager struct {
	secretKey     string
	issuer        string
	audience      string
	tokenDuration time.Duration
}

type UserClaims struct {
	jwt.RegisteredClaims
	UserID uint64 `json:"user_id"`
}

func NewJWTManager(secretKey, issuer string, tokenDuration time.Duration, audience string) *JWTManager {
	return &JWTManager{
		secretKey:     secretKey,
		issuer:        issuer,
		tokenDuration: tokenDuration,
		audience:      audience,
	}
}

func (m *JWTManager) Generate(userID uint64) (string, int64, error) {
	expiresAt := time.Now().Add(m.tokenDuration)
	rc := jwt.RegisteredClaims{
		Issuer:    m.issuer,
		ExpiresAt: jwt.NewNumericDate(expiresAt),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	if m.audience != "" {
		rc.Audience = jwt.ClaimStrings{m.audience}
	}

	claims := UserClaims{
		RegisteredClaims: rc,
		UserID:           userID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(m.secretKey))
	if err != nil {
		return "", 0, err
	}

	return signedToken, int64(m.tokenDuration.Seconds()), nil
}

func (m *JWTManager) Verify(tokenString string) (*UserClaims, error) {
	claims, err := m.VerifyDetailed(tokenString)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// VerifyDetailed parses and validates the JWT and returns the underlying
// parse/validation error for debugging/telemetry purposes.
//
// Callers that want stable error categories should use Verify instead.
func (m *JWTManager) VerifyDetailed(tokenString string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&UserClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, ErrInvalidToken
			}
			return []byte(m.secretKey), nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*UserClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	if m.audience != "" {
		aud, err := claims.GetAudience()
		if err != nil || !slices.Contains(aud, m.audience) {
			return nil, ErrInvalidToken
		}
	}

	return claims, nil
}
