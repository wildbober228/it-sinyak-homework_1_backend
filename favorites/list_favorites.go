package favorites

import "github.com/wildbober228/it-sinyak-homework_1_backend/tvmaze"

func listFavorites(favorites favoritesLister, email string) []tvmaze.Show {
	return favorites.list(email)
}
