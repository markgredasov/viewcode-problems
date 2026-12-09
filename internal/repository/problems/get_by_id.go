package problemsrepo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-problems/internal/domain"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

func (r *Repository) GetByID(ctx context.Context, id string) (domain.Problem, error) {
	sqlQuery := `
		SELECT id, name, description, created_at, langs, complexity_rate, categories
		FROM problems
		WHERE id = $1;
	`

	conn := dbpostgres.ExecutorFromContext(ctx, r.pool)
	rows, err := conn.Query(ctx, sqlQuery, id)
	if err != nil {
		return domain.Problem{}, errs.Internal("query row", err)
	}

	rec, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[record])
	if err != nil {
		msg := "scan row"
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Problem{}, errs.NotFound("problem not found")
		}
		return domain.Problem{}, errs.Internal(msg, err)
	}

	return toDomain(rec)
}
