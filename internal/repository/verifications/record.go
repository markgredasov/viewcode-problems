package verificationrepo

import (
	"time"

	"github.com/markgredasov/viewcode-problems/internal/domain"
)

type record struct {
	ID           string    `db:"id"`
	ProblemID    string    `db:"problem_id"`
	Code         string    `db:"tests_code"`
	Language     string    `db:"lang"`
	CreatedAt    time.Time `db:"created_at"`
	TestsNumber  int       `db:"total_number"`
	CodeTemplate *string   `db:"code_template"`
}

func toDomain(r record) (domain.Verification, error) {
	verificationModel, err := domain.NewVerification(r.ID, r.ProblemID, r.Code, r.Language, r.CreatedAt, r.TestsNumber)
	if err != nil {
		return domain.Verification{}, err
	}

	if err = verificationModel.WithCodeTemplate(r.CodeTemplate); err != nil {
		return domain.Verification{}, err
	}

	return verificationModel, nil
}
