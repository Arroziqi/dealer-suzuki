package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"suzuki-sales/backend/internal/auth/application"
	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/response"
)

// Handler adalah HTTP handler auth.
type Handler struct {
	svc *application.Service
}

// New membuat auth Handler.
func New(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login menangani POST /auth/login.
// @Summary      Login user
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body loginRequest true "Credential"
// @Success      200 {object} response.Envelope
// @Failure      401 {object} response.ErrorEnvelope
// @Router       /auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	if req.Email == "" || req.Password == "" {
		response.Error(w, errs.NewValidation("email and password are required", nil))
		return
	}
	out, err := h.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, out)
}

// Refresh menangani POST /auth/refresh.
// @Summary      Refresh access token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body refreshRequest true "Refresh token"
// @Success      200 {object} response.Envelope
// @Failure      401 {object} response.ErrorEnvelope
// @Router       /auth/refresh [post]
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	out, err := h.svc.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, out)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// Logout menangani POST /auth/logout.
// @Summary      Logout user
// @Tags         auth
// @Accept       json
// @Success      204
// @Router       /auth/logout [post]
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	response.NoContent(w)
}

// Routes memasang route auth.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/auth/login", h.Login)
	r.Post("/auth/refresh", h.Refresh)
	r.Post("/auth/logout", h.Logout)
}
