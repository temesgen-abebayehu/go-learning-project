package model

import "time"

type AuthenticatedUser struct {
	ID        string
	Role      string
	SessionID string
}

type Session struct {
	ID        string
	UserID    string
	Role      string
	ExpiresAt time.Time
}

type RefreshSession struct {
	ID        string
	SessionID string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
}

type AuthResult struct {
	AccessToken      string
	RefreshToken     string
	TokenType        string
	ExpiresIn        int64
	RefreshExpiresIn int64
	User             User
}
