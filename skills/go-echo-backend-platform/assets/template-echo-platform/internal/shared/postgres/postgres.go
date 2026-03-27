package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	sharedconfig "example.com/yourorg/yourservice/internal/shared/config"
)

var ErrNotStarted = errors.New("postgres client not started")

type Client struct {
	cfg  sharedconfig.PostgresConfig
	pool *pgxpool.Pool
}

func New(cfg sharedconfig.PostgresConfig) *Client {
	return &Client{cfg: cfg}
}

func (c *Client) Enabled() bool {
	return c.cfg.DSN != ""
}

func (c *Client) Required() bool {
	return c.cfg.Required
}

func (c *Client) Start(ctx context.Context) error {
	if !c.Enabled() || c.pool != nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, c.cfg.ConnectTimeout)
	defer cancel()

	config, err := pgxpool.ParseConfig(c.cfg.DSN)
	if err != nil {
		return fmt.Errorf("parse postgres config: %w", err)
	}

	config.MaxConns = c.cfg.MaxOpenConns
	config.MinConns = c.cfg.MinOpenConns

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("create postgres pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return fmt.Errorf("ping postgres: %w", err)
	}

	c.pool = pool
	return nil
}

func (c *Client) Ping(ctx context.Context) error {
	if !c.Enabled() {
		return nil
	}
	if c.pool == nil {
		return ErrNotStarted
	}
	return c.pool.Ping(ctx)
}

func (c *Client) Pool() *pgxpool.Pool {
	return c.pool
}

func (c *Client) Close() {
	if c.pool != nil {
		c.pool.Close()
		c.pool = nil
	}
}
