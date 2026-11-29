package session

func findUser(sessions sessionFinder, token string) (string, bool) {
	return sessions.find(token)
}
