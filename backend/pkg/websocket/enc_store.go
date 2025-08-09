package websocket

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
)

var (
	encRedis *redis.Client
	encCtx   = context.Background()
	encTTL   = 5 * time.Minute

	// Fallback in-memory store quando Redis não está disponível
	memStore   = make(map[string][]byte)
	memStoreMu sync.RWMutex
	useMemory  = false
)

// SetEncRedis permite configurar o cliente Redis para testes
func SetEncRedis(client *redis.Client) {
	encRedis = client
	useMemory = false
}

func init() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "redis:6379"
	}
	encRedis = redis.NewClient(&redis.Options{Addr: addr})

	// Testa se Redis está disponível
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := encRedis.Ping(ctx).Err(); err != nil {
		if os.Getenv("ENABLE_REDIS_FALLBACK") == "1" {
			fmt.Println("Redis indisponível, usando armazenamento em memória para upload/download")
			useMemory = true
		} else {
			fmt.Println("ERRO: Redis indisponível e fallback desabilitado (defina ENABLE_REDIS_FALLBACK=1 em dev)")
		}
	}
}

func rawSave(key string, data []byte) error {
	if useMemory {
		memStoreMu.Lock()
		memStore[key] = data
		memStoreMu.Unlock()
		return nil
	}
	return encRedis.Set(encCtx, key, data, encTTL).Err()
}

func rawGet(key string) ([]byte, error) {
	if useMemory {
		memStoreMu.RLock()
		data, ok := memStore[key]
		memStoreMu.RUnlock()
		if !ok {
			return nil, fmt.Errorf("key not found")
		}
		return data, nil
	}
	return encRedis.Get(encCtx, key).Bytes()
}

func bytesReader(b []byte) *bytes.Reader { return bytes.NewReader(b) }
