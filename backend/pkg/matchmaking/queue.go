package matchmaking

import (
	"github.com/gorilla/websocket"
	"sync"
	"time"
)

// Player encapsula tudo que precisamos para parear
type Player struct {
	ID          string
	Username    string
	MedianRTT   time.Duration
	PublicKey   [32]byte
	PrivateKey  [32]byte
	EnqueueTime time.Time
	Conn        *websocket.Conn
}

// Queue gerencia uma lista de jogadores aguardando encontro
type Queue struct {
	mu      sync.Mutex
	players []*Player
}

// NewQueue cria uma fila vazia
func NewQueue() *Queue {
	return &Queue{players: make([]*Player, 0)}
}

// Adiciona p ao final da fila
func (queue *Queue) Enqueue(player *Player) {
	queue.mu.Lock()
	defer queue.mu.Unlock()

	player.EnqueueTime = time.Now()
	queue.players = append(queue.players, player)
}

// Remove da fila
func (queue *Queue) Dequeue(i int) *Player {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	return queue.DequeueLocked(i)
}

// dequeueLocked() remove e retorna o jogador na posicao i.
// funcao que chama deve segurar o lock com queue.mu.Lock()
func (queue *Queue) DequeueLocked(i int) *Player {
	player := queue.players[i]
	queue.players = append(queue.players[:i], queue.players[i+1:]...)
	return player
}

// Matchmake() busca o primeiro par compativel e os remove da fila
// Retorna (nil, nil) se nenhum par for encontrado
func (queue *Queue) Matchmake() (*Player, *Player) {
	queue.mu.Lock()
	defer queue.mu.Unlock()

	n := len(queue.players)
	for i := 0; i < n; i++ {
		player1 := queue.players[i]
		tolerance1 := ComputeTolerance(player1.EnqueueTime)

		for j := i + 1; j < n; j++ {
			player2 := queue.players[j]
			tolerance2 := ComputeTolerance(player2.EnqueueTime)

			// diferenca absoluta entre rtt
			delta := player1.MedianRTT - player2.MedianRTT
			if delta < 0 {
				delta = -delta
			}

			// calcula tolerancia maxima aplicavel
			maxAllowed := tolerance1
			if tolerance2 < maxAllowed {
				maxAllowed = tolerance2
			}

			if delta <= maxAllowed {
				if j > i {
					queue.DequeueLocked(j)
					queue.DequeueLocked(i)
				} else {
					queue.DequeueLocked(i)
					queue.DequeueLocked(j)
				}

				return player1, player2
			}
		}
	}
	return nil, nil
}
