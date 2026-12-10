package domain

import (
	"fmt"
	"regexp"
	"slices"
	"time"
	"unicode/utf8"
	"uuid"

	errs "github.com/markgredasov/viewcode-platform/errors"
)

const (
	minSlugLen = 1
	maxSlugLen = 100

	minNameLen = 1
	maxNameLen = 70

	minDescriptionLen = 1
	maxDescriptionLen = 1_000

	maxExamples = 5
)

var slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type Example struct {
	Input       string
	Output      string
	Explanation string
}

type Problem struct {
	ID          uuid.UUID
	Slug        string
	Name        string
	Description string
	Difficulty  Difficulty
	Categories  []Category
	Examples    []Example
	IsPublished bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ProblemParams struct {
	Slug        string
	Name        string
	Description string
	Difficulty  Difficulty
	Categories  []Category
	Examples    []Example
}

func NewProblem(id uuid.UUID, now time.Time, p ProblemParams) (Problem, error) {
	if err := p.validate(); err != nil {
		return Problem{}, fmt.Errorf("validate problem params: %w", err)
	}

	return Problem{
		ID:          id,
		Slug:        p.Slug,
		Name:        p.Name,
		Description: p.Description,
		Difficulty:  p.Difficulty,
		Categories:  slices.Clone(p.Categories),
		Examples:    slices.Clone(p.Examples),
		IsPublished: false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (p ProblemParams) validate() error {
	if slugLen := utf8.RuneCountInString(p.Slug); slugLen > maxSlugLen || slugLen < minSlugLen ||
		!slugRe.MatchString(p.Slug) {
		msg := fmt.Sprintf("invalid slug: %s", p.Slug)
		return errs.Validation(msg)
	}

	if nameLen := utf8.RuneCountInString(p.Name); nameLen > maxNameLen || nameLen < minNameLen {
		return errs.Validation("invalid name len")
	}

	if descLen := utf8.RuneCountInString(p.Description); descLen > maxDescriptionLen || descLen < minDescriptionLen {
		return errs.Validation("invalid description len")
	}

	if !p.Difficulty.IsValid() {
		msg := fmt.Sprintf("invalid difficulty: %s", p.Difficulty.String())
		return errs.Validation(msg)
	}

	seen := make(map[Category]struct{}, len(p.Categories))

	for _, c := range p.Categories {
		if !c.IsValid() {
			msg := fmt.Sprintf("invalid category: %s", c.String())
			return errs.Validation(msg)
		}

		if _, dup := seen[c]; dup {
			msg := fmt.Sprintf("duplicate category: %s", c.String())
			return errs.Validation(msg)
		}
	}

	if len(p.Examples) > maxExamples {
		return errs.Validation("too many examples")
	}

	return nil
}
