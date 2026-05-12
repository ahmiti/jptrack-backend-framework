package postgres

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog/log"
)

// Config contient la configuration PostgreSQL.
type Config struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// Client encapsule la connexion PostgreSQL via sqlx.
type Client struct {
	DB *sqlx.DB
}

// NewClient crée et valide une connexion PostgreSQL.
func NewClient(cfg Config) (*Client, error) {
	if cfg.MaxOpenConns == 0 {
		cfg.MaxOpenConns = 25
	}
	if cfg.MaxIdleConns == 0 {
		cfg.MaxIdleConns = 5
	}
	if cfg.ConnMaxLifetime == 0 {
		cfg.ConnMaxLifetime = 5 * time.Minute
	}

	db, err := sqlx.Connect("postgres", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("impossible de se connecter à PostgreSQL: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	log.Info().
		Int("max_open_conns", cfg.MaxOpenConns).
		Int("max_idle_conns", cfg.MaxIdleConns).
		Msg("Connexion PostgreSQL établie")

	return &Client{DB: db}, nil
}

// Ping vérifie que la connexion est toujours active.
func (c *Client) Ping() error {
	return c.DB.Ping()
}

// Close ferme la connexion PostgreSQL.
func (c *Client) Close() error {
	return c.DB.Close()
}
