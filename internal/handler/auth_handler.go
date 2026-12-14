package handler

import (
	"net/http"

	"practice/internal/dto"
	"practice/internal/model"
)

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if h.auth == nil {
		writeError(w, http.StatusNotImplemented, "authentication is not configured")
		return
	}
	req, err := decode[dto.RegisterRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}
	u, err := h.auth.Register(r.Context(), req.Name, req.Email, req.Password, req.Age)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.NewUserResponse(u))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if h.auth == nil {
		writeError(w, http.StatusNotImplemented, "authentication is not configured")
		return
	}
	req, err := decode[dto.LoginRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}
	result, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, authResponse(result))
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	if h.auth == nil {
		writeError(w, http.StatusNotImplemented, "authentication is not configured")
		return
	}
	req, err := decode[dto.RefreshRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}
	result, err := h.auth.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, authResponse(result))
}

func authResponse(result model.AuthResult) dto.AuthResponse {
	return dto.AuthResponse{AccessToken: result.AccessToken, RefreshToken: result.RefreshToken, TokenType: result.TokenType, ExpiresIn: result.ExpiresIn, RefreshExpiresIn: result.RefreshExpiresIn, User: dto.NewUserResponse(result.User)}
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if h.auth == nil {
		writeError(w, http.StatusNotImplemented, "authentication is not configured")
		return
	}
	identity, ok := identityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if err := h.auth.Logout(r.Context(), identity.SessionID); err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
