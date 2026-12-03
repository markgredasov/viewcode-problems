package sandbox

import (
	"context"
	"fmt"
)

func (s *sandbox) executeTests(ctx context.Context, request executionRequest) (*executionResult, error) {
	result, err := s.executeTests(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("execute tests: %w", err)
	}

	return result, nil
}
