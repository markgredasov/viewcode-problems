package problemlanguagesrepo

import (
	"context"
	"fmt"
	"uuid"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-problems/internal/domain"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

func (r *Repository) DeleteLanguageConfig(ctx context.Context, problemID uuid.UUID, language domain.Language) error {
	sqlQuery := `
		DELETE FROM public.problem_languages
		WHERE problem_id = $1 AND lang = $2::available_languages;
	`

	tag, err := dbpostgres.ExecutorFromContext(ctx, r.pool).Exec(ctx, sqlQuery, problemID, language.String())
	if err != nil {
		return fmt.Errorf("execute query: %w", err)
	}

	if tag.RowsAffected() == 0 {
		msg := fmt.Sprintf("no language config with problem_id=%s and language=%s found to delete", problemID, language.String())
		return errs.NotFound(msg)
	}

	return nil
}
