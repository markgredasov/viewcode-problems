package problemadminhandler

import (
	"context"

	"github.com/markgredasov/viewcode-problems/internal/domain"
	commondto "github.com/markgredasov/viewcode-problems/internal/handler/dto"
	problemsv1 "github.com/markgredasov/viewcode-problems/pkg/api/v1/problems"
)

type Handler struct {
	problemsv1.UnimplementedProblemAdminServiceServer
	service service
}

type service interface {
	CreateProblem(ctx context.Context, params domain.ProblemParams) (domain.Problem, error)
	SetProblemPublished(ctx context.Context, id string, published bool) (domain.Problem, error)
	DeleteProblem(ctx context.Context, id string) error
	ListProblems(ctx context.Context, filter domain.ProblemFilter, pagination domain.Pagination) ([]domain.Problem, error)
	GetProblem(ctx context.Context, id string) (domain.Problem, error)
	UpsertLanguageConfig(ctx context.Context, id string, cfg domain.LanguageConfig) (domain.LanguageConfig, error)
	DeleteLanguageConfig(ctx context.Context, problemID string, language domain.Language) error
}

// New создает хэндлер запросов администратора по взаимодействию с задачами
func New(s service) *Handler {
	return &Handler{
		service: s,
	}
}

// CreateProblem создает задачу, не публикуя ее (is_published = false)
func (h *Handler) CreateProblem(ctx context.Context, req *problemsv1.AdminCreateProblemRequest) (*problemsv1.AdminProblem, error) {
	params, err := toNewProblemParams(req)
	if err != nil {
		return nil, err
	}

	problem, err := h.service.CreateProblem(ctx, params)
	if err != nil {
		return nil, err
	}

	return toProtoProblem(problem)
}

// SetProblemPublished публикует задачу, чтобы она была доступна другим пользователям
func (h *Handler) SetProblemPublished(ctx context.Context, req *problemsv1.AdminSetProblemPublishedRequest) (*problemsv1.AdminProblem, error) {
	problem, err := h.service.SetProblemPublished(ctx, req.GetId(), req.GetPublished())
	if err != nil {
		return nil, err
	}

	return toProtoProblem(problem)
}

// DeleteProblem удаляет задачу по ее ID
func (h *Handler) DeleteProblem(ctx context.Context, req *problemsv1.AdminDeleteProblemRequest) (*problemsv1.AdminDeleteProblemResponse, error) {
	if err := h.service.DeleteProblem(ctx, req.GetId()); err != nil {
		return nil, err
	}

	return nil, nil
}

// GetProblem возвращает задачу по ее ID
func (h *Handler) GetProblem(ctx context.Context, req *problemsv1.AdminGetProblemRequest) (*problemsv1.AdminProblem, error) {
	problem, err := h.service.GetProblem(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	return toProtoProblem(problem)
}

// ListProblems возвращает задачи с поддержкой пагинации и фильтрации
func (h *Handler) ListProblems(ctx context.Context, req *problemsv1.AdminListProblemsRequest) (*problemsv1.AdminListProblemsResponse, error) {
	filter, err := toNewProblemFilter(req.GetFilter(), req.GetPublication())
	if err != nil {
		return nil, err
	}
	pagination := domain.NewPagination(req.GetPage(), req.GetPageSize())

	problems, err := h.service.ListProblems(ctx, filter, pagination)
	if err != nil {
		return nil, err
	}

	return toAdminListProblemsReponse(problems)
}

// UpsertLanguageConfig создает конфигурацию языка, привязанную к конкретной задаче, либо обновляет существующую
func (h *Handler) UpsertLanguageConfig(ctx context.Context, req *problemsv1.AdminUpsertLanguageConfigRequest) (*problemsv1.LanguageConfig, error) {
	cfg, err := toLanguageConfigDomain(req.GetConfig())
	if err != nil {
		return nil, err
	}

	saved, err := h.service.UpsertLanguageConfig(ctx, req.GetProblemId(), cfg)
	if err != nil {
		return nil, err
	}

	return toLanguageConfigProto(saved)
}

// DeleteLanguageConfig удаляет конфигурацию языка по ProblemID и Language
func (h *Handler) DeleteLanguageConfig(
	ctx context.Context, req *problemsv1.AdminDeleteLanguageConfigRequest,
) (*problemsv1.AdminDeleteLanguageConfigResponse, error) {
	language, err := commondto.FromProtoLanguage(req.GetLanguage())
	if err != nil {
		return nil, err
	}

	if err := h.service.DeleteLanguageConfig(ctx, req.GetProblemId(), language); err != nil {
		return nil, err
	}

	return &problemsv1.AdminDeleteLanguageConfigResponse{}, nil
}
