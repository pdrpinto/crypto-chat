package websocket

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"crypto/pkg/matchmaking"
	"crypto/pkg/ping"
	"crypto/pkg/room"
)

// tipos específicos de /invite
type InviteRequest struct {
	Action    string `json:"action"`
	Username  string `json:"username,omitempty"`
	Seed      string `json:"seed,omitempty"`
	PublicKey string `json:"public_key,omitempty"`
}
type InviteResponse struct {
	Type      string `json:"type"`
	Seed      string `json:"seed,omitempty"`
	ExpiresIn int    `json:"expires_in,omitempty"`
	Message   string `json:"message,omitempty"`
}

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
var roomManager = room.NewManager()

// InviteHandler substitui handleInvite do main
func InviteHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	// Sem defer Close — a sessão assume o socket

	// 1) lê apenas o JSON inicial
	var req InviteRequest
	if err := conn.ReadJSON(&req); err != nil {
		conn.WriteJSON(InviteResponse{Type: "error", Message: "payload inválido"})
		conn.Close()
		return
	}

	// 2) decodifica a chave pública (não recebemos mais private_key)
	var priv [32]byte // vazio: o servidor não guarda private key do cliente
	pub, err := DecodePublicKey(req.PublicKey)
	if err != nil {
		conn.WriteJSON(InviteResponse{Type: "error", Message: "chaves inválidas"})
		conn.Close()
		return
	}

	switch req.Action {
	case "create":
		// monta Player e cria sala
		player := &matchmaking.Player{
			ID:         uuid.NewString(),
			Username:   req.Username,
			Conn:       conn,
			PublicKey:  pub,
			PrivateKey: priv,
		}
		roomObj, err := roomManager.CreateRoom(player)
		if err != nil {
			conn.WriteJSON(InviteResponse{Type: "error", Message: err.Error()})
			conn.Close()
			return
		}
		// responde seed + ttl
		conn.WriteJSON(InviteResponse{
			Type:      "created",
			Seed:      roomObj.Seed,
			ExpiresIn: int(time.Until(roomObj.ExpiresAt).Seconds()),
		})

	case "join":
		// mesma lógica que antes, mas usando helpers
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
		roomObj, err := roomManager.JoinRoom(req.Seed, player)
		if err != nil {
			conn.WriteJSON(InviteResponse{Type: "error", Message: err.Error()})
			conn.Close()
			return
		}
		roomManager.DeleteRoom(roomObj.Seed)

		// faz o handshake e inicia a sessão
		if err := DoHandshakeAndStart(roomObj.Seed, roomObj.Creator, roomObj.Participant); err != nil {
			conn.WriteJSON(InviteResponse{Type: "error", Message: "handshake falhou"})
			roomObj.Creator.Conn.Close()
			roomObj.Participant.Conn.Close()
			return
		}
		conn.WriteJSON(InviteResponse{Type: "joined"})

	default:
		conn.WriteJSON(InviteResponse{Type: "error", Message: "ação desconhecida"})
		conn.Close()
	}
}
