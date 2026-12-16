package problemsrepo

import (
	"context"
	"errors"
	"strings"

	sq "github.com/Masterminds/squirrel"
	errs "github.com/markgredasov/viewcode-platform/errors"

	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

const (
	constraintSlugUnique = "problems_slug_key"
	constraintNameUnique = "problems_name_key"
)

var (
	psql        = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
)

type Repository struct {
	pool *dbpostgres.Pool
}

func New(pool *dbpostgres.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}

func mapErrorError(err error) error {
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
