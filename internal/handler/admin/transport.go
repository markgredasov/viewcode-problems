package problemadminhandler

import (
	"context"

	"github.com/markgredasov/viewcode-problems/internal/domain"
	problemsv1 "github.com/markgredasov/viewcode-problems/pkg/api/v1/problems"
)

type Handler struct {
	problemsv1.UnimplementedProblemAdminServiceServer
	service service
}

type service interface {
	CreateProblem(ctx context.Context, params domain.ProblemParams) (domain.Problem, error)
	SetProblemPublished(ctx context.Context, id string, published bool) (domain.Problem, error)
}

func New(s service) *Handler {
	return &Handler{
		service: s,
	}
}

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

func (h *Handler) SetProblemPublished(ctx context.Context, req *problemsv1.AdminSetProblemPublishedRequest) (*problemsv1.AdminProblem, error) {
	problem, err := h.service.SetProblemPublished(ctx, req.GetId(), req.GetPublished())
	if err != nil {
		return nil, err
	}

	return toProtoProblem(problem)
}
