package service

import (
	"context"
	"godiddy/internal/ports"
)

func Validate(p ports.ValidationInterface, ctx context.Context, b []byte, u uint16) bool {
	myValidation := p.Validation(ctx, b, u)
	return myValidation
}