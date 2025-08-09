package session

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"crypto/cipher"
	"crypto/pkg/filecache"
	"crypto/pkg/matchmaking"
)

type Session struct {
	ID      string
	RoomID  string
	PlayerA *matchmaking.Player
	PlayerB *matchmaking.Player

	// Criptografia para filecache
	Cipher cipher.AEAD

	// Heartbeats e arquivos (protegidos por mu)
	mu        sync.RWMutex
	LastBeatA time.Time
	LastBeatB time.Time
	FileKeys  []string

	// Controle de vida
	done      chan struct{}
	cancel    context.CancelFunc
	closeOnce sync.Once

	// Serialização de escrita por conexão
	writeMuA sync.Mutex
	writeMuB sync.Mutex
}

type controlMessage struct {
	Type string `json:"type"`
}

type FileMessage struct {
	Type    string `json:"type"`           // upload, download
	FileKey string `json:"file_key"`       // identificador único do arquivo
	Data    string `json:"data,omitempty"` // base64 (upload)
}

type FileResponse struct {
	Type    string `json:"type"`              // file, error
	FileKey string `json:"file_key"`          // identificador único do arquivo
	Data    string `json:"data,omitempty"`    // base64 (download)
	Message string `json:"message,omitempty"` // erro
}

// ChatFrame representa uma mensagem de chat simples
type ChatFrame struct {
	Type     string `json:"type"` // chat
	Text     string `json:"text"`
	At       int64  `json:"at,omitempty"`
	Username string `json:"username,omitempty"`
}

// EncryptedFrame transporta mensagens cifradas com nonce
type EncryptedFrame struct {
	Type  string `json:"type"`  // enc
	Nonce string `json:"nonce"` // base64
	Data  string `json:"data"`  // base64
}

// NewSession cria a sessão, sinaliza ready e inicia loops
func NewSession(roomID string, p1, p2 *matchmaking.Player, aead cipher.AEAD) *Session {
	ctx, cancel := context.WithCancel(context.Background())

	s := &Session{
		ID:        uuid.New().String(),
		RoomID:    roomID,
		PlayerA:   p1,
		PlayerB:   p2,
		Cipher:    aead,
		LastBeatA: time.Now(),
		LastBeatB: time.Now(),
		FileKeys:  make([]string, 0, 4),
		done:      make(chan struct{}),
		cancel:    cancel,
	}

	// Sinaliza ready (com write mutex)
	_ = s.sendJSON(s.PlayerA, controlMessage{Type: "ready"})
	_ = s.sendJSON(s.PlayerB, controlMessage{Type: "ready"})

	// Notifica entrada dos usuários
	joinMsgA := map[string]string{
		"type":     "user_joined",
		"username": s.PlayerA.Username,
		"message":  s.PlayerA.Username + " se juntou à sala",
	}
	joinMsgB := map[string]string{
		"type":     "user_joined",
		"username": s.PlayerB.Username,
		"message":  s.PlayerB.Username + " se juntou à sala",
	}
	_ = s.sendJSON(s.PlayerB, joinMsgA) // Notifica B que A entrou
	_ = s.sendJSON(s.PlayerA, joinMsgB) // Notifica A que B entrou

	// Um leitor por conexão: NADA de relay paralelo lendo o mesmo Conn
	go s.handlePlayerMessages(ctx, s.PlayerA)
	go s.handlePlayerMessages(ctx, s.PlayerB)

	// Removido monitor de heartbeats (encerramento agora ocorre via webhook/front-end)

	// Registro global
	RegisterSession(s)
	return s
}

// ---------- Loop do leitor por player ----------

func (s *Session) handlePlayerMessages(_ context.Context, player *matchmaking.Player) {
	for {
		select {
		case <-s.done:
			return
		default:
			mt, raw, err := player.Conn.ReadMessage()
			if err != nil {
				log.Printf("[sess %s] read player %s: %v", s.ID, player.ID, err)
				s.Close()
				return
			}
			if err := s.routeFrame(player, mt, raw); err != nil {
				log.Printf("[sess %s] handle frame player %s: %v", s.ID, player.ID, err)
				// continua o loop
			}
		}
	}
}

func (s *Session) routeFrame(player *matchmaking.Player, mt int, raw []byte) error {
	switch mt {
	case websocket.TextMessage:
		return s.handleTextFrame(player, raw)
	case websocket.BinaryMessage:
		// Relay inline, com serialização de escrita
		return s.relayBinaryToPeer(player, raw)
	default:
		// Ignora Close/Ping/Pong aqui (gorilla gerencia ping/pong)
		return nil
	}
}

