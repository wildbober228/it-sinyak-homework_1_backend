package favorites

import (
	"context"
	"net/http"

	"github.com/wildbober228/it-sinyak-homework_1_backend/tvmaze"
)

type favorite struct {
	show  tvmaze.Show
	order int
}

type favoritesList struct {
	Items []tvmaze.Show `json:"items"`
}

type favoritesLister interface {
	list(email string) []tvmaze.Show
}

type favoritesAdder interface {
	favoritesLister
	has(email string, showID int) bool
	add(email string, show tvmaze.Show)
}

type favoritesRemover interface {
	favoritesLister
	remove(email string, showIDs []int)
}

type showLoader func(ctx context.Context, id int) (tvmaze.Show, error)

type userFinder func(r *http.Request) (string, error)

type userHandler func(w http.ResponseWriter, r *http.Request, email string)
