package problemservice

import (
	"context"

	"github.com/markgredasov/viewcode-problems/internal/domain"
)

func (s *ProblemsService) Create(
	ctx context.Context,
	name string,
	description string,
	complexity string,
	categories []string,
) (domain.Problem, error) {
	problem, err := domain.NewProblemUnitialized(name, description)
	if err != nil {
		return domain.Problem{}, err
	}

	complexityRate, err := domain.NewComplexity(complexity)
	if err != nil {
		return domain.Problem{}, err
	}

	categoryValueObjects, err := domain.ConvertToValueObjsArray(categories, domain.NewCategory)
	if err != nil {
		return domain.Problem{}, err
	}

	problem.WithComplexityRate(complexityRate)
	problem.WithCategories(categoryValueObjects)

	return s.problemsRepository.Create(ctx, problem)
}
