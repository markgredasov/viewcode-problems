package verificationservice

import (
	"context"

	"github.com/markgredasov/viewcode-problems/internal/domain"
)

type Service struct {
	repo repo
}

type repo interface {
	Create(ctx context.Context, verification domain.Verification) (domain.Verification, error)
	CreateWithCodeTemplate(ctx context.Context, verification domain.Verification) (domain.Verification, error)
	GetByProblemIDAndLanguage(ctx context.Context, problemID string, language domain.Language) (domain.Verification, error)
}

func New(repo repo) *Service {
	return &Service{
		repo: repo,
	}
}
