package problemservice

import (
	"context"

	"github.com/markgredasov/viewcode-problems/internal/domain"
)

func (s *ProblemsService) GetByID(ctx context.Context, id string) (domain.Problem, error) {
	return s.problemsRepository.GetByID(ctx, id)
}
