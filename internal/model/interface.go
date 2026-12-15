package model

import (
	"context"
	"time"
)

type IUserRepository interface {
	CreateUser(ctx context.Context, u User) (User, error)
	ListUsersPage(ctx context.Context, query UserListQuery) (UserPage, error)
	GetUser(ctx context.Context, id string) (User, error)
	FindUserByEmail(ctx context.Context, email string) (User, error)
	UpdateUser(ctx context.Context, id string, u User) (User, error)
	DeleteUser(ctx context.Context, id string) error
	UpdateUserRole(ctx context.Context, id, role string) (User, error)
}

type IUserService interface {
	List(ctx context.Context, query UserListQuery, actor AuthenticatedUser) (UserPage, error)
	Get(ctx context.Context, id string, actor AuthenticatedUser) (User, error)
	Update(ctx context.Context, id string, u User, actor AuthenticatedUser) (User, error)
	Delete(ctx context.Context, id string, actor AuthenticatedUser) error
	Promote(ctx context.Context, id string, actor AuthenticatedUser) (User, error)
	Demote(ctx context.Context, id string, actor AuthenticatedUser) (User, error)
}

type ISessionStore interface {
	Create(ctx context.Context, session Session, ttl time.Duration) error
	Get(ctx context.Context, id string) (Session, error)
	Delete(ctx context.Context, id string) error
	DeleteByUserID(ctx context.Context, userID string) error
}

type IRefreshTokenStore interface {
	CreateRefreshSession(ctx context.Context, session RefreshSession) error
	GetActiveRefreshSessionByHash(ctx context.Context, tokenHash string) (RefreshSession, error)
	RotateRefreshSession(ctx context.Context, oldHash string, replacement RefreshSession) error
	RevokeRefreshSessionBySessionID(ctx context.Context, sessionID string) error
}

type IAuthService interface {
	Register(ctx context.Context, name, email, password string, age int) (User, error)
	Login(ctx context.Context, email, password string) (AuthResult, error)
	Refresh(ctx context.Context, refreshToken string) (AuthResult, error)
	Logout(ctx context.Context, sessionID string) error
}
