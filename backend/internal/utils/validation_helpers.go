package utils

import (
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/m_shum/classifieds-backend/internal/models"
)

func BindingErrors(err error) []models.FieldError {
	// Only binding/validator failures look like this; bad JSON does not.
	ve, ok := err.(validator.ValidationErrors)
	if !ok {
		return []models.FieldError{
			{Field: "body", Message: "invalid JSON"},
		}
	}

	var out []models.FieldError
	for _, e := range ve {
		fe := models.FieldError{
			Field: strings.ToLower(e.Field()),
		}

		switch e.Tag() {
		case "required":
			fe.Message = "This field is required"
		case "max":
			fe.Message = "Too long"
		case "gte":
			fe.Message = "Must be zero or greater"
		default:
			fe.Message = "Invalid value"
		}

		out = append(out, fe)
	}
	return out
}

func CheckFieldEmpty(errs []models.FieldError, field, value string) []models.FieldError {
	if strings.TrimSpace(value) == "" {
		return append(errs, models.FieldError{Field: field, Message: "This field is required"})
	}
	return errs
}
