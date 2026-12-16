package problemsrepo

import (
	"encoding/json"
	"fmt"
	"time"
	"uuid"

	"github.com/markgredasov/viewcode-problems/internal/domain"
)

type record struct {
	ID          string      `db:"id"`
	Slug        string      `db:"slug"`
	Name        string      `db:"name"`
	Description string      `db:"description"`
	Difficulty  string      `db:"difficulty"`
	Categories  []string    `db:"categories"`
	Examples    exampleRows `db:"examples"`
	IsPublished bool        `db:"is_published"`
	CreatedAt   time.Time   `db:"created_at"`
	UpdatedAt   time.Time   `db:"updated_at"`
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

	examples := make([]domain.Example, len(r.Examples))
	for i, ex := range r.Examples {
		examples[i] = domain.Example{
			Input:       ex.Input,
			Output:      ex.Output,
			Explanation: ex.Explanation,
		}
	}

	return domain.Problem{
		ID:          id,
		Slug:        r.Slug,
		Name:        r.Name,
		Description: r.Description,
		Difficulty:  difficulty,
		Categories:  categories,
		Examples:    examples,
		IsPublished: r.IsPublished,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}, nil
}

func toDomains(rs []record) ([]domain.Problem, error) {
	problems := make([]domain.Problem, len(rs))
	for i, r := range rs {
		p, err := toDomain(r)
		if err != nil {
			return []domain.Problem{}, err
		}
		problems[i] = p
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

type exampleRows []exampleRow

func (e *exampleRows) Scan(src interface{}) error {
	var data []byte
	switch v := src.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("unsupported type for exampleRows: %T", src)
	}
	return json.Unmarshal(data, e)
}

func marshalExamples(examples []domain.Example) ([]byte, error) {
	rows := make([]exampleRow, 0, len(examples))
	for _, e := range examples {
		rows = append(rows, exampleRow{Input: e.Input, Output: e.Output, Explanation: e.Explanation})
	}

	return json.Marshal(rows)
}
