package pages

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"hostidian/backend/internal/apperr"
	"hostidian/backend/internal/httpapi/gen"
)

// Project properties of a page (conventions §15). Inputs arrive as strings so REST and MCP share one
// validation; nil means NULL. Error fields use the REST (camelCase) names.

func checkKind(v *string) error {
	if v != nil && !gen.PageKind(*v).Valid() {
		return apperr.FieldError("kind", "Must be project or milestone.")
	}
	return nil
}

func checkTaskStatus(v *string) error {
	if v != nil && !gen.TaskStatus(*v).Valid() {
		return apperr.FieldError("taskStatus", "Must be todo, in_progress, done or canceled.")
	}
	return nil
}

// parseTargetDate parses YYYY-MM-DD; nil gives a NULL date.
func parseTargetDate(v *string) (pgtype.Date, error) {
	if v == nil {
		return pgtype.Date{}, nil
	}
	t, err := time.Parse(time.DateOnly, *v)
	if err != nil {
		return pgtype.Date{}, apperr.FieldError("targetDate", "Must be a date as YYYY-MM-DD.")
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

var errKindAndTask = apperr.FieldError("taskStatus", "A project or milestone cannot also be a task; clear kind or taskStatus.")

// isKindAndTask reports a violation of the pages_kind_or_task check (migration 00006).
func isKindAndTask(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23514" && pgErr.ConstraintName == "pages_kind_or_task"
}

// TargetDateOf converts a date column to its API shape (nil when NULL).
func TargetDateOf(d pgtype.Date) *openapi_types.Date {
	if !d.Valid {
		return nil
	}
	return &openapi_types.Date{Time: d.Time}
}
