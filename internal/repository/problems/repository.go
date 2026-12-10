package problemsrepo

import (
	"context"
	"errors"

	errs "github.com/markgredasov/viewcode-platform/errors"
	database_postgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

const (
	constraintSlugUnique = "problems_slug_key"
	constraintNameUnique = "problems_name_key"
)

type Repository struct {
	pool *database_postgres.Pool
}

func New(pool *database_postgres.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}

func mapCreateError(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	if constraint, ok := dbpostgres.UniqueViolation(err); ok {
		switch constraint {
		case constraintSlugUnique:
			return errs.AlreadyExists("problem with this slug already exists")
		case constraintNameUnique:
			return errs.AlreadyExists("problem with this name already exists")
		default:
			return errs.AlreadyExists("problem already exists")
		}
	}

	return errs.Internal("insert problem", err)
}
