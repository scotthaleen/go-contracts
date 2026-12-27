package cases

import (
	"context"

	life "github.com/scotthaleen/go-app"
)

func setup(s *service[int]) {
	_ = life.WithOnStart(s.Start)
	_ = life.WithOnStart(s.Start)
	_ = life.WithOnStart(initWorker)
	_ = life.WithOnStart(func(start context.Context) error {
		go run(start) // want "APP001: goroutine uses startup context start"
		return nil
	})
}
