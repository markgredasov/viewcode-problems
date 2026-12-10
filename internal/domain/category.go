package domain

import (
	"fmt"

	errs "github.com/markgredasov/viewcode-platform/errors"
)

type Category string

const (
	CategoryArray            Category = "array"
	CategoryHashMap          Category = "hash_map"
	CategoryTwoPointers      Category = "two_pointers"
	CategoryStack            Category = "stack"
	CategoryBinarySearch     Category = "binary_search"
	CategorySlidingWindow    Category = "sliding_window"
	CategoryLinkedList       Category = "linked_list"
	CategoryTree             Category = "tree"
	CategoryTrie             Category = "trie"
	CategoryBacktracking     Category = "backtracking"
	CategoryHeap             Category = "heap"
	CategoryOneDimensionalDP Category = "1d_dynamic_programming"
	CategoryTwoDimensionalDP Category = "2d_dynamic_programming"
	CategoryBitManipulation  Category = "bit_manipulation"
	CategoryMath             Category = "math"
	CategoryGraph            Category = "graph"
	CategoryAdvancedGraph    Category = "advanced_graph"
	CategoryGreedy           Category = "greedy"
	CategoryInterval         Category = "interval"
)

func NewCategory(c string) (Category, error) {
	category := Category(c)
	if !category.IsValid() {
		msg := fmt.Sprintf("invalid category: %s", c)
		return "", errs.Validation(msg)
	}

	return category, nil
}

func (c Category) String() string {
	return string(c)
}

func (c Category) IsValid() bool {
	switch c {
	case CategoryArray, CategoryHashMap, CategoryTwoPointers, CategoryStack, CategoryBinarySearch,
		CategorySlidingWindow, CategoryLinkedList, CategoryTree, CategoryTrie, CategoryBacktracking,
		CategoryHeap, CategoryOneDimensionalDP, CategoryTwoDimensionalDP, CategoryBitManipulation,
		CategoryMath, CategoryGraph, CategoryAdvancedGraph, CategoryGreedy, CategoryInterval:
		return true
	}
	return false
}
