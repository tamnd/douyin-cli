// Package douyin is the library behind the douyin command: the HTTP client,
// request shaping, and the typed data models for Douyin (抖音) hot search.
//
// The client fetches trending topics from the public iesdouyin API at
// https://www.iesdouyin.com/web/api/v2/hotsearch/billboard/word/. No
// authentication is required. It sets a real browser User-Agent (the API is
// UA-sensitive), paces requests, and retries transient 429/5xx errors with
// exponential backoff.
package douyin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Config holds constructor parameters for Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults. The UserAgent mimics a real browser
// because iesdouyin returns errors on non-browser UAs.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://www.iesdouyin.com",
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the Douyin iesdouyin API.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client configured by cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// Hot fetches Douyin hot-search trending topics. limit <= 0 returns all items
// (up to 50 as the API provides). Topics are ranked 1-based.
func (c *Client) Hot(ctx context.Context, limit int) ([]Topic, error) {
	url := c.cfg.BaseURL + "/web/api/v2/hotsearch/billboard/word/"
	raw, err := c.get(ctx, url)
	if err != nil {
		return nil, err
	}
	var resp wireResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode hot: %w", err)
	}
	if resp.StatusCode != 0 {
		return nil, fmt.Errorf("api error: status_code=%d", resp.StatusCode)
	}

	words := resp.WordList
	if limit > 0 && limit < len(words) {
		words = words[:limit]
	}

	out := make([]Topic, 0, len(words))
	for i, w := range words {
		out = append(out, Topic{
			Rank:     i + 1,
			Word:     w.Word,
			HotValue: w.HotValue,
			Label:    fmt.Sprintf("%d", w.Label),
		})
	}
	return out, nil
}

// get performs a single GET with pacing and retry logic.
func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.do(ctx, url)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
