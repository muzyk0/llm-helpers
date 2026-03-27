package redis

import (
	"context"
	"errors"
	"fmt"

	goredis "github.com/redis/go-redis/v9"

	sharedconfig "example.com/yourorg/yourservice/internal/shared/config"
)

var ErrNotStarted = errors.New("redis client not started")

type Client struct {
	cfg    sharedconfig.RedisConfig
	client *goredis.Client
}

func New(cfg sharedconfig.RedisConfig) *Client {
	return &Client{cfg: cfg}
}

func (c *Client) Enabled() bool {
	return c.cfg.Addr != ""
}

func (c *Client) Required() bool {
	return c.cfg.Required
}

func (c *Client) Start(ctx context.Context) error {
	if !c.Enabled() || c.client != nil {
		return nil
	}

	client := goredis.NewClient(&goredis.Options{
		Addr:         c.cfg.Addr,
		Username:     c.cfg.Username,
		Password:     c.cfg.Password,
		DB:           c.cfg.DB,
		ReadTimeout:  c.cfg.ConnectTimeout,
		WriteTimeout: c.cfg.ConnectTimeout,
		DialTimeout:  c.cfg.ConnectTimeout,
	})

	ctx, cancel := context.WithTimeout(ctx, c.cfg.ConnectTimeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return fmt.Errorf("ping redis: %w", err)
	}

	c.client = client
	return nil
}

func (c *Client) Ping(ctx context.Context) error {
	if !c.Enabled() {
		return nil
	}
	if c.client == nil {
		return ErrNotStarted
	}
	return c.client.Ping(ctx).Err()
}

func (c *Client) Client() *goredis.Client {
	return c.client
}

func (c *Client) Close() error {
	if c.client == nil {
		return nil
	}
	err := c.client.Close()
	c.client = nil
	return err
}
