package validx

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"web-app-template-core/internal/x/connectx"

	"github.com/go-playground/validator/v10"
)

const ValidationErrID = "INVALID_REQUEST_PAYLOAD"

type Validator struct {
	v *validator.Validate
}

// NewValidator names fields by their json tag so errors match the names clients see.
func NewValidator() *Validator {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name, _, _ := strings.Cut(fld.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	return &Validator{v: v}
}

// ValidatePayload returns nil when payload satisfies its validate tags, otherwise a bad-request
// error with one detail per failing field.
func (val *Validator) ValidatePayload[T any](payload *T) *connectx.Error {
	err := val.v.Struct(payload)
	if err == nil {
		return nil
	}

	hErr := connectx.BadRequest().
		WithReason("One or more fields contain validation errors").
		WithID(ValidationErrID)

	fieldErrs, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok {
		return connectx.BadRequest().WithReason("invalid request payload").WithID(ValidationErrID)
	}
	for _, fe := range fieldErrs {
		if fe.Field() != "" {
			hErr = hErr.WithDetail(fe.Field(), validationMessage(fe))
		}
	}
	return hErr
}

func validationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Must be a valid email address"
	case "url":
		return "Must be a valid URL"
	case "oneof":
		return fmt.Sprintf("Must be one of: %s", strings.ReplaceAll(fe.Param(), " ", ", "))
	case "min":
		return fmt.Sprintf("Must be at least %s characters/items", fe.Param())
	case "max":
		return fmt.Sprintf("Must be at most %s characters/items", fe.Param())
	default:
		return fmt.Sprintf("Failed check for tag '%s'", fe.Tag())
	}
}
