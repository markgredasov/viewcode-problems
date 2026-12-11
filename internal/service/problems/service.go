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
}

type clock interface {
	Now() time.Time
}

type idGenerator interface {
	NewID() uuid.UUID
	Parse(string) (uuid.UUID, error)
}

func New(r repo, c clock, g idGenerator) *Service {
	return &Service{
		repo:        r,
		clock:       c,
		idGenerator: g,
	}
}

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

func (s *Service) SetProblemPublished(ctx context.Context, id string, published bool) (domain.Problem, error) {
	parsedID, err := s.idGenerator.Parse(id)
	if err != nil {
		msg := fmt.Sprintf("parse id=%s: %v", id, err)
		return domain.Problem{}, errs.Validation(msg)
	}

	return s.repo.SetProblemPublished(ctx, parsedID, published)
}
