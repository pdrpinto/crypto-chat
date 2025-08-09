package ping_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"crypto/pkg/ping"

	"github.com/gorilla/websocket"
)

func TestMeasureMedianRTT_WithMockWebSocket(t *testing.T) {
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		go func() {
			defer c.Close()
			for {
				mt, msg, err := c.ReadMessage()
				if err != nil {
					return
				}
				if mt == websocket.TextMessage && string(msg) == "ping" {
					time.Sleep(1 * time.Millisecond)
					_ = c.WriteMessage(websocket.TextMessage, []byte("pong"))
				}
			}
		}()
	}))
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	d, err := ping.MeasureMedianRTT(conn)
	if err != nil {
		t.Fatalf("MeasureMedianRTT: %v", err)
	}
	if d <= 0 {
		t.Fatalf("expected positive RTT, got %v", d)
	}
}
