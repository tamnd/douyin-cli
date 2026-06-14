// Package douyin is the library behind the douyin command line: the HTTP client,
// the open hot-search billboard, the signed web API calls, and the typed data
// models for Douyin (抖音).
//
// Two hosts feed the records. The open plane reads
// www.iesdouyin.com/web/api/v2/hotsearch/billboard/* and needs no signing. The
// API plane calls www.douyin.com/aweme/v1/web/* with an X-Bogus signature and an
// msToken, the way the web client signs them. The API plane sits behind an
// anti-bot wall that scores the caller; when it wins it serves an empty body or
// a __ac challenge stub, so the client returns ErrWalled and the command layer
// reports it honestly instead of a silent empty result.
package douyin

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/tamnd/douyin-cli/pkg/dysign"
)

// Host is the web origin the signed API targets.
const Host = "https://www.douyin.com"

// hotHost is the open billboard origin. It needs no signing.
const hotHost = "https://www.iesdouyin.com"

// DefaultUserAgent is a current desktop Chrome string. An honest, real
// User-Agent is both polite and the thing most likely to keep a session
// unblocked, because the Douyin API scores non-browser callers.
const DefaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"

// ErrWalled means the anti-bot wall served a challenge or a signed call came
// back empty. The surface needs a residential session (a China IP and a warm
// __ac cookie).
var ErrWalled = errors.New("douyin served an anti-bot challenge (this surface needs a residential session)")

// ErrNotFound means the call parsed but carried no record for the request, for
// example an aweme id that does not exist or a private profile with no items.
var ErrNotFound = errors.New("not found")

// Config holds the tunable client settings.
type Config struct {
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns polite defaults: a 600ms gap between requests, a 30s
// timeout, and five retries on transient errors.
func DefaultConfig() Config {
	return Config{
		UserAgent: DefaultUserAgent,
		Rate:      600 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   5,
	}
}

// Client talks to Douyin over HTTP.
type Client struct {
	cfg     Config
	http    *http.Client
	signer  *dysign.Signer
	hotBase string
	apiBase string
	mu      sync.Mutex
	last    time.Time
}

// NewClient builds a Client from cfg.
func NewClient(cfg Config) *Client {
	if cfg.UserAgent == "" {
		cfg.UserAgent = DefaultUserAgent
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	return &Client{
		cfg:     cfg,
		http:    &http.Client{Timeout: cfg.Timeout},
		hotBase: hotHost,
		apiBase: Host,
		signer: &dysign.Signer{
			NowMillis: func() int64 { return time.Now().UnixMilli() },
			Rand: func(n int) []byte {
				b := make([]byte, n)
				_, _ = rand.Read(b)
				return b
			},
		},
	}
}

// UserAgent returns the configured User-Agent.
func (c *Client) UserAgent() string { return c.cfg.UserAgent }

// GetHot fetches an open billboard endpoint and returns its JSON body. It needs
// no signing. An empty body or an __ac challenge stub maps to ErrWalled.
func (c *Client) GetHot(ctx context.Context, path, rawQuery string) ([]byte, error) {
	url := c.hotBase + path
	if rawQuery != "" {
		url += "?" + rawQuery
	}
	body, err := c.get(ctx, url, map[string]string{
		"Accept":          "application/json, text/plain, */*",
		"Accept-Language": "zh-CN,zh;q=0.9,en;q=0.8",
		"Referer":         hotHost + "/",
	})
	if err != nil {
		return nil, err
	}
	if walled(body) {
		return nil, ErrWalled
	}
	return body, nil
}

// GetAPI signs an /aweme/v1/web/{path} call, fetches it, and returns the JSON
// body. An empty body or an __ac challenge stub on a 200 is the wall gating the
// call, so it maps to ErrWalled.
func (c *Client) GetAPI(ctx context.Context, path, rawQuery string) ([]byte, error) {
	signed := c.signer.Sign(rawQuery, c.cfg.UserAgent)
	url := c.apiBase + path + "?" + signed.Query
	headers := map[string]string{
		"Accept":          "application/json, text/plain, */*",
		"Accept-Language": "zh-CN,zh;q=0.9,en;q=0.8",
		"Referer":         Host + "/",
		"Origin":          Host,
	}
	maps.Copy(headers, signed.Headers)
	body, err := c.get(ctx, url, headers)
	if err != nil {
		return nil, err
	}
	if walled(body) {
		return nil, ErrWalled
	}
	return body, nil
}

// Raw fetches an arbitrary url with the open browser headers and returns the
// body untouched. It is the escape hatch behind `douyin raw`: it does no signing
// and no parsing, so it works for the open billboards and shows exactly what the
// wall returns on a signed surface. An empty body or an __ac challenge stub maps
// to ErrWalled.
func (c *Client) Raw(ctx context.Context, url string) ([]byte, error) {
	body, err := c.get(ctx, url, map[string]string{
		"Accept":          "application/json, text/plain, */*",
		"Accept-Language": "zh-CN,zh;q=0.9,en;q=0.8",
		"Referer":         Host + "/",
	})
	if err != nil {
		return nil, err
	}
	if walled(body) {
		return nil, ErrWalled
	}
	return body, nil
}

// walled reports whether a 200 body is the anti-bot wall: an empty body, or an
// HTML page carrying the __ac challenge. A genuine JSON answer is never walled.
func walled(body []byte) bool {
	s := strings.TrimSpace(string(body))
	if s == "" {
		return true
	}
	// A JSON answer starts with { or [. Anything else on this surface is the
	// HTML challenge shell, which carries the __ac fingerprint script.
	if s[0] != '{' && s[0] != '[' {
		if strings.Contains(s, "__ac") || strings.Contains(strings.ToLower(s), "<html") {
			return true
		}
	}
	return false
}

func (c *Client) get(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url, headers)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string, headers map[string]string) (body []byte, retry bool, err error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.http.Do(req)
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
	b, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

// pace blocks until at least Rate has passed since the previous request.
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
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}
