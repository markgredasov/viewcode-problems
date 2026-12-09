package verificationrepo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-problems/internal/domain"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

func (r *CodeVerificationRepository) UpdateCodeTemplate(ctx context.Context, verificationID, codeTemplate string) (domain.Verification, error) {
	sqlQuery := `
		UPDATE public.code_verification
		SET code_template = $1
		WHERE id = $2
		RETURNING id, problem_id, tests_code, created_at, total_number, lang, code_template;
	`

	conn := dbpostgres.ExecutorFromContext(ctx, r.pool)

	row := conn.QueryRow(ctx, sqlQuery, codeTemplate, verificationID)

	var record record
	err := row.Scan(&record.ID, &record.ProblemID, &record.Code, &record.CreatedAt, &record.TestsNumber, &record.Language, &record.CodeTemplate)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			msg := fmt.Sprintf("verification with id=%s not found", verificationID)
			return domain.Verification{}, errs.NotFound(msg)
		}
		return domain.Verification{}, errs.Internal("row scan", err)
	}

	return toDomain(record)
}
