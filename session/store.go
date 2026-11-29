package session

import "sync"

type sessionsStore struct {
	mu     sync.Mutex
	emails map[string]string
}

var store = newSessionsStore()

func newSessionsStore() *sessionsStore {
	return &sessionsStore{emails: map[string]string{}}
}

func (s *sessionsStore) create(token, email string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.emails[token] = email
}

func (s *sessionsStore) find(token string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	email, ok := s.emails[token]

	return email, ok
}

func (s *sessionsStore) delete(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.emails, token)
}
