package problemservice

import (
	"context"

	"github.com/markgredasov/viewcode-problems/internal/domain"
)

type ProblemsService struct {
	problemsRepository ProblemsRepository
}

type ProblemsRepository interface {
	Create(ctx context.Context, problem domain.Problem) (domain.Problem, error)
	GetAll(ctx context.Context, complexity string, categories []string) ([]domain.Problem, error)
	GetByID(ctx context.Context, id string) (domain.Problem, error)
	Delete(ctx context.Context, id string) error
}

func New(problemsRepo ProblemsRepository) *ProblemsService {
	return &ProblemsService{
		problemsRepository: problemsRepo,
	}
}
