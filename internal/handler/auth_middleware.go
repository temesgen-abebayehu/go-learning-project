package handler

import (
	"context"
	"net/http"
	"strings"

	"practice/internal/model"
	"practice/internal/security"
)

type identityContextKey struct{}

func RequireAuth(tokens *security.TokenManager, sessions model.ISessionStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if tokens == nil || sessions == nil {
				writeError(w, http.StatusNotImplemented, "authentication is not configured")
				return
			}
			parts := strings.Fields(r.Header.Get("Authorization"))
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				writeError(w, http.StatusUnauthorized, "authentication required")
				return
			}
			identity, err := tokens.Parse(parts[1])
			if err != nil {
				writeError(w, http.StatusUnauthorized, "invalid authentication token")
				return
			}
			session, err := sessions.Get(r.Context(), identity.SessionID)
			if err != nil || session.UserID != identity.ID {
				writeError(w, http.StatusUnauthorized, "invalid authentication session")
				return
			}
			identity.Role = session.Role
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityContextKey{}, identity)))
		})
	}
}

func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identity, ok := identityFromContext(r.Context())
			if !ok {
				writeError(w, http.StatusUnauthorized, "authentication required")
				return
			}
			if identity.Role != role {
				writeError(w, http.StatusForbidden, "insufficient permissions")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func identityFromContext(ctx context.Context) (model.AuthenticatedUser, bool) {
	v, ok := ctx.Value(identityContextKey{}).(model.AuthenticatedUser)
	return v, ok
}
