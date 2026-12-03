package problemsrepo

import database_postgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"

type Repository struct {
	pool *database_postgres.Pool
}

func New(pool *database_postgres.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}
