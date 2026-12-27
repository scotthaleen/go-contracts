package app

import "context"

func WithOnStart(fn func(context.Context) error) func(context.Context) error { return fn }

func MustGet[T any](ctx context.Context) T { return ctx.Value((*T)(nil)).(T) }
