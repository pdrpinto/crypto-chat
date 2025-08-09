package websocket

import (
	"encoding/json"
	"net/http"

	"crypto/pkg/session"
)

// RegisterRoutes configura /invite e /queue
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/invite", InviteHandler)
	mux.HandleFunc("/queue", QueueHandler)
	mux.HandleFunc("/upload_enc", UploadEncHandler)
	mux.HandleFunc("/download_enc", DownloadEncHandler)
	mux.HandleFunc("/webhook/disconnect", DisconnectWebhookHandler)
}

// DisconnectWebhookHandler recebe um webhook do frontend para encerrar a sessão
// Espera JSON com pelo menos "player_id". session_id/room_id são opcionais.
func DisconnectWebhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		PlayerID  string `json:"player_id"`
		SessionID string `json:"session_id"`
		RoomID    string `json:"room_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if payload.PlayerID == "" && payload.SessionID == "" && payload.RoomID == "" {
		http.Error(w, "missing identifiers", http.StatusBadRequest)
		return
	}

	// Prioriza localizar por PlayerID (mapeamento direto existente)
	if payload.PlayerID != "" {
		if s := session.GetSessionByPlayerID(payload.PlayerID); s != nil {
			s.Close()
		}
		// idempotente: sempre 200
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
		return
	}

	// Caso não venha PlayerID, ainda assim responde 200 (sem lookup por SessionID atualmente)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"noop"}`))
}
