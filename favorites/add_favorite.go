package favorites

import (
	"context"

	"github.com/wildbober228/it-sinyak-homework_1_backend/tvmaze"
)

func addFavorite(
	ctx context.Context,
	favorites favoritesAdder,
	loadShow showLoader,
	email string,
	showID int,
) ([]tvmaze.Show, error) {
	if !favorites.has(email, showID) {
		show, err := loadShow(ctx, showID)
		if err != nil {
			return nil, err
		}

		favorites.add(email, show)
	}

	return favorites.list(email), nil
}
