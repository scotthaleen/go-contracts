package other

import (
	"net/http"

	"example.com/checkcases/other/internal/app"
)

func handle(w http.ResponseWriter, r *http.Request) {
	_, _ = app.Get[string](r.Context())
}
