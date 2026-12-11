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

func (r *Repository) SetProblemPublished(ctx context.Context, id uuid.UUID, published bool) (domain.Problem, error) {
	sqlQuery := `
		UPDATE public.problems
		SET is_published = $2
		WHERE id = $1
		RETURNING 
			id, slug, name, description, difficulty, categories, examples, is_published, created_at, updated_at;
	`

	rows, err := dbpostgres.ExecutorFromContext(ctx, r.pool).Query(ctx, sqlQuery, id.String(), published)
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
