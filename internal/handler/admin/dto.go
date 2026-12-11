package problemadminhandler

import (
	"fmt"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/markgredasov/viewcode-problems/internal/domain"
	problemsv1 "github.com/markgredasov/viewcode-problems/pkg/api/v1/problems"
)

var (
	difficultyProtoToDomain map[problemsv1.Difficulty]domain.Difficulty = map[problemsv1.Difficulty]domain.Difficulty{
		problemsv1.Difficulty_DIFFICULTY_EASY:   domain.DifficultyEasy,
		problemsv1.Difficulty_DIFFICULTY_MEDIUM: domain.DifficultyMedium,
		problemsv1.Difficulty_DIFFICULTY_HARD:   domain.DifficultyHard,
	}

	difficultyDomainToProto map[domain.Difficulty]problemsv1.Difficulty = map[domain.Difficulty]problemsv1.Difficulty{
		domain.DifficultyEasy:   problemsv1.Difficulty_DIFFICULTY_EASY,
		domain.DifficultyMedium: problemsv1.Difficulty_DIFFICULTY_MEDIUM,
		domain.DifficultyHard:   problemsv1.Difficulty_DIFFICULTY_HARD,
	}

	//nolint:dupl // intentional: explicit bidirectional mapping
	categoryProtoToDomain map[problemsv1.Category]domain.Category = map[problemsv1.Category]domain.Category{
		problemsv1.Category_CATEGORY_ARRAY:                  domain.CategoryArray,
		problemsv1.Category_CATEGORY_HASH_MAP:               domain.CategoryHashMap,
		problemsv1.Category_CATEGORY_TWO_POINTERS:           domain.CategoryTwoPointers,
		problemsv1.Category_CATEGORY_STACK:                  domain.CategoryStack,
		problemsv1.Category_CATEGORY_BINARY_SEARCH:          domain.CategoryBinarySearch,
		problemsv1.Category_CATEGORY_SLIDING_WINDOW:         domain.CategorySlidingWindow,
		problemsv1.Category_CATEGORY_LINKED_LIST:            domain.CategoryLinkedList,
		problemsv1.Category_CATEGORY_TREE:                   domain.CategoryTree,
		problemsv1.Category_CATEGORY_TRIE:                   domain.CategoryTrie,
		problemsv1.Category_CATEGORY_BACKTRACKING:           domain.CategoryBacktracking,
		problemsv1.Category_CATEGORY_HEAP:                   domain.CategoryHeap,
		problemsv1.Category_CATEGORY_GRAPH:                  domain.CategoryGraph,
		problemsv1.Category_CATEGORY_DYNAMIC_PROGRAMMING_1D: domain.CategoryOneDimensionalDP,
		problemsv1.Category_CATEGORY_BIT_MANIPULATION:       domain.CategoryBitManipulation,
		problemsv1.Category_CATEGORY_MATH:                   domain.CategoryMath,
		problemsv1.Category_CATEGORY_DYNAMIC_PROGRAMMING_2D: domain.CategoryTwoDimensionalDP,
		problemsv1.Category_CATEGORY_ADVANCED_GRAPH:         domain.CategoryAdvancedGraph,
		problemsv1.Category_CATEGORY_GREEDY:                 domain.CategoryGreedy,
		problemsv1.Category_CATEGORY_INTERVAL:               domain.CategoryInterval,
	}

	//nolint:dupl // intentional: explicit bidirectional mapping
	categoryDomainToProto map[domain.Category]problemsv1.Category = map[domain.Category]problemsv1.Category{
		domain.CategoryArray:            problemsv1.Category_CATEGORY_ARRAY,
		domain.CategoryHashMap:          problemsv1.Category_CATEGORY_HASH_MAP,
		domain.CategoryTwoPointers:      problemsv1.Category_CATEGORY_TWO_POINTERS,
		domain.CategoryStack:            problemsv1.Category_CATEGORY_STACK,
		domain.CategoryBinarySearch:     problemsv1.Category_CATEGORY_BINARY_SEARCH,
		domain.CategorySlidingWindow:    problemsv1.Category_CATEGORY_SLIDING_WINDOW,
		domain.CategoryLinkedList:       problemsv1.Category_CATEGORY_LINKED_LIST,
		domain.CategoryTree:             problemsv1.Category_CATEGORY_TREE,
		domain.CategoryTrie:             problemsv1.Category_CATEGORY_TRIE,
		domain.CategoryBacktracking:     problemsv1.Category_CATEGORY_BACKTRACKING,
		domain.CategoryHeap:             problemsv1.Category_CATEGORY_HEAP,
		domain.CategoryGraph:            problemsv1.Category_CATEGORY_GRAPH,
		domain.CategoryOneDimensionalDP: problemsv1.Category_CATEGORY_DYNAMIC_PROGRAMMING_1D,
		domain.CategoryBitManipulation:  problemsv1.Category_CATEGORY_BIT_MANIPULATION,
		domain.CategoryMath:             problemsv1.Category_CATEGORY_MATH,
		domain.CategoryTwoDimensionalDP: problemsv1.Category_CATEGORY_DYNAMIC_PROGRAMMING_2D,
		domain.CategoryAdvancedGraph:    problemsv1.Category_CATEGORY_ADVANCED_GRAPH,
		domain.CategoryGreedy:           problemsv1.Category_CATEGORY_GREEDY,
		domain.CategoryInterval:         problemsv1.Category_CATEGORY_INTERVAL,
	}
)

