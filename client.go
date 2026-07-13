package fantasycalc

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Client represents a client connection to the FantasyCalc API.
// FantasyCalc publishes no rate limits; values refresh daily, so
// callers should cache responses rather than poll.
type Client struct {
	client  *http.Client
	baseURL string
}

// Config holds configuration options for creating a Client.
type Config struct {
	Timeout time.Duration
}

const defaultTimeout = 30 // Default timeout in seconds

// NewClient creates a new Client using the provided configuration.
func NewClient(ctx context.Context, config Config) (*Client, error) {
	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	config.setDefaults()
	client := &http.Client{
		Timeout: config.Timeout,
	}

	return &Client{
		client:  client,
		baseURL: endpointBaseURL,
	}, nil
}

// validate checks if the Config fields are valid.
func (c *Config) validate() error {
	if c.Timeout < 0 {
		return errors.New("Timeout must be greater than zero")
	}

	return nil
}

// setDefaults applies default values to zero-valued config fields
func (c *Config) setDefaults() {
	if c.Timeout == 0 {
		c.Timeout = defaultTimeout * time.Second
	}
}
