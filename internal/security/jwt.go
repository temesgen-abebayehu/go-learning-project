package security

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"practice/internal/model"
)

type TokenManager struct {
	secret     []byte
	issuer     string
	expiration time.Duration
}

func NewTokenManager(secret, issuer string, expiration time.Duration) *TokenManager {
	return &TokenManager{secret: []byte(secret), issuer: issuer, expiration: expiration}
}

func (m *TokenManager) Create(user model.User, sessionID string) (string, time.Duration, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": user.ID, "role": user.Role, "sid": sessionID,
		"iss": m.issuer, "iat": now.Unix(), "exp": now.Add(m.expiration).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	value, err := token.SignedString(m.secret)
	return value, m.expiration, err
}

func (m *TokenManager) Parse(value string) (model.AuthenticatedUser, error) {
	token, err := jwt.Parse(value, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer))
	if err != nil || !token.Valid {
		return model.AuthenticatedUser{}, model.ErrUnauthorized
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return model.AuthenticatedUser{}, model.ErrUnauthorized
	}
	id, okID := claims["sub"].(string)
	role, okRole := claims["role"].(string)
	sid, okSID := claims["sid"].(string)
	if !okID || !okRole || !okSID || id == "" || sid == "" {
		return model.AuthenticatedUser{}, model.ErrUnauthorized
	}
	return model.AuthenticatedUser{ID: id, Role: role, SessionID: sid}, nil
}
