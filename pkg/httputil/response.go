package httputil

import (
	"encoding/json"
	"net/http"
	"reflect"
)

// nilToEmpty returns an empty slice JSON-safe value when data is a nil slice.
// Typed nil slices (e.g. []*Company(nil)) are NOT == nil in an any interface,
// so we need reflection to detect them.
func nilToEmpty(data any) any {
	if data == nil {
		return []any{}
	}
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Slice && v.IsNil() {
		return []any{}
	}
	return data
}

type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type PaginatedResponse struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func Err(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, ErrorResponse{Error: msg})
}

func Paginated(w http.ResponseWriter, data any, page, limit, total int) {
	totalPages := total / limit
	if total%limit != 0 {
		totalPages++
	}
	JSON(w, http.StatusOK, PaginatedResponse{
		Data: nilToEmpty(data),
		Meta: Meta{Page: page, Limit: limit, Total: total, TotalPages: totalPages},
	})
}
