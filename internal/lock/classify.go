package lock

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("airlock retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	// 保留原 err 供跨层定位；ErrRetryable 仍可被 errors.Is 命中，分类不变。
	return fmt.Errorf("%s: %w: %w", op, ErrRetryable, err)
}

func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	return "terminal"
}
