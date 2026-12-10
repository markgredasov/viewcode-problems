package dbpostgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	codeUniqueViolation     = "23505"
	codeForeignKeyViolation = "23503"
)

func UniqueViolation(err error) (constraint string, ok bool) {
	return pgErrorWithCode(err, codeUniqueViolation)
}

func ForeignKeyViolation(err error) (constraint string, ok bool) {
	return pgErrorWithCode(err, codeForeignKeyViolation)
}

func pgErrorWithCode(err error, code string) (string, bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == code {
		return pgErr.ConstraintName, true
	}

	return "", false
}
