package relay

import (
	"context"
	"github.com/gorilla/websocket"
)

// Relay encaminha todas as mensagens do websocket da fonte (src) ate o destino (dst)
// ate que alguns dos contextos sejam cancelados ou que um erro aconteca.
// Relay nao fecha conexoes, session.Close() que eh o responsavel por fechar src e dst.

func Relay(ctx context.Context, dst, src *websocket.Conn) {
	for {
		select {
		case <-ctx.Done():
			// Contexto cancelado
			return
		default:
			// Lendo uma unica mensagem de src
			msgType, msg, err := src.ReadMessage()
			if err != nil {
				// Erro de leitura
				return
			}
			// Escrevendo a mesma mensagem e payload para dst
			if err := dst.WriteMessage(msgType, msg); err != nil {
				// Erro de escrita
				return
			}
		}
	}
}
