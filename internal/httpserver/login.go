package httpserver

import (
	"context"
	"errors"
	"mime"
	"net/http"

	"robloxkit/internal/dashboardauth"
	"robloxkit/internal/session"
)

type DashboardLogin interface {
	Authenticate(ctx context.Context, email, password string) (string, error)
	Register(ctx context.Context, email, password string) (string, error)
}

type loginHandler struct {
	auth     DashboardLogin
	sessions *session.Service
	origin   string
}

func (h *loginHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Header.Get("Origin") != h.origin || !validCSRFPair(r) {
		writeAPIError(w, http.StatusForbidden, "invalid login request")
		return
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeAPIError(w, http.StatusUnsupportedMediaType, "JSON required")
		return
	}
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if !decodeMutationBody(w, r, &input) {
		return
	}
	var userID string
	if r.URL.Path == "/api/v1/auth/register" {
		userID, err = h.auth.Register(r.Context(), input.Email, input.Password)
	} else {
		userID, err = h.auth.Authenticate(r.Context(), input.Email, input.Password)
	}
	if errors.Is(err, dashboardauth.ErrInvalid) {
		writeAPIError(w, http.StatusBadRequest, "Use a valid email and a password of at least 12 characters")
		return
	}
	if errors.Is(err, dashboardauth.ErrExists) {
		writeAPIError(w, http.StatusConflict, "Account already exists")
		return
	}
	if errors.Is(err, dashboardauth.ErrDenied) {
		writeAPIError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "login unavailable")
		return
	}
	plain, _, err := h.sessions.Create(r.Context(), userID)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "login unavailable")
		return
	}
	http.SetCookie(w, session.Cookie(plain, 0))
	w.WriteHeader(http.StatusNoContent)
}
