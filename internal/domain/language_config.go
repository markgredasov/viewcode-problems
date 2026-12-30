package domain

import (
	"time"
	"uuid"
)

type ExecutionLimits struct {
	TimeLimitMs   int32
	MemoryLimitMb int32
}

type LanguageConfig struct {
	ID            uuid.UUID
	ProblemID     uuid.UUID
	Language      Language
	CodeTemplate  string
	TestsCode     string
	ExpectedTests int32
	Limits        ExecutionLimits
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
