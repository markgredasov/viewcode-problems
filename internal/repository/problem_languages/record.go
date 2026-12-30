package problemlanguagesrepo

import (
	"time"
	"uuid"

	"github.com/markgredasov/viewcode-problems/internal/domain"
)

type record struct {
	ID            uuid.UUID `db:"id"`
	ProblemID     uuid.UUID `db:"problem_id"`
	Language      string    `db:"lang"`
	CodeTemplate  string    `db:"code_template"`
	TestsCode     string    `db:"tests_code"`
	ExpectedTests int32     `db:"total_number"`
	TimeLimitMs   int32     `db:"time_limit_ms"`
	MemoryLimitMb int32     `db:"memory_limit_mb"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
}

func toDomain(r record) (domain.LanguageConfig, error) {
	language, err := domain.NewLanguage(r.Language)
	if err != nil {
		return domain.LanguageConfig{}, err
	}

	return domain.LanguageConfig{
		ID:            r.ID,
		ProblemID:     r.ProblemID,
		Language:      language,
		CodeTemplate:  r.CodeTemplate,
		TestsCode:     r.TestsCode,
		ExpectedTests: r.ExpectedTests,
		Limits: domain.ExecutionLimits{
			TimeLimitMs:   r.TimeLimitMs,
			MemoryLimitMb: r.MemoryLimitMb,
		},
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}, nil
}
