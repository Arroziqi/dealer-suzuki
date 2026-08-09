package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/response"
	"suzuki-sales/backend/internal/simulation/application"
	"suzuki-sales/backend/internal/simulation/domain"
)

// Handler HTTP simulasi.
type Handler struct {
	svc          *application.Service
	interestRate float64
}

// New membuat simulasi Handler.
func New(svc *application.Service, interestRate float64) *Handler {
	return &Handler{svc: svc, interestRate: interestRate}
}

type simulationRequest struct {
	CarID     int64   `json:"car_id"`
	VariantID int64   `json:"variant_id"`
	Price     float64 `json:"price"`
	DP        float64 `json:"dp"`
	Tenor     int     `json:"tenor"`
}

// Create menangani POST /simulations.
// @Summary      Calculate simulation
// @Tags         public
// @Accept       json
// @Produce      json
// @Param        body body simulationRequest true "Simulation input"
// @Success      201 {object} response.Envelope
// @Failure      422 {object} response.ErrorEnvelope
// @Router       /simulations [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req simulationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errs.NewValidation("invalid request body", nil))
		return
	}
	res, id, err := h.svc.Run(r.Context(), domain.SimulationInput{
		CarID: req.CarID, VariantID: req.VariantID, Price: req.Price, DP: req.DP, Tenor: req.Tenor,
		InterestRate: h.interestRate,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{
		"id":            id,
		"car_id":        req.CarID,
		"variant_id":    req.VariantID,
		"price":         res.Price,
		"dp":            res.DP,
		"tenor":         res.Tenor,
		"interest_rate": res.InterestRate,
		"installment":   res.Installment,
		"disclaimer":    "Hasil simulasi merupakan estimasi dan bukan penawaran pembiayaan final.",
	})
}

// Routes memasang route simulasi.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/simulations", h.Create)
}
