package ping

import (
	"fmt"
	"sort"
	"time"

	"github.com/gorilla/websocket"
)

// MeasureMedianRTT envia 5 pings via websocket e retorna o rtt mediano. Cada ping
// espera um pong textual. Em clientes, implementar um handler que responda de acordo.

func MeasureMedianRTT(ws *websocket.Conn) (time.Duration, error) {
	const samples = 5
	var rtts []time.Duration

	for i := 0; i < samples; i++ {
		start := time.Now()
		if err := ws.WriteMessage(websocket.TextMessage, []byte("ping")); err != nil {
			return 0, fmt.Errorf("error writing to websocket ping: %v", err)
		}
		_, msg, err := ws.ReadMessage()
		if err != nil {
			return 0, fmt.Errorf("error reading from websocket pong: %v", err)
		}

		if string(msg) != "pong" {
			return 0, fmt.Errorf("expected pong message, got: %s", msg)
		}

		rtts = append(rtts, time.Since(start))
		time.Sleep(50 * time.Millisecond) // Espera 50ms

	}

	return median(rtts), nil
}

// median retorna o valor mediano de um slice de time.Duration, pressupondo que len(d) >= 1.
func median(d []time.Duration) time.Duration {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return d[len(d)/2]
}
