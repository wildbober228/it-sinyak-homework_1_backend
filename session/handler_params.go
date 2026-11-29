package session

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/wildbober228/it-sinyak-homework_1_backend/web"
)

var emailPattern = regexp.MustCompile(emailFormat)

func readEmail(r *http.Request) (string, error) {
	var body logInRequest

	if err := web.ReadJSON(r, &body); err != nil {
		return "", err
	}

	email := strings.TrimSpace(body.Email)

	if len(email) > maxEmailLength || !emailPattern.MatchString(email) {
		return "", fmt.Errorf("%w: email %q", web.ErrBadRequest, email)
	}

	return email, nil
}

func readToken(r *http.Request) (string, bool) {
	token, ok := strings.CutPrefix(r.Header.Get(authorizationHeader), bearerPrefix)

	return token, ok && token != ""
}
