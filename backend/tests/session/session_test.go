package session_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"crypto/pkg/encryption"
	"crypto/pkg/matchmaking"
	"crypto/pkg/session"
)

// wsPair cria duas conexões interligadas via servidor de eco controlado
func wsPair(t *testing.T) (srv1, srv2, cli1, cli2 *websocket.Conn, cleanup func()) {
	t.Helper()
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	var s1, s2 *websocket.Conn
	// Servidor aceita dois clientes e os conecta entre si para teste de relay
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		if s1 == nil {
			s1 = c
			return
		}
		s2 = c
	}))
	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	c1, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial1: %v", err)
	}
	c2, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial2: %v", err)
	}
	// aguarda servidor preencher s1 e s2
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if s1 != nil && s2 != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if s1 == nil || s2 == nil {
		t.Fatalf("server conns not ready")
	}
	cleanup = func() { c1.Close(); c2.Close(); s1.Close(); s2.Close(); srv.Close() }
	return s1, s2, c1, c2, cleanup
}

func makePlayers(a, b *websocket.Conn) (*matchmaking.Player, *matchmaking.Player) {
	return &matchmaking.Player{ID: "A", Conn: a}, &matchmaking.Player{ID: "B", Conn: b}
}

func mustAEAD(t *testing.T) (aead cipherAEAD) {
	t.Helper()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	a, err := encryption.NewAESGCM(key)
	if err != nil {
		t.Fatalf("NewAESGCM: %v", err)
	}
	return a
}

type cipherAEAD interface{ NonceSize() int }

func TestNewSession_SendsReadyAndHeartbeats(t *testing.T) {
	s1, s2, c1, c2, done := wsPair(t)
	defer done()

	p1, p2 := makePlayers(s1, s2)
	aead, _ := encryption.NewAESGCM(make([]byte, 32))
	s := session.NewSession("room", p1, p2, aead)
	defer s.Close()

	// Deve receber "ready" nos clientes
	_, m1, err := c1.ReadMessage()
	if err != nil {
		t.Fatalf("read c1: %v", err)
	}
	_, m2, err := c2.ReadMessage()
	if err != nil {
		t.Fatalf("read c2: %v", err)
	}
	if !strings.Contains(string(m1), "\"ready\"") || !strings.Contains(string(m2), "\"ready\"") {
		t.Fatalf("expected ready on both sides")
	}

	// Envia heartbeats dos clientes e confere ShouldClose false
	hb := []byte(`{"type":"heartbeat"}`)
	_ = c1.WriteMessage(websocket.TextMessage, hb)
	_ = c2.WriteMessage(websocket.TextMessage, hb)
	time.Sleep(50 * time.Millisecond)
	if s.ShouldClose() {
		t.Fatalf("session should not close after heartbeats")
	}
}

func TestSession_RelayEncryptedAndBinary(t *testing.T) {
	s1, s2, c1, c2, done := wsPair(t)
	defer done()

	p1, p2 := makePlayers(s1, s2)
	aead, _ := encryption.NewAESGCM(make([]byte, 32))
	s := session.NewSession("room", p1, p2, aead)
	defer s.Close()

	// Consome os dois "ready" nos clientes
	_, _, _ = c1.ReadMessage()
	_, _, _ = c2.ReadMessage()

	// Envia frame enc no cliente1 e espera chegar texto no cliente2
	ef := map[string]string{"type": "enc", "nonce": base64.StdEncoding.EncodeToString([]byte("n")), "data": base64.StdEncoding.EncodeToString([]byte("x"))}
	by, _ := json.Marshal(ef)
	if err := c1.WriteMessage(websocket.TextMessage, by); err != nil {
		t.Fatalf("write enc: %v", err)
	}
	var got []byte
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		_ = c2.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		if _, data, err := c2.ReadMessage(); err == nil {
			if strings.Contains(string(data), "\"enc\"") {
				got = data
				break
			}
			// ignora outras mensagens como user_joined/heartbeat
			continue
		}
	}
	if len(got) == 0 || !strings.Contains(string(got), "\"enc\"") {
		t.Fatalf("expected enc relayed, got: %s", string(got))
	}

	// Envia binário do cliente2 para cliente1
	payload := []byte{1, 2, 3}
	if err := c2.WriteMessage(websocket.BinaryMessage, payload); err != nil {
		t.Fatalf("write bin: %v", err)
	}
	// Ler até receber binário (pode haver mensagens textuais anteriores, ex: user_joined)
	var gotb []byte
	var mt int
	binDeadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(binDeadline) {
		_ = c1.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		mtype, data, err := c1.ReadMessage()
		if err != nil {
			continue
		}
		if mtype == websocket.BinaryMessage {
			mt = mtype
			gotb = data
			break
		}
		// ignora texto
	}
	if mt != websocket.BinaryMessage || len(gotb) != 3 || gotb[0] != 1 {
		t.Fatalf("binary relay failed: %v %v", mt, gotb)
	}
}

func TestSession_Close_Lifecycle(t *testing.T) {
	s1, s2, _, _, done := wsPair(t)
	defer done()
	p1, p2 := makePlayers(s1, s2)
	aead, _ := encryption.NewAESGCM(make([]byte, 32))
	s := session.NewSession("room", p1, p2, aead)
	s.AddFileKey("k1")
	s.AddFileKey("k2")
	s.Close()
	// Segundo Close não deve panic
	s.Close()
}
