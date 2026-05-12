
package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)
// Client encapsule le client Redis.
type Client struct {
	rdb *redis.Client
}

// Config contient la configuration Redis.
type Config struct {
	Addr     string
	Password string
	DB       int
}

// NewClient crée un nouveau client Redis.
func NewClient(cfg Config) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 3,
	})

	// Vérifier la connexion
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("impossible de se connecter à Redis: %w", err)
	}

	log.Info().
		Str("addr", cfg.Addr).
		Int("db", cfg.DB).
		Msg("Connexion Redis établie")

	return &Client{rdb: rdb}, nil
}

// Get récupère une valeur depuis Redis.
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	val, err := c.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("clé non trouvée: %s", key)
	}
	if err != nil {
		return "", fmt.Errorf("erreur Redis GET: %w", err)
	}
	return val, nil
}

// Set sauvegarde une valeur dans Redis avec TTL.
func (c *Client) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if err := c.rdb.Set(ctx, key, value, ttl).Err(); err != nil {
		return fmt.Errorf("erreur Redis SET: %w", err)
	}
	return nil
}

// Delete supprime une clé Redis.
func (c *Client) Delete(ctx context.Context, key string) error {
	if err := c.rdb.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("erreur Redis DEL: %w", err)
	}
	return nil
}

// Exists vérifie si une clé existe.
func (c *Client) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.rdb.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("erreur Redis EXISTS: %w", err)
	}
	return n > 0, nil
}

// GetJSON récupère et désérialise un objet JSON depuis Redis.
func (c *Client) GetJSON(ctx context.Context, key string, dest interface{}) error {
	val, err := c.Get(ctx, key)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(val), dest); err != nil {
		return fmt.Errorf("erreur désérialisation JSON depuis Redis: %w", err)
	}
	return nil
}

// SetJSON sérialise et sauvegarde un objet JSON dans Redis.
func (c *Client) SetJSON(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("erreur sérialisation JSON pour Redis: %w", err)
	}
	return c.Set(ctx, key, data, ttl)
}

// Close ferme la connexion Redis.
func (c *Client) Close() error {
	return c.rdb.Close()
}