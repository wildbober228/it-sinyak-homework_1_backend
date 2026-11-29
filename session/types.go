package session

type logInRequest struct {
	Email string `json:"email"`
}

type sessionResponse struct {
	Token string `json:"token"`
	Email string `json:"email"`
}

type userResponse struct {
	Email string `json:"email"`
}

type sessionCreator interface {
	create(token, email string)
}

type sessionFinder interface {
	find(token string) (string, bool)
}

type sessionDeleter interface {
	delete(token string)
}

type tokenGenerator func() string
