package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors used across repository, service, and handler layers.
var (
	ErrNotFound           = errors.New("resource not found")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrReadOnlyRestricted = errors.New("read-only document restricted")
	ErrConflict           = errors.New("resource conflict")
	ErrValidation         = errors.New("validation error")
	ErrUnprocessable      = errors.New("unprocessable entity")
	ErrPayloadTooLarge    = errors.New("payload too large")
)

// FieldError represents a single field-level validation failure.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError carries field-level validation details alongside ErrValidation.
type ValidationError struct {
	Message string
	Details []FieldError
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", ErrValidation.Error(), e.Message)
}

func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

// BadRequestError carries a user-facing 400 Bad Request message alongside ErrValidation.
type BadRequestError struct {
	Message string
	Details []FieldError
}

func (e *BadRequestError) Error() string {
	return fmt.Sprintf("%s: %s", ErrValidation.Error(), e.Message)
}

func (e *BadRequestError) Unwrap() error {
	return ErrValidation
}
