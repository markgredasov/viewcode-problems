package problemservice

import (
	"context"

	"github.com/markgredasov/viewcode-problems/internal/domain"
)

func (s *ProblemsService) GetAll(ctx context.Context, complexity *string, categories *[]string) ([]domain.Problem, error) {
	var complexityValueObj domain.Complexity
	if complexity != nil {
		val, err := domain.NewComplexity(*complexity)
		if err != nil {
			return []domain.Problem{}, err
		}
		complexityValueObj = val
	}

	var categoriesValueObj []domain.Category
	if categories != nil {
		val, err := domain.ConvertToValueObjsArray(*categories, domain.NewCategory)
		if err != nil {
			return []domain.Problem{}, err
		}
		categoriesValueObj = val
	}

	return s.problemsRepository.GetAll(ctx, complexityValueObj.String(), domain.ConvertFromValueObjsArray(categoriesValueObj))
}
