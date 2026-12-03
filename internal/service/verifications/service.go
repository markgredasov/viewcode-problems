package verificationservice

import (
	"context"

	"github.com/markgredasov/viewcode-problems/internal/model"
)

type VerificationsService struct {
	verificationsRepository VerificationsRepository
}

type VerificationsRepository interface {
	Create(ctx context.Context, verification model.Verification) (model.Verification, error)
	CreateWithCodeTemplate(ctx context.Context, verification model.Verification) (model.Verification, error)
	GetByProblemIDAndLanguage(ctx context.Context, problemID string, language model.Language) (model.Verification, error)
}

func New(repo VerificationsRepository) *VerificationsService {
	return &VerificationsService{
		verificationsRepository: repo,
	}
}
