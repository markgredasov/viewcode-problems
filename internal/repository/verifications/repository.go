package verificationrepo

import (
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
)

type CodeVerificationRepository struct {
	pool *dbpostgres.Pool
}

func New(pool *dbpostgres.Pool) *CodeVerificationRepository {
	return &CodeVerificationRepository{
		pool: pool,
	}
}
