package edges

import (
	"net/http"

	. "github.com/scotthaleen/go-app"
)

type (
	writer  = http.ResponseWriter
	request = *http.Request
)

func handler(w writer, r request) {
	_, _ = Get[string](r.Context()) // want "APP002"
	_ = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = MustGet[int](r.Context()) // want "APP002"
	})
	_ = r.URL.Query().Get("id")
}
