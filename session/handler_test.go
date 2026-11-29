package session

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, method, body, token string) *httptest.ResponseRecorder {
	t.Helper()

	mux := http.NewServeMux()
	Register(mux)

	request := httptest.NewRequest(method, "/api/session", strings.NewReader(body))
	if token != "" {
		request.Header.Set(authorizationHeader, bearerPrefix+token)
	}

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	return recorder
}

func TestSessionLifecycle(t *testing.T) {
	login := serve(t, http.MethodPost, `{"email":" Foo@Example.COM "}`, "")

	var session sessionResponse
	if err := json.NewDecoder(login.Body).Decode(&session); err != nil || login.Code != http.StatusOK {
		t.Fatalf("вход по email: %d %v", login.Code, err)
	}

	if session.Email != "foo@example.com" || session.Token == "" {
		t.Fatalf("email приведён к одному виду, токен выдан: %+v", session)
	}

	if code := serve(t, http.MethodGet, "", session.Token).Code; code != http.StatusOK {
		t.Fatalf("по токену сервер узнаёт пользователя: %d", code)
	}

	if code := serve(t, http.MethodDelete, "", session.Token).Code; code != http.StatusNoContent {
		t.Fatalf("выход отвечает 204: %d", code)
	}

	if code := serve(t, http.MethodGet, "", session.Token).Code; code != http.StatusUnauthorized {
		t.Fatalf("после выхода токен не действует: %d", code)
	}
}

func TestLogInRejectsBadInput(t *testing.T) {
	for _, body := range []string{`{"email":"nope"}`, `{"email":""}`, `not json`} {
		if code := serve(t, http.MethodPost, body, "").Code; code != http.StatusBadRequest {
			t.Errorf("тело %s: ожидали 400, получили %d", body, code)
		}
	}

	if code := serve(t, http.MethodGet, "", "").Code; code != http.StatusUnauthorized {
		t.Errorf("без токена — 401, получили %d", code)
	}
}
