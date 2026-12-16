package problemsrepo

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	sq "github.com/Masterminds/squirrel"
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

func (r *Repository) ListProblems(ctx context.Context, filter domain.ProblemFilter, limit, offset uint64) ([]domain.Problem, error) {
	query, args, err := buildListProblemsQuery(filter, offset, limit)
	if err != nil {
		return []domain.Problem{}, errs.Internal("build list problems sql query", err)
	}

	rows, err := dbpostgres.ExecutorFromContext(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return []domain.Problem{}, err
	}

	recs, err := pgx.CollectRows(rows, pgx.RowToStructByName[record])
	if err != nil {
		return []domain.Problem{}, errs.Internal("collect problems rows", err)
	}

	return toDomains(recs)
}

func buildListProblemsQuery(filter domain.ProblemFilter, offset, limit uint64) (string, []any, error) {
	query := psql.
		Select("id, slug, name, description, difficulty, categories, examples, is_published, created_at, updated_at").
		From("public.problems")

	if len(filter.Categories) > 0 {
		query = query.Where(sq.Expr("categories && ?"), filter.Categories)
	}

	if len(filter.Difficulties) > 0 {
		query = query.Where(sq.Eq{"difficulty": filter.Difficulties})
	}

	switch filter.Publication {
	case domain.PublicationPublished:
		query = query.Where(sq.Eq{"is_published": true})
	case domain.PublicationDraft:
		query = query.Where(sq.Eq{"is_published": false})
	case domain.PublicationAny:
	}

	if filter.NameQuery != "" {
		pattern := "%" + likeEscaper.Replace(filter.NameQuery) + "%"
		query = query.Where(sq.ILike{"name": pattern})
	}

	query = query.
		Limit(limit).
		Offset(offset)

	return query.ToSql()
}
