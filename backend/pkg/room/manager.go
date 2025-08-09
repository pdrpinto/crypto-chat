package room

import (
	"crypto/pkg/matchmaking"
	"errors"
	"sync"
	"time"
)

// Manager mantem todas as salas criadas por seed
type Manager struct {
	mu             sync.Mutex
	rooms          map[string]*Room
	expireDuration time.Duration
}

// Inicializa instancia do manager
func NewManager() *Manager {
	m := &Manager{
		rooms:          make(map[string]*Room),
		expireDuration: 20 * time.Minute,
	}
	go m.cleanUpExpiredLoop()
	return m
}

func (m *Manager) CreateRoom(creator *matchmaking.Player) (*Room, error) {
	seed, err := GenerateSeedPhrase()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	room := &Room{
		Seed:      seed,
		CreatedAt: now,
		ExpiresAt: now.Add(m.expireDuration),
		Creator:   creator,
		Joined:    false,
	}
	m.mu.Lock()
	m.rooms[seed] = room
	m.mu.Unlock()

	return room, nil
}

func (m *Manager) JoinRoom(seed string, participant *matchmaking.Player) (*Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	room, ok := m.rooms[seed]
	if !ok {
		return nil, errors.New("room not found")
	}

	if room.Joined {
		return nil, errors.New("room is already joined")
	}

	if time.Now().After(room.ExpiresAt) {
		delete(m.rooms, seed)
		return nil, errors.New("room is expired")
	}

	room.Participant = participant
	room.Joined = true

	return room, nil
}

// DeleteRoom remove uma sala do manager
func (m *Manager) DeleteRoom(seed string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.rooms, seed)
}

// Roda em background e limpa salas nao preenchidas
func (m *Manager) cleanUpExpiredLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		m.cleanUpExpired()
	}
}

// Faz a limpeza de fato das salas
func (m *Manager) cleanUpExpired() {
	m.mu.Lock()
	var expiredRooms []*Room
	now := time.Now()

	for seed, room := range m.rooms {
		if !room.Joined && now.After(room.ExpiresAt) {
			expiredRooms = append(expiredRooms, room)
			delete(m.rooms, seed)
		}
	}
	m.mu.Unlock()

	// Notifica e fecha fora do lock para evitar bloqueios
	for _, room := range expiredRooms {
		m.notifyAndClose(room)
	}
}

// CleanUpExpiredForTests expõe a limpeza para uso em testes externos,
// mantendo a implementação real não-exportada.
func (m *Manager) CleanUpExpiredForTests() {
	m.cleanUpExpired()
}

// notifyAndClose notifica o criador sobre expiração e fecha a conexão
func (m *Manager) notifyAndClose(room *Room) {
	if room.Creator != nil && room.Creator.Conn != nil {
		room.Creator.Conn.WriteJSON(map[string]string{
			"type":    "room_expired",
			"message": "A sala expirou",
		})
		room.Creator.Conn.Close()
	}
}
