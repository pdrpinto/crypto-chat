package room

import (
	"crypto/pkg/matchmaking"
	"time"
)

// Room representa uma sala de 2 jogadores criada por convite, fica ativa por
// expireDuration apos CreatedAt
type Room struct {
	Seed        string // Seed phrase
	CreatedAt   time.Time
	ExpiresAt   time.Time
	Creator     *matchmaking.Player
	Participant *matchmaking.Player
	Joined      bool
}
