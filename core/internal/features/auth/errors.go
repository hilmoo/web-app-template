package auth

import (
	"context"
	"errors"

	"web-app-template-core/internal/x/connectx"
)

var (
	ErrUserNotFound           = errors.New("user not found")
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrEmailAlreadyRegistered = errors.New("email already registered")
	ErrSessionNotFound        = errors.New("session not found")
)

func toConnectError(ctx context.Context, err error) error {
	return connectx.ConnectError(ctx, toAppError(err))
}

func toAppError(err error) *connectx.Error {
	switch {
	case errors.Is(err, ErrUserNotFound):
		return connectx.NotFound().WithID("USER_NOT_FOUND").
			WithReason("user not found").WithCause(err).WithDebug(err.Error())
	case errors.Is(err, ErrInvalidCredentials):
		return connectx.Unauthorized().WithID("AUTH_INVALID_CREDENTIALS").
			WithReason("invalid email or password").WithCause(err).WithDebug(err.Error())
	case errors.Is(err, ErrEmailAlreadyRegistered):
		return connectx.Conflict().WithID("AUTH_EMAIL_ALREADY_REGISTERED").
			WithReason("email already registered").WithCause(err).WithDebug(err.Error())
	case errors.Is(err, ErrSessionNotFound):
		return connectx.Unauthorized().WithID("AUTH_SESSION_NOT_FOUND").
			WithReason("authentication required").WithCause(err).WithDebug(err.Error())
	}
	return connectx.InternalFailure().WithReason("internal error").WithCause(err).WithDebug(err.Error())
}
