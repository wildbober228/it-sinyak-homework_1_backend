package session

import "strings"

func logIn(sessions sessionCreator, newToken tokenGenerator, email string) sessionResponse {
	normalized := strings.ToLower(email)
	token := newToken()

	sessions.create(token, normalized)

	return sessionResponse{Token: token, Email: normalized}
}
