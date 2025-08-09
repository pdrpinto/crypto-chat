package websocket

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// UploadEncHandler recebe blobs cifrados e armazena como vieram (E2E)
// Espera POST /upload_enc com body bruto e query ?key=<file_key>
func UploadEncHandler(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read error", http.StatusBadRequest)
		return
	}
	if err := rawSave(key, data); err != nil {
		http.Error(w, "store error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "expires_in": 300})
}

// DownloadEncHandler devolve os bytes cifrados exatamente como foram armazenados
// GET /download_enc?key=<file_key>
func DownloadEncHandler(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "missing key", http.StatusBadRequest)
		return
	}
	data, err := rawGet(key)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, "blob.bin", time.Now(), bytesReader(data))
}

