package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"practice/internal/model"
)

func (h *Handler) Routes() http.Handler {
	router := chi.NewRouter()
	router.Use(recovery(h.log))
	router.Use(logging(h.log))

	router.Get("/health", Health)
	router.Post("/auth/register", h.Register)
	router.Post("/auth/login", h.Login)
	router.Post("/auth/refresh", h.Refresh)

	router.Group(func(protected chi.Router) {
		protected.Use(RequireAuth(h.tokens, h.sessions))
		protected.Post("/auth/logout", h.Logout)

		protected.Get("/users/{id}", h.GetUser)
		protected.Put("/users/{id}", h.UpdateUser)
		protected.Delete("/users/{id}", h.DeleteUser)

		protected.Post("/categories", h.CreateCategory)
		protected.Get("/categories", h.ListCategories)
		protected.Get("/categories/{id}", h.GetCategory)
		protected.Put("/categories/{id}", h.UpdateCategory)
		protected.Delete("/categories/{id}", h.DeleteCategory)

		protected.Post("/transactions", h.CreateTransaction)
		protected.Get("/transactions", h.ListTransactions)
		protected.Get("/transactions/{id}", h.GetTransaction)
		protected.Put("/transactions/{id}", h.UpdateTransaction)
		protected.Delete("/transactions/{id}", h.DeleteTransaction)

		protected.Get("/analytics/summary", h.FinancialSummary)
		protected.Get("/analytics/spending-by-category", h.CategorySpending)
	})

	router.Group(func(admin chi.Router) {
		admin.Use(RequireAuth(h.tokens, h.sessions))
		admin.Use(RequireRole(model.RoleAdmin))
		admin.Get("/users", h.ListUsers)
		admin.Post("/users/promote", h.PromoteUser)
		admin.Post("/users/demote", h.DemoteUser)
	})

	return router
}
