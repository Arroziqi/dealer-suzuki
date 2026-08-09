package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"suzuki-sales/backend/internal/lead/application"
	"suzuki-sales/backend/internal/lead/domain"
	"suzuki-sales/backend/internal/lead/repository"
	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/httpapi"
	"suzuki-sales/backend/internal/platform/response"
)

// Handler HTTP lead.
type Handler struct {
	svc *application.Service
}

// New membuat lead Handler.
func New(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

type leadCreateRequest struct {
	Name        string  `json:"name"`
	Whatsapp    string  `json:"whatsapp"`
	Email       *string `json:"email"`
	Source      string  `json:"source"`
	CarID       *int64  `json:"car_id"`
	VariantID   *int64  `json:"variant_id"`
	PromoID     *int64  `json:"promo_id"`
	SimulationID *int64 `json:"simulation_id"`
	Message     string  `json:"message"`
}

// Create menangani POST /leads (idempotent).
// @Summary      Submit lead
// @Tags         public
// @Accept       json
// @Produce      json
// @Param        Idempotency-Key header string true "Idempotency key"
// @Param        body body leadCreateRequest true "Lead"
// @Success      201 {object} response.Envelope
// @Failure      422 {object} response.ErrorEnvelope
// @Failure      429 {object} response.ErrorEnvelope
// @Router       /leads [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req leadCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	res, err := h.svc.Create(r.Context(), application.CreateInput{
		Name: req.Name, Whatsapp: req.Whatsapp, Email: req.Email,
		Source: domain.LeadSource(req.Source), CarID: req.CarID, VariantID: req.VariantID,
		PromoID: req.PromoID, SimulationID: req.SimulationID, Message: req.Message,
		IdempotencyKey: r.Header.Get("Idempotency-Key"),
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	status := http.StatusCreated
	if !res.Created {
		status = http.StatusOK
	}
	response.JSON(w, status, map[string]any{
		"id": res.ID, "status": res.Status,
	})
}

type leadStatusRequest struct {
	Status string `json:"status"`
}

// UpdateStatus menangani PATCH /sales/leads/{id}/status.
// @Summary      Update lead status
// @Tags         sales
// @Security     bearerAuth
// @Accept       json
// @Param        id path int true "lead id"
// @Param        body body leadStatusRequest true "Status"
// @Success      200 {object} response.Envelope
// @Failure      422 {object} response.ErrorEnvelope
// @Router       /sales/leads/{id}/status [patch]
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, errs.NewValidation("invalid id", nil))
		return
	}
	var req leadStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	user := httpapi.User(r.Context())
	if err := h.svc.UpdateStatus(r.Context(), id, domain.LeadStatus(req.Status), &user.ID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"id": id, "status": req.Status})
}

// AddNote menangani POST /sales/leads/{id}/notes.
// @Summary      Add lead note
// @Tags         sales
// @Security     bearerAuth
// @Accept       json
// @Param        id path int true "lead id"
// @Param        body body noteRequest true "Note"
// @Success      201 {object} response.Envelope
// @Router       /sales/leads/{id}/notes [post]
func (h *Handler) AddNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, errs.NewValidation("invalid id", nil))
		return
	}
	var req noteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	user := httpapi.User(r.Context())
	noteID, err := h.svc.AddNote(r.Context(), id, req.Note, &user.ID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": noteID})
}

type noteRequest struct {
	Note string `json:"note"`
}

// Detail menangani GET /sales/leads/{id} dan /admin/leads/{id}.
// @Summary      Lead detail
// @Tags         sales
// @Security     bearerAuth
// @Produce      json
// @Param        id path int true "lead id"
// @Success      200 {object} response.Envelope
// @Router       /sales/leads/{id} [get]
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, errs.NewValidation("invalid id", nil))
		return
	}
	lead, notes, timeline, err := h.svc.GetDetail(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"id": lead.ID, "name": lead.Name, "whatsapp": lead.Whatsapp, "email": lead.Email,
		"source": lead.Source, "car_id": lead.CarID, "variant_id": lead.VariantID,
		"promo_id": lead.PromoID, "simulation_id": lead.SimulationID, "message": lead.Message,
		"status": lead.Status, "created_at": lead.CreatedAt,
		"notes": notes, "timeline": timeline,
	})
}

// List menangani GET /sales/leads dan /admin/leads.
// @Summary      Lead list
// @Tags         sales
// @Security     bearerAuth
// @Produce      json
// @Param        page query int false "page"
// @Param        limit query int false "limit"
// @Param        status query string false "status"
// @Success      200 {object} response.Envelope
// @Router       /sales/leads [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, total, err := h.svc.List(r.Context(), repositoryListParams(r, page, limit))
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
	meta := response.Meta{Page: page, Limit: limit, Total: total}
	if limit > 0 {
		meta.TotalPages = (total + limit - 1) / limit
	}
	response.JSONMeta(w, http.StatusOK, items, meta)
}

// Routes memasang route lead (public + sales + admin).
func (h *Handler) Routes(r chi.Router, sales chi.Router, admin chi.Router) {
	r.Post("/leads", h.Create)
	sales.Get("/sales/leads", h.List)
	sales.Get("/sales/leads/{id}", h.Detail)
	sales.Patch("/sales/leads/{id}/status", h.UpdateStatus)
	sales.Post("/sales/leads/{id}/notes", h.AddNote)
	admin.Get("/admin/leads", h.List)
	admin.Get("/admin/leads/{id}", h.Detail)
}

func repositoryListParams(r *http.Request, page, limit int) repository.ListParams {
	return repository.ListParams{
		Status: r.URL.Query().Get("status"),
		Source: r.URL.Query().Get("source"),
		Page:   page,
		Limit:  limit,
	}
}
