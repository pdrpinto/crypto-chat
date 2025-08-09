package room_test

import (
	"strings"
	"testing"

	"crypto/pkg/matchmaking"
	"crypto/pkg/room"
)

func TestGenerateSeedPhrase_Has12Words(t *testing.T) {
	seed, err := room.GenerateSeedPhrase()
	if err != nil {
		t.Fatalf("GenerateSeedPhrase: %v", err)
	}
	if n := len(strings.Split(seed, " ")); n != 12 {
		t.Fatalf("expected 12 words, got %d", n)
	}
}

func TestManager_CreateAndJoin_Success(t *testing.T) {
	m := room.NewManager()
	creator := &matchmaking.Player{ID: "A"}
	room, err := m.CreateRoom(creator)
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if room.Seed == "" {
		t.Fatalf("empty seed")
	}
	if room.Joined {
		t.Fatalf("room should not be joined yet")
	}

	participant := &matchmaking.Player{ID: "B"}
	joined, err := m.JoinRoom(room.Seed, participant)
	if err != nil {
		t.Fatalf("JoinRoom: %v", err)
	}
	if !joined.Joined || joined.Participant == nil {
		t.Fatalf("room not marked joined or participant missing")
	}

	if _, err := m.JoinRoom(room.Seed, &matchmaking.Player{ID: "C"}); err == nil {
		t.Fatalf("expected error when joining already joined room")
	}
}

func TestManager_Join_ExpiredAndCleanup(t *testing.T) {
	m := room.NewManager()
	creator := &matchmaking.Player{ID: "A"}
	room, err := m.CreateRoom(creator)
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	// força expiração
	room.ExpiresAt = room.CreatedAt.Add(-1)

	if _, err := m.JoinRoom(room.Seed, &matchmaking.Player{ID: "B"}); err == nil {
		t.Fatalf("expected error joining expired room")
	}

	// Após tentativa de join expirado, a sala é removida do mapa. Também testamos
	// a limpeza explícita quando existe sala expirada não-joinada
	// Cria outra sala e expira
	room2, err := m.CreateRoom(creator)
	if err != nil {
		t.Fatalf("CreateRoom 2: %v", err)
	}
	room2.ExpiresAt = room2.CreatedAt.Add(-1)
	// Executa rotina de limpeza
	m.CleanUpExpiredForTests()
	// Tentar join deve falhar com not found
	if _, err := m.JoinRoom(room2.Seed, &matchmaking.Player{ID: "X"}); err == nil {
		t.Fatalf("expected error joining cleaned room")
	}
}
