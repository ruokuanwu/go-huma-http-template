package requestid

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func New() string {
	return fmt.Sprintf("huma-%s", uuid.New().String())
}

type contextKey struct{}

func WithContext(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}

func FromContext(ctx context.Context) string {
	id, _ := ctx.Value(contextKey{}).(string)
	return id
}
