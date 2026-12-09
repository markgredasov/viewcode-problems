package problemsrepo

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-problems/internal/domain"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

func (r *Repository) GetAll(ctx context.Context, complexity string, categories []string) ([]domain.Problem, error) {
	query := sq.
		Select("id, name, description, created_at, langs, complexity_rate, categories").
		From("problems").
		PlaceholderFormat(sq.Dollar)

	if complexity != "" {
		query = query.Where(sq.Eq{"complexity_rate": complexity})
	}

	if len(categories) != 0 {
		query = query.Where(sq.Expr("categories && ?::category[]", categories))
	}

	sqlQuery, args, err := query.ToSql()
	if err != nil {
		return []domain.Problem{}, errs.Internal("building sql query", err)
	}

	conn := dbpostgres.ExecutorFromContext(ctx, r.pool)
	rows, err := conn.Query(ctx, sqlQuery, args...)
	if err != nil {
		return []domain.Problem{}, errs.Internal("rows query", err)
	}

	records, err := pgx.CollectRows(rows, pgx.RowToStructByName[record])
	if err != nil {
		return []domain.Problem{}, errs.Internal("collect rows", err)
	}

	return toDomains(records)
}
