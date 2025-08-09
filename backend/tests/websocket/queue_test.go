package websocket_test

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	ws "crypto/pkg/websocket"

	"github.com/gorilla/websocket"
)

func TestQueue_TwoClients_MatchedAndPeerKeys(t *testing.T) {
	mux := http.NewServeMux()
	ws.RegisterRoutes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/queue"

	// helper to connect and serve ping/pong + observe messages
	connect := func(pub [32]byte) (*websocket.Conn, func(), *int32, *int32) {
		c, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		matched := new(int32)
		peer := new(int32)
		// Única goroutine de leitura por conexão; pára ao fechar
		stop := make(chan struct{})
		go func() {
			defer close(stop)
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				_ = c.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
				mt, msg, err := c.ReadMessage()
				if err != nil {
					return
				}
				if mt == websocket.TextMessage {
					s := string(msg)
					if s == "ping" {
						_ = c.WriteMessage(websocket.TextMessage, []byte("pong"))
						continue
					}
					if strings.Contains(s, "\"matched\"") {
						atomic.StoreInt32(matched, 1)
					}
					if strings.Contains(s, "\"peer_key\"") {
						atomic.StoreInt32(peer, 1)
					}
				}
			}
		}()
		req := ws.QueueRequest{Action: "join", Username: "u", PublicKey: base64.StdEncoding.EncodeToString(pub[:])}
		if err := c.WriteJSON(req); err != nil {
			t.Fatalf("write json: %v", err)
		}
		return c, func() { _ = c.Close(); <-stop }, matched, peer
	}

	var pub1, pub2 [32]byte
	for i := range pub1 {
		pub1[i] = byte(i)
	}
	for i := range pub2 {
		pub2[i] = byte(100 + i)
	}

	c1, close1, m1, p1 := connect(pub1)
	defer close1()
	c2, close2, m2, p2 := connect(pub2)
	defer close2()

	// Wait until both got matched and peer
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if atomic.LoadInt32(m1) == 1 && atomic.LoadInt32(p1) == 1 && atomic.LoadInt32(m2) == 1 && atomic.LoadInt32(p2) == 1 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Drain any remaining messages to avoid races
	_ = c1.SetReadDeadline(time.Now().Add(10 * time.Millisecond))
	_, _, _ = c1.ReadMessage()
	_ = c2.SetReadDeadline(time.Now().Add(10 * time.Millisecond))
	_, _, _ = c2.ReadMessage()

	t.Fatalf("did not observe matched and peer_key on both clients")
}
