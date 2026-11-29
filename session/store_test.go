package session

import "testing"

func TestStoreFindsAndDeletesSessions(t *testing.T) {
	sessions := newSessionsStore()

	sessions.create("token-1", "alice@example.com")
	sessions.create("token-2", "alice@example.com")

	if email, ok := sessions.find("token-1"); !ok || email != "alice@example.com" {
		t.Fatalf("сессия находится по токену: %q %v", email, ok)
	}

	sessions.delete("token-1")

	if _, ok := sessions.find("token-1"); ok {
		t.Fatal("после выхода токен больше не действует")
	}

	if _, ok := sessions.find("token-2"); !ok {
		t.Fatal("выход в одном браузере не трогает другие сессии")
	}
}
