package problemsrepo

import (
	"context"
	"fmt"
	"uuid"

	errs "github.com/markgredasov/viewcode-platform/errors"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

func (r *Repository) DeleteProblem(ctx context.Context, id uuid.UUID) error {
	sqlQuery := `
		DELETE FROM public.problems
		WHERE id = $1;
	`

	conn := dbpostgres.ExecutorFromContext(ctx, r.pool)
	tag, err := conn.Exec(ctx, sqlQuery, id.String())
	if err != nil {
		return errs.Internal("execute sql query", err)
	}

	if tag.RowsAffected() == 0 {
		msg := fmt.Sprintf("problem with id=%s was not found", id.String())
		return errs.NotFound(msg)
	}

	return nil
}
