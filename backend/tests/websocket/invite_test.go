package websocket_test

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	ws "crypto/pkg/websocket"

	"github.com/gorilla/websocket"
)

func TestInvite_CreateAndJoinFlow_Mocks(t *testing.T) {
	mux := http.NewServeMux()
	ws.RegisterRoutes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/invite"

	// cria player A
	a, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial A: %v", err)
	}
	defer a.Close()
	var pubA [32]byte
	for i := range pubA {
		pubA[i] = byte(i)
	}
	reqA := ws.InviteRequest{Action: "create", Username: "alice", PublicKey: base64.StdEncoding.EncodeToString(pubA[:])}
	if err := a.WriteJSON(reqA); err != nil {
		t.Fatalf("write A: %v", err)
	}
	var respA ws.InviteResponse
	if err := a.ReadJSON(&respA); err != nil {
		t.Fatalf("read A: %v", err)
	}
	if respA.Type != "created" || respA.Seed == "" {
		t.Fatalf("create failed: %+v", respA)
	}

	// cria player B e faz join; único leitor responde ping->pong e observa mensagens
	b, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial B: %v", err)
	}
	defer b.Close()
	gotJoined := make(chan struct{}, 1)
	go func() {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			_ = b.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
			mt, msg, err := b.ReadMessage()
			if err != nil {
				continue
			}
			if mt == websocket.TextMessage {
				if string(msg) == "ping" {
					_ = b.WriteMessage(websocket.TextMessage, []byte("pong"))
					continue
				}
				if strings.Contains(string(msg), "\"joined\"") {
					select {
					case gotJoined <- struct{}{}:
					default:
					}
					return
				}
			}
		}
	}()
	var pubB [32]byte
	for i := range pubB {
		pubB[i] = byte(100 + i)
	}
	reqB := ws.InviteRequest{Action: "join", Username: "bob", Seed: respA.Seed, PublicKey: base64.StdEncoding.EncodeToString(pubB[:])}
	if err := b.WriteJSON(reqB); err != nil {
		t.Fatalf("write B: %v", err)
	}

	select {
	case <-gotJoined:
		// ok
	case <-time.After(4 * time.Second):
		t.Fatalf("did not receive joined message")
	}
}
