package verificationservice

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/google/uuid"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-problems/internal/domain"
)

func (s *Service) Create(ctx context.Context, verification domain.Verification, format, codeTemplate *string) (domain.Verification, error) {
	if format == nil {
		return domain.Verification{}, fmt.Errorf("no format provided: %w", errs.ErrInvalidArgument)
	}

	if codeTemplate != nil {
		if err := verification.WithCodeTemplate(codeTemplate); err != nil {
			return domain.Verification{}, err
		}
	}

	formatStr := *format
	verification.ID = uuid.NewString()

	switch formatStr {
	case "base64":
		b, err := base64.StdEncoding.DecodeString(verification.Code.String())
		if err != nil {
			return domain.Verification{}, fmt.Errorf("decode code value: %w", errs.ErrInvalidArgument)
		}

		decoded, err := domain.NewCode(string(b))
		if err != nil {
			return domain.Verification{}, err
		}

		verification.Code = decoded

		if verification.CodeTemplate != nil {
			return s.repo.CreateWithCodeTemplate(ctx, verification)
		}

		return s.repo.Create(ctx, verification)
	default:
		return domain.Verification{}, fmt.Errorf("invalid format: %w", errs.ErrInvalidArgument)
	}
}
