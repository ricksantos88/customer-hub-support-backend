// Package httputil centralizes JSON request decoding and response writing so the
// whole API speaks one wire format, including the standardized error envelope
// (AGENTS.md §3).
package httputil

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/gwtech/customer-hub-support-backend/pkg/apperrors"
)

// RequestIDKey is the context key under which the request id is stored.
type ctxKey string

const RequestIDKey ctxKey = "request_id"

// RequestID returns the request id stored in the context, or "" if absent.
func RequestID(r *http.Request) string {
	if v, ok := r.Context().Value(RequestIDKey).(string); ok {
		return v
	}
	return ""
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code      string                 `json:"code"`
	Message   string                 `json:"message"`
	Details   []apperrors.FieldIssue `json:"details,omitempty"`
	RequestID string                 `json:"request_id,omitempty"`
}

// JSON writes v as a JSON response with the given status code.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("failed to encode response", slog.Any("err", err))
	}
}

// Error renders err as the standardized JSON error envelope. Internal causes are
// logged but never serialized to the client (AGENTS.md §6).
func Error(w http.ResponseWriter, r *http.Request, err error) {
	ae := apperrors.From(err)
	if ae.Status >= http.StatusInternalServerError {
		slog.ErrorContext(r.Context(), "request failed",
			slog.String("code", ae.Code), slog.Any("err", ae))
	}
	JSON(w, ae.Status, errorEnvelope{Error: errorBody{
		Code:      ae.Code,
		Message:   ae.Message,
		Details:   ae.Details,
		RequestID: RequestID(r),
	}})
}

// DecodeJSON decodes the request body into dst, rejecting unknown fields and
// oversized bodies. A malformed body yields a 400 AppError.
func DecodeJSON(r *http.Request, dst any, maxBytes int64) error {
	if r.Body == nil {
		return apperrors.BadRequest("corpo da requisição ausente")
	}
	r.Body = http.MaxBytesReader(nil, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return apperrors.BadRequest("corpo da requisição vazio")
		}
		return apperrors.BadRequest("corpo da requisição malformado").WithCause(err)
	}
	if dec.More() {
		return apperrors.BadRequest("corpo da requisição contém dados extras")
	}
	return nil
}
