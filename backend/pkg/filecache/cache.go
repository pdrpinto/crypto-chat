package filecache

import (
	"context"
	"crypto/cipher"
	"fmt"
	"os"
	"sync"
	"time"

	"crypto/pkg/encryption"

	"github.com/go-redis/redis/v8"
)

var (
	redisClient *redis.Client
	ctx         = context.Background()

	// Fallback in-memory store quando Redis não está disponível
	memCache    = make(map[string][]byte)
	memCacheMu  sync.RWMutex
	useMemCache = false
)

func init() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "redis:6379"
	}
	redisClient = redis.NewClient(&redis.Options{Addr: addr})

	// Testa se Redis está disponível
	testCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := redisClient.Ping(testCtx).Err(); err != nil {
		if os.Getenv("ENABLE_REDIS_FALLBACK") == "1" {
			fmt.Println("Redis indisponível, usando cache em memória para filecache")
			useMemCache = true
		} else {
			fmt.Println("ERRO: Redis indisponível e fallback desabilitado (defina ENABLE_REDIS_FALLBACK=1 em dev)")
		}
	}
}

func SaveEncryptedFile(key string, data []byte, aead cipher.AEAD) error {
	ciphertext, err := encryption.Encrypt(aead, data)
	if err != nil {
		return err
	}

	if useMemCache {
		memCacheMu.Lock()
		memCache[key] = ciphertext
		memCacheMu.Unlock()
		return nil
	}
	return redisClient.Set(ctx, key, ciphertext, 5*time.Minute).Err()
}

// Recupera o blob cifrado do Redis e decifra com AES GCM, retorna o plaintext ou erro
func GetEncryptedFile(key string, aead cipher.AEAD) ([]byte, error) {
	var ciphertext []byte
	var err error

	if useMemCache {
		memCacheMu.RLock()
		ct, ok := memCache[key]
		memCacheMu.RUnlock()
		if !ok {
			return nil, fmt.Errorf("key not found")
		}
		ciphertext = ct
	} else {
		ciphertext, err = redisClient.Get(ctx, key).Bytes()
		if err != nil {
			return nil, err
		}
	}

	return encryption.Decrypt(aead, ciphertext)
}

// Remove a entrada key do redis para limpeza manual de arquivos antes do TTL expirar.
func DeleteFile(key string) error {
	if useMemCache {
		memCacheMu.Lock()
		delete(memCache, key)
		memCacheMu.Unlock()
		return nil
	}
	return redisClient.Del(ctx, key).Err()
}
