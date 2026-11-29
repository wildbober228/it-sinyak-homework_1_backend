package favorites

import (
	"context"
	"errors"
	"testing"

	"github.com/wildbober228/it-sinyak-homework_1_backend/tvmaze"
)

func TestAddFavoriteSkipsLoaderWhenAlreadySaved(t *testing.T) {
	favorites := newFavoritesStore()
	favorites.add("alice", tvmaze.Show{ID: 1})

	loadShow := func(context.Context, int) (tvmaze.Show, error) {
		t.Fatal("сериал уже в избранном — загружать его не нужно")

		return tvmaze.Show{}, nil
	}

	shows, err := addFavorite(context.Background(), favorites, loadShow, "alice", 1)
	if err != nil || len(shows) != 1 {
		t.Fatalf("ожидали прежний список из одного сериала: %v, %v", shows, err)
	}
}

func TestAddFavoritePassesLoaderError(t *testing.T) {
	favorites := newFavoritesStore()

	loadShow := func(context.Context, int) (tvmaze.Show, error) {
		return tvmaze.Show{}, tvmaze.ErrNotFound
	}

	_, err := addFavorite(context.Background(), favorites, loadShow, "alice", 7)
	if !errors.Is(err, tvmaze.ErrNotFound) {
		t.Fatalf("ошибка загрузки должна дойти до хендлера: %v", err)
	}

	if got := favorites.list("alice"); len(got) != 0 {
		t.Fatalf("без загруженного сериала избранное не меняется: %v", got)
	}
}
