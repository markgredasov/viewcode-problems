package problemsrepo

import (
	"time"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-problems/internal/domain"
)

type record struct {
	ProblemID   string    `db:"id"`
	Name        string    `db:"name"`
	Description string    `db:"description"`
	CreatedAt   time.Time `db:"created_at"`
	Languages   []string  `db:"langs"`
	Complexity  string    `db:"complexity_rate"`
	Categories  []string  `db:"categories"`
}

func toDomain(r record) (domain.Problem, error) {
	problem, err := domain.NewProblem(
		r.ProblemID,
		r.Name,
		r.Description,
		r.CreatedAt,
		r.Languages,
		r.Complexity,
		r.Categories,
	)
	if err != nil {
		return domain.Problem{}, err
	}

	return problem, nil
}

func toDomains(r []record) ([]domain.Problem, error) {
	problems := make([]domain.Problem, len(r))
	for i := range r {
		problem, err := toDomain(r[i])
		if err != nil {
			return nil, errs.Internal("scan model", err)
		}
		problems[i] = problem
	}
	return problems, nil
}
