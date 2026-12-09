package verificationservice

import (
	"context"
	"fmt"
	"uuid"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-problems/internal/domain"
)

func (s *Service) GetByProblemIDAndLanguage(ctx context.Context, problemID, language string) (domain.Verification, error) {
	languageValueObj, err := domain.NewLanguage(language)
	if err != nil {
		return domain.Verification{}, err
	}

	if _, err = uuid.Parse(problemID); err != nil {
		return domain.Verification{}, fmt.Errorf("invalid uuid: %w: %w", err, errs.ErrInvalidArgument)
	}

	return s.repo.GetByProblemIDAndLanguage(ctx, problemID, languageValueObj)
}
