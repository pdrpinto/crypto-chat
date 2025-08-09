package session

import (
	"sync"
)

var (
	sessions    = make(map[string]*Session)
	sessionsMtx = sync.RWMutex{}
)

// RegisterSession adiciona a sessão ao map global
func RegisterSession(s *Session) {
	sessionsMtx.Lock()
	defer sessionsMtx.Unlock()
	sessions[s.PlayerA.ID] = s
	sessions[s.PlayerB.ID] = s
}

// GetSessionByPlayerID retorna a sessão ativa para o player ou nil
func GetSessionByPlayerID(playerID string) *Session {
	sessionsMtx.RLock()
	defer sessionsMtx.RUnlock()
	return sessions[playerID]
}

// RemoveSession remove a sessão do map global
func RemoveSession(s *Session) {
	sessionsMtx.Lock()
	defer sessionsMtx.Unlock()
	delete(sessions, s.PlayerA.ID)
	delete(sessions, s.PlayerB.ID)
}
