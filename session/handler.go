package session

import (
	"crypto/rand"
	"net/http"

	"github.com/wildbober228/it-sinyak-homework_1_backend/web"
)

func Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/session", handleLogIn)
	mux.HandleFunc("GET /api/session", handleCurrent)
	mux.HandleFunc("DELETE /api/session", handleLogOut)
}

func handleLogIn(w http.ResponseWriter, r *http.Request) {
	email, err := readEmail(r)
	if err != nil {
		web.WriteError(w, err)

		return
	}

	web.WriteJSON(w, http.StatusOK, logIn(store, rand.Text, email))
}

func handleCurrent(w http.ResponseWriter, r *http.Request) {
	email, err := CurrentUser(r)
	if err != nil {
		web.WriteError(w, err)

		return
	}

	web.WriteJSON(w, http.StatusOK, userResponse{Email: email})
}

func handleLogOut(w http.ResponseWriter, r *http.Request) {
	if token, ok := readToken(r); ok {
		logOut(store, token)
	}

	w.WriteHeader(http.StatusNoContent)
}
