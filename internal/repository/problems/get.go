package problemsrepo

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-problems/internal/domain"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

func (r *Repository) GetProblem(ctx context.Context, id uuid.UUID) (domain.Problem, error) {
	sqlQuery := `
		SELECT id, slug, name, description, difficulty, categories, examples, is_published, created_at, updated_at
		FROM public.problems
		WHERE id = $1;
	`

	rows, err := dbpostgres.ExecutorFromContext(ctx, r.pool).Query(ctx, sqlQuery, id.String())
	if err != nil {
		return domain.Problem{}, errs.Internal("query rows", err)
	}

	rec, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[record])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			msg := fmt.Sprintf("problem with id=%s not found", id.String())
			return domain.Problem{}, errs.NotFound(msg)
		}
		return domain.Problem{}, errs.Internal("collect problem row", err)
	}

	return toDomain(rec)
}