func difficultyFromProto(d problemsv1.Difficulty) (domain.Difficulty, error) {
	difficulty, ok := difficultyProtoToDomain[d]
	if !ok {
		msg := fmt.Sprintf("cast proto to domain difficulty: %s", d.String())
		return domain.Difficulty(""), errs.Validation(msg)
	}

	return difficulty, nil
}

func categoryFromProto(c problemsv1.Category) (domain.Category, error) {
	category, ok := categoryProtoToDomain[c]
	if !ok {
		msg := fmt.Sprintf("cast proto to domain category: %s", c.String())
		return domain.Category(""), errs.Validation(msg)
	}

	return category, nil
}

func toNewProblemParams(req *problemsv1.AdminCreateProblemRequest) (domain.ProblemParams, error) {
	difficulty, err := difficultyFromProto(req.GetDifficulty())
	if err != nil {
		return domain.ProblemParams{}, err
	}

	categories := make([]domain.Category, len(req.GetCategories()))
	for i, c := range req.GetCategories() {
		category, err := categoryFromProto(c)
		if err != nil {
			return domain.ProblemParams{}, err
		}
		categories[i] = category
	}

	examples := make([]domain.Example, len(req.GetExamples()))
	for i, e := range req.GetExamples() {
		example := domain.Example{Input: e.Input, Output: e.Output, Explanation: e.Explanation}
		examples[i] = example
	}

	return domain.ProblemParams{
		Slug:        req.GetSlug(),
		Name:        req.GetName(),
		Description: req.GetDescription(),
		Difficulty:  difficulty,
		Categories:  categories,
		Examples:    examples,
	}, nil
}

func difficultyToProto(d domain.Difficulty) (problemsv1.Difficulty, error) {
	difficulty, ok := difficultyDomainToProto[d]
	if !ok {
		msg := fmt.Sprintf("cast domain difficulty to proto: %s", d.String())
		return -1, errs.Validation(msg)
	}
	return difficulty, nil
}

func categoryToProto(c domain.Category) (problemsv1.Category, error) {
	category, ok := categoryDomainToProto[c]
	if !ok {
		msg := fmt.Sprintf("cast domain category to proto: %s", c.String())
		return -1, errs.Validation(msg)
	}
	return category, nil
}

func toProtoProblem(p domain.Problem) (*problemsv1.AdminProblem, error) {
	difficulty, err := difficultyToProto(p.Difficulty)
	if err != nil {
		return nil, err
	}

	categories := make([]problemsv1.Category, len(p.Categories))
	for i, c := range p.Categories {
		category, err := categoryToProto(c)
		if err != nil {
			return nil, err
		}
		categories[i] = category
	}

	examples := make([]*problemsv1.Example, len(p.Examples))
	for i, e := range p.Examples {
		example := &problemsv1.Example{Input: e.Input, Output: e.Output, Explanation: e.Explanation}
		examples[i] = example
	}

	problem := &problemsv1.Problem{
		Id:          p.ID.String(),
		Slug:        p.Slug,
		Name:        p.Name,
		Description: p.Description,
		Difficulty:  difficulty,
		Categories:  categories,
		Examples:    examples,
		IsPublished: p.IsPublished,
		CreatedAt:   timestamppb.New(p.CreatedAt),
		UpdatedAt:   timestamppb.New(p.UpdatedAt),
	}

	return &problemsv1.AdminProblem{
		Problem: problem,
	}, nil
}
