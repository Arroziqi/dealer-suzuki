package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"suzuki-sales/backend/internal/car/domain"
	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/response"
	"suzuki-sales/backend/internal/variant/application"
)

// Handler HTTP variant (admin).
type Handler struct {
	svc *application.VariantService
}

// New membuat variant Handler.
func New(svc *application.VariantService) *Handler {
	return &Handler{svc: svc}
}

type variantWrite struct {
	CarID        int64          `json:"car_id"`
	Name         string         `json:"name"`
	Price        int64          `json:"price"`
	Transmission string         `json:"transmission"`
	Color        string         `json:"color"`
	Specs        map[string]any `json:"specs"`
}

// Create menangani POST /admin/variants.
// @Summary      Create variant
// @Tags         admin
// @Security     bearerAuth
// @Accept       json
// @Param        body body variantWrite true "Variant"
// @Success      201 {object} response.Envelope
// @Router       /admin/variants [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req variantWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	if req.CarID == 0 || req.Name == "" || req.Price == 0 {
		response.Error(w, errs.NewValidation("car_id, name, price are required", nil))
		return
	}
	id, err := h.svc.Create(r.Context(), &domain.Variant{
		CarID: req.CarID, Name: req.Name, Price: req.Price,
		Transmission: req.Transmission, Color: req.Color, Specs: req.Specs,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

// Update menangani PATCH /admin/variants/{id}.
// @Summary      Update variant
// @Tags         admin
// @Security     bearerAuth
// @Param        id path int true "variant id"
// @Param        body body variantWrite true "Variant"
// @Success      200 {object} response.Envelope
// @Router       /admin/variants/{id} [patch]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, errs.NewValidation("invalid id", nil))
		return
	}
	var req variantWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	if err := h.svc.Update(r.Context(), id, &domain.Variant{
		Name: req.Name, Price: req.Price, Transmission: req.Transmission, Color: req.Color, Specs: req.Specs,
	}); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"id": id})
}

// Routes memasang route variant.
func (h *Handler) Routes(admin chi.Router) {
	admin.Post("/admin/variants", h.Create)
	admin.Patch("/admin/variants/{id}", h.Update)
}
