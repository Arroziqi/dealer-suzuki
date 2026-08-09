package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"suzuki-sales/backend/internal/car/application"
	"suzuki-sales/backend/internal/car/domain"
	"suzuki-sales/backend/internal/car/repository"
	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/httpapi"
	"suzuki-sales/backend/internal/platform/response"
)

// Handler HTTP car.
type Handler struct {
	svc *application.Service
}

// New membuat car Handler.
func New(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// List menangani GET /cars.
// @Summary      List cars
// @Tags         public
// @Produce      json
// @Param        page query int false "page" default(1)
// @Param        limit query int false "limit" default(20)
// @Success      200 {object} response.Envelope
// @Router       /cars [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	params := repository.ListParams{
		Category: r.URL.Query().Get("category"),
		Page:     page,
		Limit:    limit,
	}
	items, total, err := h.svc.List(r.Context(), params)
	if err != nil {
		response.Error(w, err)
		return
	}
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 {
		params.Limit = 20
	}
	meta := response.Meta{
		Page:  params.Page,
		Limit: params.Limit,
		Total: total,
	}
	if params.Limit > 0 {
		meta.TotalPages = (total + params.Limit - 1) / params.Limit
	}
	response.JSONMeta(w, http.StatusOK, items, meta)
}

// GetBySlug menangani GET /cars/{slug}.
// @Summary      Car detail
// @Tags         public
// @Produce      json
// @Param        slug path string true "car slug"
// @Success      200 {object} response.Envelope
// @Failure      404 {object} response.ErrorEnvelope
// @Router       /cars/{slug} [get]
func (h *Handler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	car, variants, promos, err := h.svc.GetBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		response.Error(w, err)
		return
	}
	type variantDTO struct {
		ID           int64          `json:"id"`
		Name         string         `json:"name"`
		Price        int64          `json:"price"`
		Transmission string         `json:"transmission"`
		Color        string         `json:"color"`
		Specs        map[string]any `json:"specs"`
		Availability string         `json:"availability"`
	}
	variantsDTO := make([]variantDTO, 0, len(variants))
	for _, v := range variants {
		variantsDTO = append(variantsDTO, variantDTO{
			ID: v.ID, Name: v.Name, Price: v.Price, Transmission: v.Transmission,
			Color: v.Color, Specs: v.Specs, Availability: string(v.Availability),
		})
	}
	if variantsDTO == nil {
		variantsDTO = []variantDTO{}
	}
	if promos == nil {
		promos = []repository.PromoRef{}
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"id":                car.ID,
		"slug":              car.Slug,
		"name":              car.Name,
		"category":          car.Category,
		"short_description": car.ShortDescription,
		"description":       car.Description,
		"images":            car.Images,
		"variants":          variantsDTO,
		"promos":            promos,
	})
}

type carWrite struct {
	Name            string `json:"name"`
	Category        string `json:"category"`
	ShortDescription string `json:"short_description"`
	Description     string `json:"description"`
	Status          string `json:"status"`
}

// AdminCreate menangani POST /admin/cars.
// @Summary      Create car
// @Tags         admin
// @Security     bearerAuth
// @Accept       json
// @Produce      json
// @Param        body body carWrite true "Car"
// @Success      201 {object} response.Envelope
// @Router       /admin/cars [post]
func (h *Handler) AdminCreate(w http.ResponseWriter, r *http.Request) {
	var req carWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	if req.Name == "" {
		response.Error(w, errs.NewValidation("name is required", nil))
		return
	}
	id, err := h.svc.Create(r.Context(), &domain.Car{
		Name: req.Name, Category: req.Category, ShortDescription: req.ShortDescription,
		Description: req.Description, Status: domain.CarStatus(req.Status),
	}, httpapi.User(r.Context()).ID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

// AdminUpdate menangani PATCH /admin/cars/{id}.
// @Summary      Update car
// @Tags         admin
// @Security     bearerAuth
// @Accept       json
// @Param        id path int true "car id"
// @Param        body body carWrite true "Car"
// @Success      200 {object} response.Envelope
// @Router       /admin/cars/{id} [patch]
func (h *Handler) AdminUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, errs.NewValidation("invalid id", nil))
		return
	}
	var req carWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	if err := h.svc.Update(r.Context(), id, &domain.Car{
		Name: req.Name, Category: req.Category, ShortDescription: req.ShortDescription,
		Description: req.Description, Status: domain.CarStatus(req.Status),
	}, httpapi.User(r.Context()).ID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"id": id})
}

// AdminArchive menangani DELETE /admin/cars/{id}.
// @Summary      Archive car
// @Tags         admin
// @Security     bearerAuth
// @Param        id path int true "car id"
// @Success      204
// @Router       /admin/cars/{id} [delete]
func (h *Handler) AdminArchive(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, errs.NewValidation("invalid id", nil))
		return
	}
	if err := h.svc.Archive(r.Context(), id, httpapi.User(r.Context()).ID); err != nil {
		response.Error(w, err)
		return
	}
	response.NoContent(w)
}

// Routes memasang route car.
func (h *Handler) Routes(r chi.Router, admin chi.Router) {
	r.Get("/cars", h.List)
	r.Get("/cars/{slug}", h.GetBySlug)
	admin.Post("/admin/cars", h.AdminCreate)
	admin.Patch("/admin/cars/{id}", h.AdminUpdate)
	admin.Delete("/admin/cars/{id}", h.AdminArchive)
}
