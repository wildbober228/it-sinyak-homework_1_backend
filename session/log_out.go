package session

func logOut(sessions sessionDeleter, token string) {
	sessions.delete(token)
}
