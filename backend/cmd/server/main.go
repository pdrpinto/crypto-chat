package main

import (
	"log"
	"net/http"
	"os"

	ws "crypto/pkg/websocket"
)

// corsMiddleware adiciona headers CORS para permitir requisições do frontend
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowOrigin := os.Getenv("CORS_ALLOW_ORIGIN")
		if allowOrigin == "" {
			allowOrigin = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", allowOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Responde a preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	ws.RegisterRoutes(mux)

	// Aplica middleware CORS
	handler := corsMiddleware(mux)

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("Servidor HTTP iniciado em %s com CORS habilitado para %s\n", addr, os.Getenv("CORS_ALLOW_ORIGIN"))
	log.Fatal(http.ListenAndServe(addr, handler))
}
