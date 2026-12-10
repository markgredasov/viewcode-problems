package problemsrepo

import (
	"encoding/json"
	"fmt"
	"time"
	"uuid"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-problems/internal/domain"
)

type record struct {
	ID          string    `db:"id"`
	Slug        string    `db:"slug"`
	Name        string    `db:"name"`
	Description string    `db:"description"`
	Difficulty  string    `db:"difficulty"`
	Categories  []string  `db:"categories"`
	IsPublished bool      `db:"is_published"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

func toDomain(r record) (domain.Problem, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return domain.Problem{}, fmt.Errorf("parse id: %s", r.ID)
	}

	difficulty, err := domain.NewDifficulty(r.Difficulty)
	if err != nil {
		return domain.Problem{}, err
	}

	categories := make([]domain.Category, len(r.Categories))
	for i, c := range r.Categories {
		category, err := domain.NewCategory(c)
		if err != nil {
			return domain.Problem{}, err
		}
		categories[i] = category
	}

	return domain.Problem{
		ID:          id,
		Slug:        r.Slug,
		Name:        r.Name,
		Description: r.Description,
		Difficulty:  difficulty,
		Categories:  categories,
		IsPublished: r.IsPublished,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}, nil
}

func toDomains(r []record) ([]domain.Problem, error) {
	problems := make([]domain.Problem, len(r))
	for i := range r {
		problem, err := toDomain(r[i])
		if err != nil {
			return nil, errs.Internal("scan model", err)
		}
		problems[i] = problem
	}
	return problems, nil
}

func categoriesToStrings(cs []domain.Category) []string {
	strs := make([]string, len(cs))
	for i, c := range cs {
		strs[i] = c.String()
	}
	return strs
}

type exampleRow struct {
	Input       string `json:"input"`
	Output      string `json:"output"`
	Explanation string `json:"explanation"`
}

func marshalExamples(examples []domain.Example) ([]byte, error) {
	rows := make([]exampleRow, 0, len(examples))
	for _, e := range examples {
		rows = append(rows, exampleRow{Input: e.Input, Output: e.Output, Explanation: e.Explanation})
	}

	return json.Marshal(rows)
}
