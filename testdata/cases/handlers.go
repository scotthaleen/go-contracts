package cases

import (
	"context"
	"net/http"
	"time"

	app "github.com/scotthaleen/go-app"
)

type service[T any] struct{ value T }

func run(context.Context) {}
func (s *service[T]) Start(ctx context.Context) error {
	s.value = app.MustGet[T](ctx)
	a := ctx
	go run(a)                // want "APP001: goroutine uses startup context a"
	go func() { run(ctx) }() // want "APP001: goroutine uses startup context ctx"
	runtime := app.MustGet[app.RuntimeContext](ctx)
	go run(runtime)
	go run(app.MustGet[app.RuntimeContext](ctx))
	go func(ctx context.Context) { run(ctx) }(runtime)
	return nil
}

func initWorker(c context.Context) error {
	child, cancel := context.WithTimeout(c, time.Second)
	defer cancel()
	go run(child)                                // want "APP001"
	go run(context.WithValue(c, struct{}{}, 42)) // want "APP001"
	runtime := app.MustGet[app.RuntimeContext](c)
	lifetime, stop := context.WithCancel(runtime)
	defer stop()
	go run(lifetime)
	run(c)
	alias := c
	go run(alias) // want "APP001"
	return nil
}

func (s *service[T]) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = app.MustGet[T](r.Context()) // want "APP002"
	_ = r.Header.Get("X-Request-ID")
}

func routes(ctx context.Context) http.Handler {
	cfg := app.MustGet[string](ctx)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = app.Get[string](r.Context()) // want "APP002"
		_, _ = w.Write([]byte(cfg))
	})
}

type unrelated struct{}

func (unrelated) Start(ctx context.Context) error {
	go run(ctx)
	return nil
}
