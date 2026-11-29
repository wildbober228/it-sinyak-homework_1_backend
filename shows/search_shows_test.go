package shows

import (
	"context"
	"testing"

	"github.com/wildbober228/it-sinyak-homework_1_backend/tvmaze"
)

func TestSearchShowsSkipsSearcherForEmptyQuery(t *testing.T) {
	search := func(context.Context, string) ([]tvmaze.Show, error) {
		t.Fatal("пустой запрос не уходит в TVmaze")

		return nil, nil
	}

	page, err := searchShows(context.Background(), search, searchQuery{Text: "  ", Page: 1})
	if err != nil || page.Total != 0 || page.Items == nil {
		t.Fatalf("пустой запрос — пустая страница: %+v, %v", page, err)
	}
}

func TestSearchShowsNormalizesQuery(t *testing.T) {
	var received string

	search := func(_ context.Context, query string) ([]tvmaze.Show, error) {
		received = query

		return []tvmaze.Show{{ID: 1, Genres: []string{"Drama"}}}, nil
	}

	page, err := searchShows(context.Background(), search, searchQuery{Text: "  Fargo ", Page: 1})
	if err != nil || page.Total != 1 {
		t.Fatalf("ожидали один найденный сериал: %+v, %v", page, err)
	}

	if received != "fargo" {
		t.Fatalf("запрос обрезан и в нижнем регистре: %q", received)
	}
}
