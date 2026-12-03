package problemservice

import (
	"context"

	"github.com/markgredasov/viewcode-problems/internal/model"
)

type ProblemsService struct {
	problemsRepository ProblemsRepository
}

type ProblemsRepository interface {
	Create(ctx context.Context, problem model.Problem) (model.Problem, error)
	GetAll(ctx context.Context, complexity string, categories []string) ([]model.Problem, error)
	GetByID(ctx context.Context, id string) (model.Problem, error)
	Delete(ctx context.Context, id string) error
}

func New(problemsRepo ProblemsRepository) *ProblemsService {
	return &ProblemsService{
		problemsRepository: problemsRepo,
	}
}
