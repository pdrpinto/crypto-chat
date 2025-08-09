package websocket_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	ws "crypto/pkg/websocket"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/go-redis/redis/v8"
)

func TestUploadDownloadEnc_RawBytes_Miniredis(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	// Redireciona o client global para miniredis
	ws.SetEncRedis(redis.NewClient(&redis.Options{Addr: mr.Addr()}))

	mux := http.NewServeMux()
	ws.RegisterRoutes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	key := "k1"
	blob := []byte{0, 1, 2, 3, 4, 5}

	// Upload
	resp, err := http.Post(srv.URL+"/upload_enc?key="+key, "application/octet-stream", bytes.NewReader(blob))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload status: %d", resp.StatusCode)
	}

	// Download
	resp2, err := http.Get(srv.URL + "/download_enc?key=" + key)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("download status: %d", resp2.StatusCode)
	}
	got, _ := io.ReadAll(resp2.Body)
	if !bytes.Equal(got, blob) {
		t.Fatalf("blob mismatch: %v != %v", got, blob)
	}
}
