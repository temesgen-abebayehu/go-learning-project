package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"practice/internal/model"
)

var _ model.IAuthService = (*AuthService)(nil)

type IPasswordHasher interface {
	Hash(string) (string, error)
	Compare(string, string) bool
}

type ITokenManager interface {
	Create(model.User, string) (string, time.Duration, error)
}

type AuthService struct {
	repo       model.IUserRepository
	sessions   model.ISessionStore
	refreshes  model.IRefreshTokenStore
	hasher     IPasswordHasher
	tokens     ITokenManager
	sessionTTL time.Duration
}

func NewAuthService(repo model.IUserRepository, sessions model.ISessionStore, refreshes model.IRefreshTokenStore, hasher IPasswordHasher, tokens ITokenManager, sessionTTL time.Duration) *AuthService {
	return &AuthService{repo: repo, sessions: sessions, refreshes: refreshes, hasher: hasher, tokens: tokens, sessionTTL: sessionTTL}
}

func (s *AuthService) Register(ctx context.Context, name, email, password string, age int) (model.User, error) {
	u := model.User{Name: name, Email: email, Age: age, Role: model.RoleUser}
	normalize(&u)
	if err := validate(u); err != nil {
		return model.User{}, err
	}
	if err := validatePassword(password); err != nil {
		return model.User{}, err
	}
	if err := s.emailAvailable(ctx, u.Email); err != nil {
		return model.User{}, err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return model.User{}, err
	}
	u.PasswordHash = hash
	return s.repo.CreateUser(ctx, u)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (model.AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := s.repo.FindUserByEmail(ctx, email)
	if errors.Is(err, model.ErrUserNotFound) || (err == nil && !s.hasher.Compare(u.PasswordHash, password)) {
		return model.AuthResult{}, model.ErrInvalidCredentials
	}
	if err != nil {
		return model.AuthResult{}, err
	}
	sessionID, err := randomID()
	if err != nil {
		return model.AuthResult{}, err
	}
	refreshToken, err := randomID()
	if err != nil {
		return model.AuthResult{}, err
	}
	refreshHash := hashRefreshToken(refreshToken)
	session := model.Session{ID: sessionID, UserID: u.ID, Role: u.Role, ExpiresAt: time.Now().Add(s.sessionTTL)}
	token, expires, err := s.tokens.Create(u, session.ID)
	if err != nil {
		return model.AuthResult{}, err
	}
	if err := s.sessions.Create(ctx, session, s.sessionTTL); err != nil {
		return model.AuthResult{}, err
	}
	refreshSession := model.RefreshSession{ID: sessionID, SessionID: sessionID, UserID: u.ID, TokenHash: refreshHash, ExpiresAt: session.ExpiresAt}
	if err := s.refreshes.CreateRefreshSession(ctx, refreshSession); err != nil {
		_ = s.sessions.Delete(ctx, sessionID)
		return model.AuthResult{}, err
	}
	return model.AuthResult{AccessToken: token, RefreshToken: refreshToken, TokenType: "Bearer", ExpiresIn: int64(expires.Seconds()), RefreshExpiresIn: int64(s.sessionTTL.Seconds()), User: u}, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (model.AuthResult, error) {
	if refreshToken == "" {
		return model.AuthResult{}, model.ErrUnauthorized
	}
	oldHash := hashRefreshToken(refreshToken)
	oldRefresh, err := s.refreshes.GetActiveRefreshSessionByHash(ctx, oldHash)
	if err != nil {
		return model.AuthResult{}, err
	}
	u, err := s.repo.GetUser(ctx, oldRefresh.UserID)
	if err != nil {
		return model.AuthResult{}, model.ErrUnauthorized
	}
	newSessionID, err := randomID()
	if err != nil {
		return model.AuthResult{}, err
	}
	newRefreshToken, err := randomID()
	if err != nil {
		return model.AuthResult{}, err
	}
	newSession := model.Session{ID: newSessionID, UserID: u.ID, Role: u.Role, ExpiresAt: time.Now().Add(s.sessionTTL)}
	accessToken, expires, err := s.tokens.Create(u, newSession.ID)
	if err != nil {
		return model.AuthResult{}, err
	}
	if err := s.sessions.Create(ctx, newSession, s.sessionTTL); err != nil {
		return model.AuthResult{}, err
	}
	replacement := model.RefreshSession{ID: newSessionID, SessionID: newSessionID, UserID: u.ID, TokenHash: hashRefreshToken(newRefreshToken), ExpiresAt: newSession.ExpiresAt}
	if err := s.refreshes.RotateRefreshSession(ctx, oldHash, replacement); err != nil {
		_ = s.sessions.Delete(ctx, newSessionID)
		return model.AuthResult{}, err
	}
	return model.AuthResult{AccessToken: accessToken, RefreshToken: newRefreshToken, TokenType: "Bearer", ExpiresIn: int64(expires.Seconds()), RefreshExpiresIn: int64(s.sessionTTL.Seconds()), User: u}, nil
}

func (s *AuthService) Logout(ctx context.Context, sessionID string) error {
	if err := s.sessions.Delete(ctx, sessionID); err != nil {
		return err
	}
	return s.refreshes.RevokeRefreshSessionBySessionID(ctx, sessionID)
}

func (s *AuthService) emailAvailable(ctx context.Context, email string) error {
	existing, err := s.repo.FindUserByEmail(ctx, email)
	if errors.Is(err, model.ErrUserNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if existing.ID != "" {
		return fmt.Errorf("%w: %s", model.ErrEmailTaken, email)
	}
	return nil
}

func randomID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func hashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
