package douyin_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/douyin-cli/douyin"
)

const mockHotResponse = `{
  "status_code": 0,
  "active_time": "2026-06-14 09:53:58",
  "word_list": [
    {"word": "巴西1:1摩洛哥", "hot_value": 12120271, "label": 3},
    {"word": "马刺vs尼克斯", "hot_value": 12099527, "label": 1}
  ]
}`

const mockAPIErrorResponse = `{
  "status_code": 1,
  "active_time": "",
  "word_list": []
}`

func newTestClient(ts *httptest.Server) *douyin.Client {
	cfg := douyin.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return douyin.NewClient(cfg)
}

func TestHotSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(mockHotResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Hot(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestHotParsesResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockHotResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	topics, err := c.Hot(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) != 2 {
		t.Fatalf("got %d topics, want 2", len(topics))
	}

	top := topics[0]
	if top.Rank != 1 {
		t.Errorf("rank = %d, want 1", top.Rank)
	}
	if top.Word != "巴西1:1摩洛哥" {
		t.Errorf("word = %q", top.Word)
	}
	if top.HotValue != 12120271 {
		t.Errorf("hot_value = %d, want 12120271", top.HotValue)
	}
	if top.Label != "3" {
		t.Errorf("label = %q, want \"3\"", top.Label)
	}

	second := topics[1]
	if second.Rank != 2 {
		t.Errorf("rank = %d, want 2", second.Rank)
	}
	if second.Label != "1" {
		t.Errorf("label = %q, want \"1\"", second.Label)
	}
}

func TestHotRespectsLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockHotResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	topics, err := c.Hot(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) != 1 {
		t.Fatalf("got %d topics with limit=1, want 1", len(topics))
	}
}

func TestHotRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(mockHotResponse))
	}))
	defer srv.Close()

	cfg := douyin.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := douyin.NewClient(cfg)

	start := time.Now()
	_, err := c.Hot(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestHotAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockAPIErrorResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Hot(context.Background(), 0)
	if err == nil {
		t.Fatal("expected error from non-zero status_code, got nil")
	}
	if !strings.Contains(err.Error(), "status_code=1") {
		t.Errorf("error = %v, want status_code=1", err)
	}
}
