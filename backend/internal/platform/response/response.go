package response

import (
	"encoding/json"
	"net/http"

	"suzuki-sales/backend/internal/platform/errs"
)

// Envelope sukses: {data, meta}.
type Envelope struct {
	Data any `json:"data"`
	Meta any `json:"meta,omitempty"`
}

// ErrorEnvelope: {error:{code,message,details}}.
type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// Meta pagination.
type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// JSON menulis respons envelope sukses.
func JSON(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, Envelope{Data: data})
}

// JSONMeta menulis respons dengan meta.
func JSONMeta(w http.ResponseWriter, status int, data any, meta any) {
	writeJSON(w, status, Envelope{Data: data, Meta: meta})
}

// NoContent menulis 204.
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// Error menulis respons error envelope.
func Error(w http.ResponseWriter, err error) {
	status := errs.HTTPStatus(err)
	body := ErrorEnvelope{Error: ErrorBody{
		Code:    errs.Code(err),
		Message: err.Error(),
	}}
	if ve, ok := err.(*errs.ValidationError); ok {
		body.Error.Message = ve.Message
		body.Error.Details = ve.Details
	}
	writeJSON(w, status, body)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
