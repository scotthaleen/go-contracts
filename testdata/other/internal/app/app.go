package app

import "context"

func Get[T any](ctx context.Context) (T, bool) {
	v, ok := ctx.Value((*T)(nil)).(T)
	return v, ok
}
