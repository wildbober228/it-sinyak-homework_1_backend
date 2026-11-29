package favorites

import (
	"net/http"

	"github.com/wildbober228/it-sinyak-homework_1_backend/tvmaze"
	"github.com/wildbober228/it-sinyak-homework_1_backend/web"
)

func Register(mux *http.ServeMux, currentUser userFinder) {
	mux.HandleFunc("GET /api/favorites", withUser(currentUser, handleList))
	mux.HandleFunc("PUT /api/favorites/{id}", withUser(currentUser, handleAdd))
	mux.HandleFunc("DELETE /api/favorites", withUser(currentUser, handleRemove))
}

func handleList(w http.ResponseWriter, _ *http.Request, email string) {
	writeList(w, listFavorites(store, email))
}

func handleAdd(w http.ResponseWriter, r *http.Request, email string) {
	showID, err := parseID(r.PathValue("id"))
	if err != nil {
		web.WriteError(w, err)

		return
	}

	shows, err := addFavorite(r.Context(), store, tvmaze.GetShow, email, showID)
	if err != nil {
		web.WriteError(w, err)

		return
	}

	writeList(w, shows)
}

func handleRemove(w http.ResponseWriter, r *http.Request, email string) {
	showIDs, err := parseIDs(r.URL.Query().Get("ids"))
	if err != nil {
		web.WriteError(w, err)

		return
	}

	writeList(w, removeFavorites(store, email, showIDs))
}

func writeList(w http.ResponseWriter, shows []tvmaze.Show) {
	web.WriteJSON(w, http.StatusOK, favoritesList{Items: shows})
}
