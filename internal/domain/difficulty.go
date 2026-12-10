package domain

import (
	"fmt"

	errs "github.com/markgredasov/viewcode-platform/errors"
)

type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

func NewDifficulty(d string) (Difficulty, error) {
	difficulty := Difficulty(d)
	if !difficulty.IsValid() {
		msg := fmt.Sprintf("invalid complexity rate: %s", d)
		return "", errs.Validation(msg)
	}

	return difficulty, nil
}

func (d Difficulty) String() string {
	return string(d)
}

func (d Difficulty) IsValid() bool {
	switch d {
	case DifficultyEasy, DifficultyMedium, DifficultyHard:
		return true
	}

	return false
}
