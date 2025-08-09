package websocket

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"crypto/pkg/matchmaking"
	"crypto/pkg/ping"
)

type QueueRequest = InviteRequest // mesmos campos (sem private key)
var queue = matchmaking.NewQueue()

// QueueHandler substitui handleQueue do main
func QueueHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	// 1) lê inicial
	var req QueueRequest
	if err := conn.ReadJSON(&req); err != nil {
		conn.WriteJSON(InviteResponse{Type: "error", Message: "payload inválido"})
		conn.Close()
		return
	}

	// 2) decodifica apenas chave pública
	var priv [32]byte
	pub, err := DecodePublicKey(req.PublicKey)
	if err != nil {
		conn.WriteJSON(InviteResponse{Type: "error", Message: "chaves inválidas"})
		conn.Close()
		return
	}

	// 3) mede ping e enfileira
	medianRTT, err := ping.MeasureMedianRTT(conn)
	if err != nil {
		conn.WriteJSON(InviteResponse{Type: "error", Message: "ping falhou"})
		conn.Close()
		return
	}
	player := &matchmaking.Player{
		ID:         uuid.NewString(),
		Username:   req.Username,
		Conn:       conn,
		PublicKey:  pub,
		PrivateKey: priv,
		MedianRTT:  medianRTT,
	}
	queue.Enqueue(player)
	conn.WriteJSON(map[string]string{"type": "queued"})

	// 4) aguarda pareamento em goroutine
	go func() {
		for {
			p1, p2 := queue.Matchmake()
			if p1 != nil && p2 != nil {
				if p1.ID == player.ID || p2.ID == player.ID {
					StartMatchmakingSession(p1, p2)
					return
				}
			}
			time.Sleep(1 * time.Second)
		}
	}()
}
