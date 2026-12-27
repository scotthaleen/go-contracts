package local

import (
	"context"
	"net/http"

	life "example.com/checkcases/internal/app"
)

func work(context.Context) {}

var start = life.WithOnStart(func(ctx context.Context) error {
	go work(ctx) // want "APP001"
	return nil
})

func handle(w http.ResponseWriter, r *http.Request) {
	_ = life.MustGet[string](r.Context()) // want "APP002"
}
