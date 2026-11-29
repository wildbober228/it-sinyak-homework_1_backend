package shows

import (
	"context"
	"strings"
)

func searchShows(ctx context.Context, search showSearcher, query searchQuery) (showsPage, error) {
	text := strings.ToLower(strings.TrimSpace(query.Text))

	if text == "" {
		return paginate(nil, query.Genre, query.Page), nil
	}

	found, err := search(ctx, text)
	if err != nil {
		return showsPage{}, err
	}

	return paginate(found, query.Genre, query.Page), nil
}
