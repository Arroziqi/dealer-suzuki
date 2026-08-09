package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/httpapi"
	"suzuki-sales/backend/internal/platform/response"
	"suzuki-sales/backend/internal/voucher/application"
	"suzuki-sales/backend/internal/voucher/domain"
)

// Handler HTTP voucher (admin).
type Handler struct {
	svc *application.Service
}

// New membuat voucher Handler.
func New(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

type voucherWrite struct {
	Code       string     `json:"code"`
	PromoID    int64      `json:"promo_id"`
	StartDate  *time.Time `json:"start_date"`
	EndDate    *time.Time `json:"end_date"`
	Status     string     `json:"status"`
	UsageLimit *int       `json:"usage_limit"`
}

// AdminCreate menangani POST /admin/vouchers.
// @Summary      Generate voucher
// @Tags         admin
// @Security     bearerAuth
// @Accept       json
// @Param        body body voucherWrite true "Voucher"
// @Success      201 {object} response.Envelope
// @Failure      409 {object} response.ErrorEnvelope
// @Router       /admin/vouchers [post]
func (h *Handler) AdminCreate(w http.ResponseWriter, r *http.Request) {
	var req voucherWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	if req.PromoID == 0 {
		response.Error(w, errs.NewValidation("promo_id is required", nil))
		return
	}
	id, err := h.svc.Create(r.Context(), &domain.Voucher{
		Code: req.Code, PromoID: req.PromoID, StartDate: req.StartDate, EndDate: req.EndDate,
		Status: domain.VoucherStatus(req.Status), UsageLimit: req.UsageLimit,
	}, "", httpapi.User(r.Context()).ID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

// AdminUpdate menangani PATCH /admin/vouchers/{id}.
// @Summary      Update voucher
// @Tags         admin
// @Security     bearerAuth
// @Param        id path int true "voucher id"
// @Param        body body voucherWrite true "Voucher"
// @Success      200 {object} response.Envelope
// @Router       /admin/vouchers/{id} [patch]
func (h *Handler) AdminUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, errs.NewValidation("invalid id", nil))
		return
	}
	var req voucherWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	if err := h.svc.Update(r.Context(), id, &domain.Voucher{
		StartDate: req.StartDate, EndDate: req.EndDate, Status: domain.VoucherStatus(req.Status), UsageLimit: req.UsageLimit,
	}); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"id": id})
}

// Routes memasang route voucher.
func (h *Handler) Routes(admin chi.Router) {
	admin.Post("/admin/vouchers", h.AdminCreate)
	admin.Patch("/admin/vouchers/{id}", h.AdminUpdate)
}
