package favorites

import "github.com/wildbober228/it-sinyak-homework_1_backend/tvmaze"

func listFavorites(favorites favoritesLister, clientID string) []tvmaze.Show {
	return favorites.list(clientID)
}
