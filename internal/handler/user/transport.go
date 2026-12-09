package problemuserhandler

import (
	problemsv1 "github.com/markgredasov/viewcode-problems/pkg/api/v1/problems"
)

type Handler struct {
	problemsv1.UnimplementedProblemServiceServer
	service service
}

type service interface{}

func New(s service) *Handler {
	return &Handler{
		service: s,
	}
}
