package helper

import (
	"log/slog"

	"web-app-template-core/internal/config"
	db "web-app-template-core/internal/db/sqlc"
	"web-app-template-core/internal/x/connectx"
	"web-app-template-core/internal/x/validx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HandlerParams struct {
	Validate *validx.Validator
	Pool     *pgxpool.Pool
	Queries  *db.Queries
	Config   config.Config
	Logger   *slog.Logger
}

func StrToUUIDHTTP(s string) (uuid.UUID, *connectx.Error) {
	uuid, err := uuid.Parse(s)
	if err != nil {
		return uuid, connectx.BadRequest().WithReasonf("invalid id: %s", s)
	}
	return uuid, nil
}
