package websocket_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	ws "crypto/pkg/websocket"
)

func TestRegisterRoutes_Exists(t *testing.T) {
	mux := http.NewServeMux()
	ws.RegisterRoutes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	// apenas smoke test: as rotas devem responder algum status
	for _, path := range []string{"/invite", "/queue", "/upload_enc", "/download_enc", "/webhook/disconnect"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode == 0 {
			t.Fatalf("bad status for %s", path)
		}
	}
}
