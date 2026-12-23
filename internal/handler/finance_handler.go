package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"practice/internal/dto"
	"practice/internal/model"
)

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	request, err := decode[dto.CategoryRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}
	category, err := h.categorySvc.CreateCategory(r.Context(), identity.ID, request.ToModel())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.NewCategoryResponse(category))
}

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	categories, err := h.categorySvc.ListCategories(r.Context(), identity.ID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	responses := make([]dto.CategoryResponse, 0, len(categories))
	for _, category := range categories {
		responses = append(responses, dto.NewCategoryResponse(category))
	}
	writeJSON(w, http.StatusOK, responses)
}

func (h *Handler) GetCategory(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	category, err := h.categorySvc.GetCategory(r.Context(), identity.ID, chi.URLParam(r, "id"))
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewCategoryResponse(category))
}

func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	request, err := decode[dto.CategoryRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}
	category := request.ToModel()
	category.ID = chi.URLParam(r, "id")
	updated, err := h.categorySvc.UpdateCategory(r.Context(), identity.ID, category)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewCategoryResponse(updated))
}

func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if err := h.categorySvc.DeleteCategory(r.Context(), identity.ID, chi.URLParam(r, "id")); err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	request, err := decode[dto.TransactionRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}
	transaction, err := h.transactionSvc.CreateTransaction(r.Context(), identity.ID, request.ToModel())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.NewTransactionResponse(transaction))
}

func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	query, err := parseTransactionListQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	page, err := h.transactionSvc.ListTransactions(r.Context(), identity.ID, query)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewTransactionPageResponse(page))
}

func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	transaction, err := h.transactionSvc.GetTransaction(r.Context(), identity.ID, chi.URLParam(r, "id"))
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewTransactionResponse(transaction))
}

func (h *Handler) UpdateTransaction(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	request, err := decode[dto.TransactionRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}
	transaction := request.ToModel()
	transaction.ID = chi.URLParam(r, "id")
	updated, err := h.transactionSvc.UpdateTransaction(r.Context(), identity.ID, transaction)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewTransactionResponse(updated))
}

func (h *Handler) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if err := h.transactionSvc.DeleteTransaction(r.Context(), identity.ID, chi.URLParam(r, "id")); err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) FinancialSummary(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	from, to, err := parseFinanceDateRange(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	summary, err := h.analyticsSvc.GetFinancialSummary(r.Context(), identity.ID, from, to)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewFinancialSummaryResponse(summary))
}

func (h *Handler) CategorySpending(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	from, to, err := parseFinanceDateRange(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	spending, err := h.analyticsSvc.GetCategorySpending(r.Context(), identity.ID, from, to)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewCategorySpendingResponses(spending))
}

func parseTransactionListQuery(r *http.Request) (model.TransactionListQuery, error) {
	q := r.URL.Query()
	from, to, err := parseFinanceDateRange(r)
	if err != nil {
		return model.TransactionListQuery{}, err
	}
	page := 1
	pageSize := 20
	if value := q.Get("page"); value != "" {
		if _, err := fmt.Sscanf(value, "%d", &page); err != nil || page < 1 {
			return model.TransactionListQuery{}, fmt.Errorf("page must be a positive integer")
		}
	}
	if value := q.Get("page_size"); value != "" {
		if _, err := fmt.Sscanf(value, "%d", &pageSize); err != nil || pageSize < 1 || pageSize > 100 {
			return model.TransactionListQuery{}, fmt.Errorf("page_size must be between 1 and 100")
		}
	}
	sort := q.Get("sort")
	if sort == "" {
		sort = "occurred_at"
	}
	order := q.Get("order")
	if order == "" {
		order = "desc"
	}
	return model.TransactionListQuery{
		From:       from,
		To:         to,
		CategoryID: q.Get("category_id"),
		Type:       model.TransactionType(q.Get("type")),
		Page:       page,
		PageSize:   pageSize,
		Sort:       sort,
		Order:      order,
	}, nil
}

func parseFinanceDateRange(r *http.Request) (time.Time, time.Time, error) {
	from, err := parseFinanceDate(r.URL.Query().Get("from"))
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("from must be RFC3339 or YYYY-MM-DD")
	}
	to, err := parseFinanceDate(r.URL.Query().Get("to"))
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("to must be RFC3339 or YYYY-MM-DD")
	}
	return from, to, nil
}

func parseFinanceDate(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed, nil
	}
	return time.Parse("2006-01-02", value)
}
