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
	problemsRepo          problemsRepo
	problemsLanguagesRepo problemsLanguagesRepo
	clock                 clock
	idGenerator           idGenerator
}

type problemsRepo interface {
	Create(ctx context.Context, problem domain.Problem) error
	SetProblemPublished(ctx context.Context, id uuid.UUID, published bool) (domain.Problem, error)
	DeleteProblem(ctx context.Context, id uuid.UUID) error
	GetProblem(ctx context.Context, id uuid.UUID) (domain.Problem, error)
	ListProblems(ctx context.Context, filter domain.ProblemFilter, limit, offset uint64) ([]domain.Problem, error)
}

type problemsLanguagesRepo interface {
	UpsertLanguageConfig(ctx context.Context, cfg domain.LanguageConfig) (domain.LanguageConfig, error)
	DeleteLanguageConfig(ctx context.Context, problemID uuid.UUID, language domain.Language) error
}

type clock interface {
	Now() time.Time
}

type idGenerator interface {
	NewID() uuid.UUID
	Parse(string) (uuid.UUID, error)
}

// New создает сервисный слой задач по переданному репозиторию, clock и idGenerator
func New(pr problemsRepo, plr problemsLanguagesRepo, c clock, g idGenerator) *Service {
	return &Service{
		problemsRepo:          pr,
		problemsLanguagesRepo: plr,
		clock:                 c,
		idGenerator:           g,
	}
}

// CreateProblem создает проблему, валидируя ее и сохраняя в репозитории
func (s *Service) CreateProblem(ctx context.Context, params domain.ProblemParams) (domain.Problem, error) {
	problem, err := domain.NewProblem(s.idGenerator.NewID(), s.clock.Now(), params)
	if err != nil {
		return domain.Problem{}, fmt.Errorf("create domain problem: %w", err)
	}

	if err := s.problemsRepo.Create(ctx, problem); err != nil {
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

	return s.problemsRepo.SetProblemPublished(ctx, parsedID, published)
}

// DeleteProblem удаляет проблему, валидируя ее ID
func (s *Service) DeleteProblem(ctx context.Context, id string) error {
	parsedID, err := s.idGenerator.Parse(id)
	if err != nil {
		msg := fmt.Sprintf("parse id=%s: %v", id, err)
		return errs.Validation(msg)
	}

	return s.problemsRepo.DeleteProblem(ctx, parsedID)
}

// GetProblem возвращает проблему из репозитория по ее ID, валидируя его
func (s *Service) GetProblem(ctx context.Context, id string) (domain.Problem, error) {
	parsedID, err := s.idGenerator.Parse(id)
	if err != nil {
		msg := fmt.Sprintf("parse id=%s: %v", id, err)
		return domain.Problem{}, errs.Validation(msg)
	}

	return s.problemsRepo.GetProblem(ctx, parsedID)
}

// ListProblems возвращает проблемы из репозитория по заданным фильтрам
func (s *Service) ListProblems(ctx context.Context, filter domain.ProblemFilter, pagination domain.Pagination) ([]domain.Problem, error) {
	offset, limit, err := pagination.GetOffsetLimit()
	if err != nil {
		return []domain.Problem{}, err
	}

	return s.problemsRepo.ListProblems(ctx, filter, limit, offset)
}

// UpsertLanguageConfig сохраняет конфигурацию языка к проблеме, ID которой валидируется.
// Если конфигурация для задачи и языка существует, обновляет существующую.
func (s *Service) UpsertLanguageConfig(ctx context.Context, id string, cfg domain.LanguageConfig) (domain.LanguageConfig, error) {
	parsedID, err := s.idGenerator.Parse(id)
	if err != nil {
		msg := fmt.Sprintf("parse id=%s: %v", id, err)
		return domain.LanguageConfig{}, errs.Validation(msg)
	}
	cfg.ProblemID = parsedID

	cfg.ID = s.idGenerator.NewID()
	cfg.CreatedAt = s.clock.Now()

	return s.problemsLanguagesRepo.UpsertLanguageConfig(ctx, cfg)
}

// DeleteLanguageConfig валидирует и приводит в доменный тип problemID,
// а также удаляет LanguageConfig из базы данных.
func (s *Service) DeleteLanguageConfig(ctx context.Context, problemID string, language domain.Language) error {
	parsedProblemID, err := s.idGenerator.Parse(problemID)
	if err != nil {
		msg := fmt.Sprintf("parse problem_id=%s: %v", problemID, err)
		return errs.Validation(msg)
	}

	return s.problemsLanguagesRepo.DeleteLanguageConfig(ctx, parsedProblemID, language)
}
