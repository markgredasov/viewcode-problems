package problemservice

import (
	"context"
	"fmt"
	"time"
	"uuid"

	errs "github.com/markgredasov/viewcode-platform/errors"

	"github.com/markgredasov/viewcode-problems/internal/domain"
)

type Service struct {
	repo        repo
	clock       clock
	idGenerator idGenerator
}

type repo interface {
	Create(ctx context.Context, problem domain.Problem) error
	SetProblemPublished(ctx context.Context, id uuid.UUID, published bool) (domain.Problem, error)
	DeleteProblem(ctx context.Context, id uuid.UUID) error
	GetProblem(ctx context.Context, id uuid.UUID) (domain.Problem, error)
	ListProblems(ctx context.Context, filter domain.ProblemFilter, limit, offset uint64) ([]domain.Problem, error)
}

type clock interface {
	Now() time.Time
}

type idGenerator interface {
	NewID() uuid.UUID
	Parse(string) (uuid.UUID, error)
}

// New создает сервисный слой задач по переданному репозиторию, clock и idGenerator
func New(r repo, c clock, g idGenerator) *Service {
	return &Service{
		repo:        r,
		clock:       c,
		idGenerator: g,
	}
}

// CreateProblem создает проблему, валидируя ее и сохраняя в репозитории
func (s *Service) CreateProblem(ctx context.Context, params domain.ProblemParams) (domain.Problem, error) {
	problem, err := domain.NewProblem(s.idGenerator.NewID(), s.clock.Now(), params)
	if err != nil {
		return domain.Problem{}, fmt.Errorf("create domain problem: %w", err)
	}

	if err := s.repo.Create(ctx, problem); err != nil {
		return domain.Problem{}, fmt.Errorf("create problem in repo: %w", err)
	}

	return problem, nil
}

// SetProblemPubished публикует проблему, валидируя ее ID
func (s *Service) SetProblemPublished(ctx context.Context, id string, published bool) (domain.Problem, error) {
	parsedID, err := s.idGenerator.Parse(id)
	if err != nil {
		msg := fmt.Sprintf("parse id=%s: %v", id, err)
		return domain.Problem{}, errs.Validation(msg)
	}

	return s.repo.SetProblemPublished(ctx, parsedID, published)
}

// DeleteProblem удаляет проблему, валидируя ее ID
func (s *Service) DeleteProblem(ctx context.Context, id string) error {
	parsedID, err := s.idGenerator.Parse(id)
	if err != nil {
		msg := fmt.Sprintf("parse id=%s: %v", id, err)
		return errs.Validation(msg)
	}

	return s.repo.DeleteProblem(ctx, parsedID)
}

// GetProblem возвращает проблему из репозитория по ее ID, валидируя его
func (s *Service) GetProblem(ctx context.Context, id string) (domain.Problem, error) {
	parsedID, err := s.idGenerator.Parse(id)
	if err != nil {
		msg := fmt.Sprintf("parse id=%s: %v", id, err)
		return domain.Problem{}, errs.Validation(msg)
	}

	return s.repo.GetProblem(ctx, parsedID)
}

// ListProblems возвращает проблемы из репозитория по заданным фильтрам
func (s *Service) ListProblems(ctx context.Context, filter domain.ProblemFilter, pagination domain.Pagination) ([]domain.Problem, error) {
	offset, limit, err := pagination.GetOffsetLimit()
	if err != nil {
		return []domain.Problem{}, err
	}

	return s.repo.ListProblems(ctx, filter, limit, offset)
}
