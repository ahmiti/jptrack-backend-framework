package scylla

import (
	"fmt"
	"time"

	"github.com/gocql/gocql"
	"github.com/rs/zerolog/log"
)

// Config contient la configuration ScyllaDB.
type Config struct {
	Hosts    []string
	Keyspace string
	Username string
	Password string
	Timeout  time.Duration
}

// Client encapsule la session ScyllaDB.
type Client struct {
	session *gocql.Session
}

// NewClient crée un nouveau client ScyllaDB.
func NewClient(cfg Config) (*Client, error) {
	cluster := gocql.NewCluster(cfg.Hosts...)
	cluster.Keyspace = cfg.Keyspace
	cluster.Consistency = gocql.LocalQuorum
	cluster.Timeout = cfg.Timeout
	cluster.ConnectTimeout = cfg.Timeout
	cluster.PoolConfig.HostSelectionPolicy = gocql.TokenAwareHostPolicy(gocql.DCAwareRoundRobinPolicy("datacenter1"))
	cluster.RetryPolicy = &gocql.ExponentialBackoffRetryPolicy{
		Min:        time.Second,
		Max:        10 * time.Second,
		NumRetries: 3,
	}

	if cfg.Username != "" && cfg.Password != "" {
		cluster.Authenticator = gocql.PasswordAuthenticator{
			Username: cfg.Username,
			Password: cfg.Password,
		}
	}

	session, err := cluster.CreateSession()
	if err != nil {
		return nil, fmt.Errorf("impossible de se connecter à ScyllaDB: %w", err)
	}

	log.Info().
		Strs("hosts", cfg.Hosts).
		Str("keyspace", cfg.Keyspace).
		Msg("Connexion ScyllaDB établie")

	return &Client{session: session}, nil
}

// Session retourne la session gocql.
func (c *Client) Session() *gocql.Session {
	return c.session
}

// Close ferme la session ScyllaDB.
func (c *Client) Close() {
	c.session.Close()
	log.Info().Msg("Connexion ScyllaDB fermée")
}