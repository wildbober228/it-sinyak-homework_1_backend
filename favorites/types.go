package favorites

import (
	"context"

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
	list(clientID string) []tvmaze.Show
}

type favoritesAdder interface {
	favoritesLister
	has(clientID string, showID int) bool
	add(clientID string, show tvmaze.Show)
}

type favoritesRemover interface {
	favoritesLister
	remove(clientID string, showIDs []int)
}

type showLoader func(ctx context.Context, id int) (tvmaze.Show, error)
