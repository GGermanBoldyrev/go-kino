package elasticsearch

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/rs/zerolog/log"
)

type Client struct {
	*elasticsearch.Client
}

type Config struct {
	Host     string
	Port     int
	Scheme   string
	Username string
	Password string
}

const (
	defaultPort   = 9200
	defaultScheme = "http"
)

func New(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Host == "" {
		return nil, errors.New("elasticsearch: host is required")
	}
	cfg.Port = cmp.Or(cfg.Port, defaultPort)
	cfg.Scheme = cmp.Or(cfg.Scheme, defaultScheme)

	opts := []elasticsearch.Option{
		elasticsearch.WithAddresses(fmt.Sprintf("%s://%s:%d", cfg.Scheme, cfg.Host, cfg.Port)),
	}
	if cfg.Username != "" {
		opts = append(opts, elasticsearch.WithBasicAuth(cfg.Username, cfg.Password))
	}

	esClient, err := elasticsearch.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("create client: %w", err)
	}

	client := &Client{Client: esClient}
	if err := client.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}

	return client, nil
}

func (c *Client) Ping(ctx context.Context) error {
	res, err := c.Client.Info(c.Client.Info.WithContext(ctx))
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := res.Body.Close(); closeErr != nil {
			log.Warn().Err(closeErr).Msg("elasticsearch: response body close failed")
		}
	}()

	if res.IsError() {
		return fmt.Errorf("elasticsearch info: %s", res.Status())
	}

	return nil
}

func (c *Client) Close(_ context.Context) error {
	return nil
}
