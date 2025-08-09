package websocket_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"crypto/pkg/matchmaking"
	ws "crypto/pkg/websocket"
)

// wsPair creates two server-side conns and their respective clients
func wsPair(t *testing.T) (srv1, srv2, cli1, cli2 *websocket.Conn, cleanup func()) {
	t.Helper()
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	var s1, s2 *websocket.Conn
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

func TestDecodePublicKey_OKAndError(t *testing.T) {
	var pk [32]byte
	for i := range pk {
		pk[i] = byte(i)
	}
	b64 := base64.StdEncoding.EncodeToString(pk[:])
	got, err := ws.DecodePublicKey(b64)
	if err != nil {
		t.Fatalf("DecodePublicKey: %v", err)
	}
	if got != pk {
		t.Fatalf("decoded mismatch")
	}

	if _, err := ws.DecodePublicKey("not-base64"); err == nil {
		t.Fatalf("expected error for invalid base64")
	}
}

func TestDoHandshakeAndStart_SendsPeerKeys(t *testing.T) {
	s1, s2, c1, c2, done := wsPair(t)
	defer done()

	var pk1, pk2 [32]byte
	for i := range pk1 {
		pk1[i] = byte(i)
	}
	for i := range pk2 {
		pk2[i] = byte(100 + i)
	}
	p1 := &matchmaking.Player{ID: "A", Conn: s1, PublicKey: pk1}
	p2 := &matchmaking.Player{ID: "B", Conn: s2, PublicKey: pk2}

	if err := ws.DoHandshakeAndStart("room", p1, p2); err != nil {
		t.Fatalf("DoHandshakeAndStart: %v", err)
	}

	want1 := base64.StdEncoding.EncodeToString(pk2[:])
	want2 := base64.StdEncoding.EncodeToString(pk1[:])

	type msg struct {
		Type string `json:"type"`
		Peer string `json:"peer_pub"`
	}
	got1Peer := false
	got2Peer := false
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !(got1Peer && got2Peer) {
		// read non-blocking-ish with short read deadlines
		_ = c1.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		if _, data, err := c1.ReadMessage(); err == nil {
			var m msg
			_ = json.Unmarshal(data, &m)
			if m.Type == "peer_key" && m.Peer == want1 {
				got1Peer = true
			}
		}
		_ = c2.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		if _, data, err := c2.ReadMessage(); err == nil {
			var m msg
			_ = json.Unmarshal(data, &m)
			if m.Type == "peer_key" && m.Peer == want2 {
				got2Peer = true
			}
		}
	}
	if !got1Peer || !got2Peer {
		t.Fatalf("missing peer_key: c1=%v c2=%v", got1Peer, got2Peer)
	}
}

func TestStartMatchmakingSession_SendsMatchedThenPeerKey(t *testing.T) {
	s1, s2, c1, c2, done := wsPair(t)
	defer done()
	var pk1, pk2 [32]byte
	for i := range pk1 {
		pk1[i] = byte(i)
	}
	for i := range pk2 {
		pk2[i] = byte(100 + i)
	}
	p1 := &matchmaking.Player{ID: "A", Conn: s1, PublicKey: pk1}
	p2 := &matchmaking.Player{ID: "B", Conn: s2, PublicKey: pk2}

	ws.StartMatchmakingSession(p1, p2)

	gotMatched := 0
	gotPeer := 0
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (gotMatched < 2 || gotPeer < 2) {
		_ = c1.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		if _, data, err := c1.ReadMessage(); err == nil {
			var m map[string]string
			_ = json.Unmarshal(data, &m)
			if m["type"] == "matched" {
				gotMatched++
			}
			if m["type"] == "peer_key" {
				gotPeer++
			}
		}
		_ = c2.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		if _, data, err := c2.ReadMessage(); err == nil {
			var m map[string]string
			_ = json.Unmarshal(data, &m)
			if m["type"] == "matched" {
				gotMatched++
			}
			if m["type"] == "peer_key" {
				gotPeer++
			}
		}
	}
	if gotMatched == 0 || gotPeer == 0 {
		t.Fatalf("expected matched and peer_key messages")
	}
}
