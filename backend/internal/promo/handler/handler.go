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
	"suzuki-sales/backend/internal/promo/application"
	"suzuki-sales/backend/internal/promo/domain"
	"suzuki-sales/backend/internal/promo/repository"
)

// Handler HTTP promo.
type Handler struct {
	svc *application.Service
}

// New membuat promo Handler.
func New(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// List menangani GET /promos.
// @Summary      List promos
// @Tags         public
// @Produce      json
// @Param        state query string false "active|scheduled|expired"
// @Success      200 {object} response.Envelope
// @Router       /promos [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	state := r.URL.Query().Get("state")
	items, total, err := h.svc.List(r.Context(), repository.ListParams{State: state, Page: page, Limit: limit})
	if err != nil {
		response.Error(w, err)
		return
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	now := h.svc.Now()
	type dto struct {
		ID         int64            `json:"id"`
		Slug       string           `json:"slug"`
		Title      string           `json:"title"`
		BannerURL  string           `json:"banner_url"`
		Description string          `json:"description"`
		State      domain.PromoState `json:"state"`
		StartDate  *time.Time       `json:"start_date"`
		EndDate    *time.Time       `json:"end_date"`
		CTALabel   string           `json:"cta_label"`
		CTAURL     string           `json:"cta_url"`
	}
	out := make([]dto, 0, len(items))
	for _, p := range items {
		pp := p
		out = append(out, dto{ID: p.ID, Slug: p.Slug, Title: p.Title, BannerURL: p.BannerURL, Description: p.Description, State: pp.State(now), StartDate: p.StartDate, EndDate: p.EndDate, CTALabel: p.CTALabel, CTAURL: p.CTAURL})
	}
	meta := response.Meta{Page: page, Limit: limit, Total: total}
	if limit > 0 {
		meta.TotalPages = (total + limit - 1) / limit
	}
	response.JSONMeta(w, http.StatusOK, out, meta)
}

// GetBySlug menangani GET /promos/{slug}.
// @Summary      Promo detail
// @Tags         public
// @Produce      json
// @Param        slug path string true "promo slug"
// @Success      200 {object} response.Envelope
// @Failure      404 {object} response.ErrorEnvelope
// @Router       /promos/{slug} [get]
func (h *Handler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	pr, carIDs, err := h.svc.GetBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		response.Error(w, err)
		return
	}
	state := pr.State(h.svc.Now())
	response.JSON(w, http.StatusOK, map[string]any{
		"id": pr.ID, "slug": pr.Slug, "title": pr.Title, "banner_url": pr.BannerURL,
		"description": pr.Description, "benefit": pr.Benefit, "terms": pr.Terms,
		"state": state, "start_date": pr.StartDate, "end_date": pr.EndDate,
		"applicable_car_ids": carIDs, "cta_label": pr.CTALabel, "cta_url": pr.CTAURL,
	})
}

type promoWrite struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	BannerURL   string   `json:"banner_url"`
	Benefit     string   `json:"benefit"`
	Terms       string   `json:"terms"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Status      string   `json:"status"`
	CTALabel    string   `json:"cta_label"`
	CTAURL      string   `json:"cta_url"`
	CarIDs      []int64  `json:"applicable_car_ids"`
}

// AdminCreate menangani POST /admin/promos.
// @Summary      Create promo
// @Tags         admin
// @Security     bearerAuth
// @Accept       json
// @Param        body body promoWrite true "Promo"
// @Success      201 {object} response.Envelope
// @Router       /admin/promos [post]
func (h *Handler) AdminCreate(w http.ResponseWriter, r *http.Request) {
	var req promoWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	if req.Title == "" {
		response.Error(w, errs.NewValidation("title is required", nil))
		return
	}
	id, err := h.svc.Create(r.Context(), &domain.Promo{
		Title: req.Title, Description: req.Description, BannerURL: req.BannerURL, Benefit: req.Benefit,
		Terms: req.Terms, StartDate: req.StartDate, EndDate: req.EndDate,
		Status: domain.PromoStatus(req.Status), CTALabel: req.CTALabel, CTAURL: req.CTAURL,
	}, req.CarIDs, httpapi.User(r.Context()).ID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

// AdminUpdate menangani PATCH /admin/promos/{id}.
// @Summary      Update promo
// @Tags         admin
// @Security     bearerAuth
// @Param        id path int true "promo id"
// @Param        body body promoWrite true "Promo"
// @Success      200 {object} response.Envelope
// @Router       /admin/promos/{id} [patch]
func (h *Handler) AdminUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, errs.NewValidation("invalid id", nil))
		return
	}
	var req promoWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	err = h.svc.Update(r.Context(), id, &domain.Promo{
		Title: req.Title, Description: req.Description, BannerURL: req.BannerURL, Benefit: req.Benefit,
		Terms: req.Terms, StartDate: req.StartDate, EndDate: req.EndDate,
		Status: domain.PromoStatus(req.Status), CTALabel: req.CTALabel, CTAURL: req.CTAURL,
	}, httpapi.User(r.Context()).ID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"id": id})
}

// Routes memasang route promo.
func (h *Handler) Routes(r chi.Router, admin chi.Router) {
	r.Get("/promos", h.List)
	r.Get("/promos/{slug}", h.GetBySlug)
	admin.Post("/admin/promos", h.AdminCreate)
	admin.Patch("/admin/promos/{id}", h.AdminUpdate)
}
