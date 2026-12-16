package domain

import (
	"fmt"
	"unicode/utf8"

	errs "github.com/markgredasov/viewcode-platform/errors"
)

type Publication string

const (
	PublicationAny       Publication = "ANY"
	PublicationPublished Publication = "PUBLISHED"
	PublicationDraft     Publication = "DRAFT"

	maxDifficultiesNumber = 3
	maxCategoriesNumber   = 10
	maxNameQueryLen       = 100
)

type ProblemFilter struct {
	Difficulties []Difficulty
	Categories   []Category
	NameQuery    string
	Publication  Publication
}

func NewProblemFilter(difficulties []Difficulty, categories []Category,
	nameQuery string, publication Publication,
) (ProblemFilter, error) {
	difficulties = getUniqueDifficulties(difficulties)
	categories = getUniqueCategories(categories)

	filter := ProblemFilter{
		Difficulties: difficulties,
		Categories:   categories,
		NameQuery:    nameQuery,
		Publication:  publication,
	}

	if err := filter.validate(); err != nil {
		msg := fmt.Sprintf("validate problem filter: %v", err)
		return ProblemFilter{}, errs.Validation(msg)
	}

	return filter, nil
}

func getUniqueDifficulties(ds []Difficulty) []Difficulty {
	dMap := make(map[Difficulty]struct{})
	for _, d := range ds {
		dMap[d] = struct{}{}
	}

	res := make([]Difficulty, 0, len(ds))
	for d := range dMap {
		res = append(res, d)
	}

	return res
}

func getUniqueCategories(cs []Category) []Category {
	cMap := make(map[Category]struct{})
	for _, c := range cs {
		cMap[c] = struct{}{}
	}

	res := make([]Category, 0, len(cs))
	for c := range cMap {
		res = append(res, c)
	}

	return res
}

func (p ProblemFilter) validate() error {
	if len(p.Difficulties) > maxDifficultiesNumber {
		return fmt.Errorf("too many difficulties")
	}

	if len(p.Categories) > maxCategoriesNumber {
		return fmt.Errorf("too many categories")
	}

	if count := utf8.RuneCountInString(p.NameQuery); count > maxNameQueryLen {
		return fmt.Errorf("name query is too large")
	}

	return nil
}