func (s *Session) handleTextFrame(player *matchmaking.Player, raw []byte) error {
	typ, ok := s.peekControlType(raw)
	if !ok {
		return nil // ignora texto malformado
	}
	switch typ {
	case "upload":
		return s.handleUpload(player, raw)
	case "download":
		return s.handleDownload(player, raw)
	case "heartbeat":
		s.HandleHeartbeat(player.ID)
		return nil
	case "enc":
		// Repassa frame cifrado diretamente ao par (relay textual)
		var ef EncryptedFrame
		if err := json.Unmarshal(raw, &ef); err != nil {
			log.Printf("[sess %s] erro ao decodificar frame enc: %v", s.ID, err)
			return err
		}
		peer, _ := s.peerOf(player)
		if peer == nil {
			log.Printf("[sess %s] peer não encontrado para relay de %s", s.ID, player.ID)
			return nil
		}
		log.Printf("[sess %s] relayando frame enc de %s para %s", s.ID, player.ID, peer.ID)
		return s.sendJSON(peer, ef)
	default:
		return nil
	}
}

// ---------- Helpers de controle ----------

func (s *Session) peekControlType(raw []byte) (string, bool) {
	var ctrl struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(raw, &ctrl); err != nil || ctrl.Type == "" {
		return "", false
	}
	return ctrl.Type, true
}

func (s *Session) handleUpload(player *matchmaking.Player, raw []byte) error {
	var msg FileMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		return err
	}
	// Decodifica base64
	fileData, err := base64.StdEncoding.DecodeString(msg.Data)
	if err != nil {
		return err
	}
	// Salva cifrado
	if err := filecache.SaveEncryptedFile(msg.FileKey, fileData, s.Cipher); err != nil {
		return err
	}
	// Registra chave
	s.AddFileKey(msg.FileKey)
	log.Printf("[sess %s] file %s salvo (by %s)", s.ID, msg.FileKey, player.ID)
	return nil
}

func (s *Session) handleDownload(player *matchmaking.Player, raw []byte) error {
	var msg FileMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		return err
	}
	fileData, err := filecache.GetEncryptedFile(msg.FileKey, s.Cipher)
	var resp *FileResponse
	if err != nil {
		resp = &FileResponse{Type: "error", Message: "Arquivo não encontrado ou erro ao decifrar"}
	} else {
		resp = &FileResponse{
			Type:    "file",
			FileKey: msg.FileKey,
			Data:    base64.StdEncoding.EncodeToString(fileData),
		}
	}
	return s.sendJSON(player, resp)
}

// ---------- Relay binário inline (sem double-reader) ----------

func (s *Session) relayBinaryToPeer(from *matchmaking.Player, raw []byte) error {
	peer, mu := s.peerOf(from)
	if peer == nil {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()
	return peer.Conn.WriteMessage(websocket.BinaryMessage, raw)
}

func (s *Session) peerOf(p *matchmaking.Player) (*matchmaking.Player, *sync.Mutex) {
	if p == s.PlayerA {
		return s.PlayerB, &s.writeMuB
	}
	return s.PlayerA, &s.writeMuA
}

// ---------- Envios com serialização ----------

func (s *Session) sendJSON(to *matchmaking.Player, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.sendText(to, data)
}

func (s *Session) sendText(to *matchmaking.Player, data []byte) error {
	var mu *sync.Mutex
	if to == s.PlayerA {
		mu = &s.writeMuA
	} else {
		mu = &s.writeMuB
	}
	mu.Lock()
	defer mu.Unlock()
	return to.Conn.WriteMessage(websocket.TextMessage, data)
}

// ---------- Heartbeats, lifecycle e limpeza ----------

func (s *Session) AddFileKey(key string) {
	s.mu.Lock()
	s.FileKeys = append(s.FileKeys, key)
	s.mu.Unlock()
}

// monitorHeartbeats removido — o encerramento por inatividade foi desativado

func (s *Session) HandleHeartbeat(fromID string) {
	now := time.Now()
	s.mu.Lock()
	if fromID == s.PlayerA.ID {
		s.LastBeatA = now
	} else if fromID == s.PlayerB.ID {
		s.LastBeatB = now
	}
	s.mu.Unlock()
}

// ShouldClose sempre retorna false — não há mais fechamento automático por inatividade
func (s *Session) ShouldClose() bool { return false }

func (s *Session) Close() {
	s.closeOnce.Do(func() {
		close(s.done)
		if s.cancel != nil {
			s.cancel()
		}
		// Fechar conexões (desbloqueia leitores)
		_ = s.PlayerA.Conn.Close()
		_ = s.PlayerB.Conn.Close()

		// Limpeza de arquivos
		s.mu.Lock()
		keys := append([]string(nil), s.FileKeys...)
		s.mu.Unlock()
		for _, k := range keys {
			filecache.DeleteFile(k)
		}

		RemoveSession(s)
	})
}
