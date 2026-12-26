package ports

import (
	"context"
)

type ValidationInterface interface {
	Validation(ctx context.Context, b []byte, u uint16) bool
}