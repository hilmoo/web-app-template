package helper

import (
	"log/slog"

	"web-app-template-core/internal/config"
	db "web-app-template-core/internal/db/sqlc"
	"web-app-template-core/internal/x/validx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
)

type HandlerParams struct {
	Validate *validx.Validator
	Pool     *pgxpool.Pool
	Queries  *db.Queries
	Config   config.Config
	Logger   *slog.Logger
}

func StrToUUIDHTTP(s string) (uuid.UUID, *herodot.DefaultError) {
	uuid, err := uuid.Parse(s)
	if err != nil {
		return uuid, herodot.ErrBadRequest.WithReasonf("invalid id: %s", s)
	}
	return uuid, nil
}
