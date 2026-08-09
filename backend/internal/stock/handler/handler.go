package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"suzuki-sales/backend/internal/car/domain"
	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/httpapi"
	"suzuki-sales/backend/internal/platform/response"
	"suzuki-sales/backend/internal/stock/application"
)

// Handler HTTP stock (admin).
type Handler struct {
	svc *application.StockService
}

// New membuat stock Handler.
func New(svc *application.StockService) *Handler {
	return &Handler{svc: svc}
}

type stockUpdate struct {
	Status   string `json:"status"`
	Quantity *int   `json:"quantity"`
}

// Update menangani PATCH /admin/stock/{id}.
// @Summary      Update stock status
// @Tags         admin
// @Security     bearerAuth
// @Accept       json
// @Param        id path int true "variant id"
// @Param        body body stockUpdate true "Stock"
// @Success      200 {object} response.Envelope
// @Router       /admin/stock/{id} [patch]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, errs.NewValidation("invalid id", nil))
		return
	}
	var req stockUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	if err := h.svc.Update(r.Context(), id, domain.AvailabilityStatus(req.Status), req.Quantity, httpapi.User(r.Context()).ID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"variant_id": id})
}

// Routes memasang route stock.
func (h *Handler) Routes(admin chi.Router) {
	admin.Patch("/admin/stock/{id}", h.Update)
}
