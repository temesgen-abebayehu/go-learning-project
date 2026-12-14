package handler

import (
	"net/http"

	"practice/internal/model"
)

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", Health)
	mux.HandleFunc("POST /auth/register", h.Register)
	mux.HandleFunc("POST /auth/login", h.Login)
	mux.HandleFunc("POST /auth/refresh", h.Refresh)
	mux.Handle("POST /auth/logout", RequireAuth(h.tokens, h.sessions, http.HandlerFunc(h.Logout)))
	register := func(pattern string, fn http.HandlerFunc) {
		mux.Handle(pattern, RequireAuth(h.tokens, h.sessions, fn))
	}
	admin := func(pattern string, fn http.HandlerFunc) {
		mux.Handle(pattern, RequireAuth(h.tokens, h.sessions, RequireRole(model.RoleAdmin, fn)))
	}
	admin("GET /users", h.ListUsers)
	admin("POST /users/promote", h.PromoteUser)
	admin("POST /users/demote", h.DemoteUser)
	register("GET /users/{id}", h.GetUser)
	register("PUT /users/{id}", h.UpdateUser)
	register("DELETE /users/{id}", h.DeleteUser)

	return recovery(h.log, logging(h.log, mux))
}
