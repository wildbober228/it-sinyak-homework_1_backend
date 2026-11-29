package session

import "testing"

func TestLogInNormalizesEmailAndStoresSession(t *testing.T) {
	sessions := newSessionsStore()
	newToken := func() string { return "token-1" }

	got := logIn(sessions, newToken, "Foo@Example.COM")

	if got.Token != "token-1" || got.Email != "foo@example.com" {
		t.Fatalf("email в нижнем регистре, токен от генератора: %+v", got)
	}

	if email, ok := sessions.find("token-1"); !ok || email != "foo@example.com" {
		t.Fatalf("сессия сохранена под токеном: %q %v", email, ok)
	}
}
