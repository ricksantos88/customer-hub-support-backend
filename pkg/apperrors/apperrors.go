// Package apperrors defines the standardized application error type used across
// the API. Every error returned to a client is rendered from an AppError so the
// JSON envelope stays uniform (AGENTS.md §3).
package apperrors

import (
	"errors"
	"fmt"
	"net/http"
)

// FieldIssue describes a single validation problem on a request field.
type FieldIssue struct {
	Field string `json:"field"`
	Issue string `json:"issue"`
}

// AppError is a domain-aware error carrying the information needed to build the
// standardized JSON error response. It never leaks internal details to clients.
type AppError struct {
	// Status is the HTTP status code to send.
	Status int
	// Code is a stable, machine-readable error code (e.g. VALIDATION_ERROR).
	Code string
	// Message is a human-readable, safe-to-expose message.
	Message string
	// Details carries field-level validation issues (optional).
	Details []FieldIssue
	// wrapped holds an optional internal cause, never serialized to the client.
	wrapped error
}

func (e *AppError) Error() string {
	if e.wrapped != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.wrapped)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap exposes the internal cause for errors.Is/As chains.
func (e *AppError) Unwrap() error { return e.wrapped }

// WithCause attaches an internal cause that is logged but never serialized.
func (e *AppError) WithCause(err error) *AppError {
	e.wrapped = err
	return e
}

// WithDetails attaches field-level validation issues.
func (e *AppError) WithDetails(details ...FieldIssue) *AppError {
	e.Details = append(e.Details, details...)
	return e
}

// New builds an AppError with the given status, code and message.
func New(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

// Common constructors for recurring situations.

func BadRequest(message string) *AppError {
	return New(http.StatusBadRequest, "BAD_REQUEST", message)
}

func Validation(message string) *AppError {
	return New(http.StatusUnprocessableEntity, "VALIDATION_ERROR", message)
}

func Unauthorized(message string) *AppError {
	if message == "" {
		message = "credenciais inválidas"
	}
	return New(http.StatusUnauthorized, "UNAUTHORIZED", message)
}

func Forbidden(message string) *AppError {
	if message == "" {
		message = "acesso negado"
	}
	return New(http.StatusForbidden, "FORBIDDEN", message)
}

// NotFound is the uniform anti-enumeration response: a missing resource and a
// resource the caller may not access return the same answer (AGENTS.md §6).
func NotFound(message string) *AppError {
	if message == "" {
		message = "recurso não encontrado"
	}
	return New(http.StatusNotFound, "NOT_FOUND", message)
}

func Conflict(message string) *AppError {
	return New(http.StatusConflict, "CONFLICT", message)
}

func TooManyRequests(message string) *AppError {
	if message == "" {
		message = "limite de requisições excedido"
	}
	return New(http.StatusTooManyRequests, "RATE_LIMITED", message)
}

func Internal(err error) *AppError {
	return New(http.StatusInternalServerError, "INTERNAL", "erro interno").WithCause(err)
}

// From extracts an *AppError from err, or wraps it as a generic internal error.
func From(err error) *AppError {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae
	}
	return Internal(err)
}
