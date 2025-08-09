package websocket

import (
	"crypto/rand"
	"encoding/base64"
	"sync"

	"crypto/pkg/encryption"
	"crypto/pkg/matchmaking"
	"crypto/pkg/session"
)

var startOnceMu sync.Mutex
var connWriteMu sync.Map // map[*websocket.Conn]*sync.Mutex (typed as any to evitar import cíclico)

func lockForConn(c any) *sync.Mutex {
	if c == nil {
		m := &sync.Mutex{}
		return m
	}
	if mu, ok := connWriteMu.Load(c); ok {
		return mu.(*sync.Mutex)
	}
	m := &sync.Mutex{}
	actual, _ := connWriteMu.LoadOrStore(c, m)
	return actual.(*sync.Mutex)
}

// DecodePlayerKeys decodifica duas strings base64 em [32]byte
func DecodePublicKey(pubB64 string) ([32]byte, error) {
	var pub [32]byte
	pubBytes, err := base64.StdEncoding.DecodeString(pubB64)
	if err != nil {
		return pub, err
	}
	copy(pub[:], pubBytes)
	return pub, nil
}

// DoHandshakeAndStart envia peer_key, deriva AEAD e chama session.NewSession
func DoHandshakeAndStart(sessionID string, p1, p2 *matchmaking.Player) error {
	// envia peer_key (com trava por conexão para evitar writes concorrentes)
	if e := func() error {
		mu := lockForConn(p1.Conn)
		mu.Lock()
		defer mu.Unlock()
		return p1.Conn.WriteJSON(map[string]string{"type": "peer_key", "peer_pub": base64.StdEncoding.EncodeToString(p2.PublicKey[:])})
	}(); e != nil {
		return e
	}
	if e := func() error {
		mu := lockForConn(p2.Conn)
		mu.Lock()
		defer mu.Unlock()
		return p2.Conn.WriteJSON(map[string]string{"type": "peer_key", "peer_pub": base64.StdEncoding.EncodeToString(p1.PublicKey[:])})
	}(); e != nil {
		return e
	}
	// Para cifrar dados em repouso no servidor (filecache), usamos uma chave aleatória do servidor.
	// A comunicação de chat entre clientes permanece E2E.
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return err
	}
	aead, err := encryption.NewAESGCM(key[:])
	if err != nil {
		return err
	}
	// dispara sessão
	s := session.NewSession(sessionID, p1, p2, aead)

	// envia info básica da sessão para permitir webhook do frontend
	type sessInfo struct {
		Type       string `json:"type"`
		RoomID     string `json:"room_id"`
		SessID     string `json:"session_id"`
		PlayerA    string `json:"player_a"`
		PlayerB    string `json:"player_b"`
		SelfPlayer string `json:"self_player"`
	}
	// para p1
	_ = func() error {
		mu := lockForConn(p1.Conn)
		mu.Lock()
		defer mu.Unlock()
		return p1.Conn.WriteJSON(sessInfo{Type: "session_info", RoomID: s.RoomID, SessID: s.ID, PlayerA: s.PlayerA.ID, PlayerB: s.PlayerB.ID, SelfPlayer: s.PlayerA.ID})
	}()
	// para p2
	_ = func() error {
		mu := lockForConn(p2.Conn)
		mu.Lock()
		defer mu.Unlock()
		return p2.Conn.WriteJSON(sessInfo{Type: "session_info", RoomID: s.RoomID, SessID: s.ID, PlayerA: s.PlayerA.ID, PlayerB: s.PlayerB.ID, SelfPlayer: s.PlayerB.ID})
	}()
	return nil
}

// StartMatchmakingSession em /queue também só chama DoHandshakeAndStart
func StartMatchmakingSession(p1, p2 *matchmaking.Player) {
	// Evita dupla inicialização/dupla escrita quando duas goroutines detectam o mesmo par
	startOnceMu.Lock()
	defer startOnceMu.Unlock()
	if session.GetSessionByPlayerID(p1.ID) != nil || session.GetSessionByPlayerID(p2.ID) != nil {
		return
	}
	// opcional: notificar "matched" antes (com serialização de escrita)
	func() {
		mu := lockForConn(p1.Conn)
		mu.Lock()
		defer mu.Unlock()
		_ = p1.Conn.WriteJSON(map[string]string{"type": "matched"})
	}()
	func() {
		mu := lockForConn(p2.Conn)
		mu.Lock()
		defer mu.Unlock()
		_ = p2.Conn.WriteJSON(map[string]string{"type": "matched"})
	}()

	// e faz handshake
	_ = DoHandshakeAndStart("", p1, p2)
}
