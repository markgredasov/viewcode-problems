package problemsrepo

import (
	"context"

	"github.com/markgredasov/viewcode-problems/internal/domain"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

func (r *Repository) Create(ctx context.Context, problem domain.Problem) error {
	sqlQuery := `
		INSERT INTO public.problems
			(id, slug, name, description, difficulty, categories, examples, is_published, created_at, updated_at)
		VALUES
			($1, $2, $3, $4, $5::text::problem_difficulty, $6::text[]::category[], $7, $8, $9, $10)
	`

	examples, err := marshalExamples(problem.Examples)
	if err != nil {
		return err
	}

	conn := dbpostgres.ExecutorFromContext(ctx, r.pool)
	_, err = conn.Exec(ctx, sqlQuery,
		problem.ID,
		problem.Slug,
		problem.Name,
		problem.Description,
		problem.Difficulty.String(),
		categoriesToStrings(problem.Categories),
		examples,
		problem.IsPublished,
		problem.CreatedAt,
		problem.UpdatedAt,
	)
	if err != nil {
		return mapCreateError(err)
	}

	return nil
}
