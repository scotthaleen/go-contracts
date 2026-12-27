package edges

import (
	"context"

	app "github.com/scotthaleen/go-app"
)

func consume(context.Context) {}

func generic[T any](ctx context.Context) error {
	go consume(ctx) // want "APP001"
	return nil
}

func pair[T, U any](ctx context.Context) error {
	go consume(ctx) // want "APP001"
	return nil
}

func factory(ctx context.Context) app.ComponentFunc {
	go consume(ctx)
	return nil
}

func register() {
	_ = app.WithOnStart(generic[int])
	_ = app.WithOnStart(pair[int, string])
	_ = app.WithOnStart(factory(context.Background()))
	_ = app.WithOnStart(app.ComponentFunc(func(ctx context.Context) error {
		go consume(ctx) // want "APP001"
		return nil
	}))
	_ = app.WithOnStart(func(ctx context.Context) error {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		go consume(ctx) // want "APP001"
		return nil
	})
	_ = app.WithOnStart(func(ctx context.Context) error {
		go consume(context.Context(ctx)) // want "APP001"
		go consume(context.WithoutCancel(ctx))
		go consume(app.MustGet[app.RuntimeContext](ctx).Context)
		go func() {
			go consume(ctx) // want "APP001"
		}()
		return nil
	})
	_ = app.WithOnStart(func(ctx context.Context) error {
		ctx = app.MustGet[app.RuntimeContext](ctx).Context
		go consume(ctx)
		return nil
	})
	_ = app.WithOnStop(func(ctx context.Context) error {
		go consume(ctx)
		return nil
	})
}
