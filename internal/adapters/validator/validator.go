package validator

import (
	"context"
)

type st struct {}

func (s st) Validation(ctx context.Context, b []byte, u uint16) bool {
	
	return true
}

