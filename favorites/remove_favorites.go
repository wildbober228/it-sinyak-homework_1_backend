package favorites

import "github.com/wildbober228/it-sinyak-homework_1_backend/tvmaze"

func removeFavorites(favorites favoritesRemover, clientID string, showIDs []int) []tvmaze.Show {
	favorites.remove(clientID, showIDs)

	return favorites.list(clientID)
}
