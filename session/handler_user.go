package session

import (
	"fmt"
	"net/http"

	"github.com/wildbober228/it-sinyak-homework_1_backend/web"
)

func CurrentUser(r *http.Request) (string, error) {
	token, ok := readToken(r)
	if !ok {
		return "", fmt.Errorf("%w: no token", web.ErrUnauthorized)
	}

	email, ok := findUser(store, token)
	if !ok {
		return "", fmt.Errorf("%w: unknown token", web.ErrUnauthorized)
	}

	return email, nil
}
