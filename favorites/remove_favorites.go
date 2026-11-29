package favorites

import "github.com/wildbober228/it-sinyak-homework_1_backend/tvmaze"

func removeFavorites(favorites favoritesRemover, email string, showIDs []int) []tvmaze.Show {
	favorites.remove(email, showIDs)

	return favorites.list(email)
}
