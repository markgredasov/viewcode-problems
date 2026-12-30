package problemlanguagesrepo

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/markgredasov/viewcode-problems/internal/domain"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

func (r *Repository) UpsertLanguageConfig(ctx context.Context, cfg domain.LanguageConfig) (domain.LanguageConfig, error) {
	sqlQuery := `
		INSERT INTO public.problem_languages
			(id, problem_id, lang, code_template, tests_code, total_number, time_limit_ms, memory_limit_mb, created_at, updated_at)
		VALUES
			($1, $2, $3::available_languages, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (problem_id, lang) DO UPDATE SET
			code_template = EXCLUDED.code_template,
			tests_code = EXCLUDED.tests_code,
			total_number = EXCLUDED.total_number,
			time_limit_ms = EXCLUDED.time_limit_ms,
			memory_limit_mb = EXCLUDED.memory_limit_mb,
			updated_at = EXCLUDED.updated_at
		RETURNING
			id, problem_id, lang, code_template, tests_code, total_number, time_limit_ms, memory_limit_mb, created_at, updated_at
	`

	rows, err := dbpostgres.ExecutorFromContext(ctx, r.pool).Query(ctx, sqlQuery,
		cfg.ID,
		cfg.ProblemID,
		cfg.Language.String(),
		cfg.CodeTemplate,
		cfg.TestsCode,
		cfg.ExpectedTests,
		cfg.Limits.TimeLimitMs,
		cfg.Limits.MemoryLimitMb,
		cfg.CreatedAt,
		cfg.UpdatedAt,
	)
	if err != nil {
		return domain.LanguageConfig{}, mapError(err)
	}

	rec, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[record])
	if err != nil {
		return domain.LanguageConfig{}, mapError(err)
	}

	return toDomain(rec)
}
