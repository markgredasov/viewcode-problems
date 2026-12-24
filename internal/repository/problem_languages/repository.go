package problemlanguagesrepo

import (
	"context"
	"errors"

	errs "github.com/markgredasov/viewcode-platform/errors"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

const (
	constraintIDUnique        = "problem_languages_pkey"
	constraintProblemNotFound = "problem_languages_problem_id_fkey"
	constraintLanguageUnique  = "uq_problem_languages_problem_lang"
)

type Repository struct {
	pool *dbpostgres.Pool
}

func New(pool *dbpostgres.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}

func mapError(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	if constraint, ok := dbpostgres.ForeignKeyViolation(err); ok {
		switch constraint {
		case constraintProblemNotFound:
			return errs.NotFound("problem with this id not found")
		default:
			return errs.Internal("foreign key violation", err)
		}
	}

	if constraint, ok := dbpostgres.UniqueViolation(err); ok {
		switch constraint {
		case constraintIDUnique:
			return errs.AlreadyExists("problem languages with this id already exists")
		case constraintLanguageUnique:
			return errs.AlreadyExists("problem config for this language alredy exists")
		default:
			return errs.AlreadyExists("problem languages already exists")
		}
	}

	return errs.Internal("insert problem languages", err)
}
