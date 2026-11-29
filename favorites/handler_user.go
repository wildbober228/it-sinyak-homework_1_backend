package favorites

import (
	"net/http"

	"github.com/wildbober228/it-sinyak-homework_1_backend/web"
)

func withUser(currentUser userFinder, handle userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, err := currentUser(r)
		if err != nil {
			web.WriteError(w, err)

			return
		}

		handle(w, r, email)
	}
}
