package douyin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// TestDomainRegistersOps builds a kit App, registers the douyin domain, and
// asserts the six record operations are present. Those same ops back the CLI,
// the HTTP API, and the MCP server.
func TestDomainRegistersOps(t *testing.T) {
	app := kit.New(BaseIdentity())
	Domain{}.Register(app)
	have := map[string]bool{}
	for _, op := range app.Ops() {
		have[op.Meta().Name] = true
	}
	for _, w := range []string{"hot", "video", "user", "posts", "comments", "search"} {
		if !have[w] {
			t.Errorf("missing operation %q", w)
		}
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		in       string
		wantType string
		wantID   string
	}{
		{"7212345678901234567", "video", "7212345678901234567"},
		{"https://www.douyin.com/video/7212345678901234567", "video", "7212345678901234567"},
		{"MS4wLjABAAAAxyz", "user", "MS4wLjABAAAAxyz"},
		{"https://www.douyin.com/user/MS4wLjABAAAAxyz", "user", "MS4wLjABAAAAxyz"},
	}
	for _, c := range cases {
		gotType, gotID, err := Domain{}.Classify(c.in)
		if err != nil {
			t.Errorf("Classify(%q) error: %v", c.in, err)
			continue
		}
		if gotType != c.wantType || gotID != c.wantID {
			t.Errorf("Classify(%q) = (%q, %q), want (%q, %q)", c.in, gotType, gotID, c.wantType, c.wantID)
		}
	}
}

func TestClassifyUnrecognized(t *testing.T) {
	if _, _, err := (Domain{}).Classify(""); err == nil {
		t.Fatal("Classify(\"\") want error, got nil")
	}
}

func TestLocate(t *testing.T) {
	cases := []struct {
		uriType string
		id      string
		want    string
	}{
		{"video", "7212345678901234567", Host + "/video/7212345678901234567"},
		{"user", "MS4wLjABAAAAxyz", Host + "/user/MS4wLjABAAAAxyz"},
	}
	for _, c := range cases {
		got, err := Domain{}.Locate(c.uriType, c.id)
		if err != nil {
			t.Errorf("Locate(%q, %q) error: %v", c.uriType, c.id, err)
			continue
		}
		if got != c.want {
			t.Errorf("Locate(%q, %q) = %q, want %q", c.uriType, c.id, got, c.want)
		}
	}
	if _, err := (Domain{}).Locate("nope", "x"); err == nil {
		t.Fatal("Locate with unknown type want error, got nil")
	}
}

func TestClassifyLocateRoundTrip(t *testing.T) {
	// A video URL classifies to (video, id); Locate rebuilds the same URL, and
	// re-classifying it lands on the same resource.
	const link = "https://www.douyin.com/video/7212345678901234567"
	typ, id, err := Domain{}.Classify(link)
	if err != nil {
		t.Fatal(err)
	}
	url, err := Domain{}.Locate(typ, id)
	if err != nil {
		t.Fatal(err)
	}
	typ2, id2, err := Domain{}.Classify(url)
	if err != nil {
		t.Fatal(err)
	}
	if typ2 != typ || id2 != id {
		t.Fatalf("round trip drifted: (%q,%q) -> %q -> (%q,%q)", typ, id, url, typ2, id2)
	}
}

func TestDefaults(t *testing.T) {
	var c kit.Config
	Defaults(&c)
	def := DefaultConfig()
	if c.Rate != def.Rate || c.Timeout != def.Timeout || c.UserAgent != def.UserAgent {
		t.Errorf("Defaults did not seed douyin baseline: %+v", c)
	}
}

func TestMapErr(t *testing.T) {
	if MapErr(nil) != nil {
		t.Error("nil should map to nil")
	}
	if got := MapErr(ErrNotFound); errs.KindOf(got) != errs.KindNotFound {
		t.Errorf("ErrNotFound maps to %v, want not-found", errs.KindOf(got))
	}
	if got := MapErr(ErrWalled); errs.KindOf(got) != errs.KindNeedAuth {
		t.Errorf("ErrWalled maps to %v, want need-auth", errs.KindOf(got))
	}
}

func TestEffectiveLimit(t *testing.T) {
	if got := effectiveLimit(0, 35); got != 35 {
		t.Errorf("effectiveLimit(0, 35) = %d, want 35", got)
	}
	if got := effectiveLimit(10, 35); got != 10 {
		t.Errorf("effectiveLimit(10, 35) = %d, want 10", got)
	}
}

// muxClient returns a douyin Client whose two surfaces (the open billboard host
// and the signed API host) both point at one httptest server, routed by request
// path. It is the in-process fixture the handler tests drive instead of the live
// Douyin hosts.
func muxClient(t *testing.T) *Client {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(r.URL.Path, "/web/api/v2/hotsearch/billboard/word/"):
			_, _ = w.Write([]byte(`{"status_code":0,"word_list":[
				{"word":"first topic","hot_value":9000000,"label":3},
				{"word":"second topic","hot_value":8000000,"label":0}
			]}`))
		case strings.HasPrefix(r.URL.Path, "/aweme/v1/web/aweme/detail/"):
			_, _ = w.Write([]byte(`{"status_code":0,"aweme_detail":{
				"aweme_id":"7212345678901234567","desc":"a clip","create_time":1700000000,
				"author":{"sec_uid":"MS4wLjABAAAAauthor","nickname":"Creator","unique_id":"creator"},
				"music":{"id_str":"123","title":"a song","author":"singer","duration":30},
				"video":{"duration":15000,"width":720,"height":1280,"cover":{"url_list":["https://cover"]},"play_addr":{"url_list":["https://play"]}},
				"statistics":{"digg_count":1234,"comment_count":56,"share_count":7,"play_count":89000,"collect_count":12}
			}}`))
		case strings.HasPrefix(r.URL.Path, "/aweme/v1/web/user/profile/other/"):
			_, _ = w.Write([]byte(`{"status_code":0,"user":{
				"sec_uid":"MS4wLjABAAAAprofile","uid":"99","nickname":"Pro File","unique_id":"profile",
				"signature":"a bio","custom_verify":"official","follower_count":1000,"following_count":50,
				"total_favorited":5000,"aweme_count":42,"avatar_larger":{"url_list":["https://av"]}
			}}`))
		case strings.HasPrefix(r.URL.Path, "/aweme/v1/web/aweme/post/"):
			_, _ = w.Write([]byte(`{"status_code":0,"max_cursor":0,"has_more":0,"aweme_list":[
				{"aweme_id":"111","desc":"post one","author":{"sec_uid":"MS4wLjABAAAAauthor","unique_id":"creator"},"statistics":{"digg_count":10}},
				{"aweme_id":"222","desc":"post two","author":{"sec_uid":"MS4wLjABAAAAauthor","unique_id":"creator"},"statistics":{"digg_count":20}}
			]}`))
		case strings.HasPrefix(r.URL.Path, "/aweme/v1/web/comment/list/"):
			_, _ = w.Write([]byte(`{"status_code":0,"cursor":0,"has_more":0,"comments":[
				{"cid":"c1","aweme_id":"7212345678901234567","text":"nice","create_time":1700000100,"digg_count":3,"reply_comment_total":1,"user":{"uid":"5","unique_id":"fan","nickname":"Fan"}},
				{"cid":"c2","aweme_id":"7212345678901234567","text":"cool","create_time":1700000200,"digg_count":2,"user":{"uid":"6","unique_id":"fan2","nickname":"Fan Two"}}
			]}`))
		case strings.HasPrefix(r.URL.Path, "/aweme/v1/web/general/search/single/"):
			_, _ = w.Write([]byte(`{"status_code":0,"cursor":0,"has_more":0,"data":[
				{"type":1,"aweme_info":{"aweme_id":"333","desc":"a hit","author":{"nickname":"Hitter"}}},
				{"type":4,"user_list":[{"user_info":{"sec_uid":"MS4wLjABAAAAhit","nickname":"User Hit","unique_id":"userhit"}}]}
			]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(ts.Close)

	cfg := DefaultConfig()
	cfg.Rate = 0
	c := NewClient(cfg)
	c.hotBase = ts.URL
	c.apiBase = ts.URL
	return c
}

func TestHandlersEmit(t *testing.T) {
	c := muxClient(t)
	ctx := context.Background()

	topics, err := c.Hot(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) != 2 || topics[0].Word != "first topic" || topics[0].Rank != 1 {
		t.Errorf("hot emitted %+v", topics)
	}

	v, err := c.VideoByID(ctx, "7212345678901234567")
	if err != nil {
		t.Fatal(err)
	}
	if v.ID != "7212345678901234567" || v.AuthorNick != "Creator" || v.DiggCount != 1234 {
		t.Errorf("video = %+v", v)
	}
	if v.URL != Host+"/video/7212345678901234567" {
		t.Errorf("video url = %q", v.URL)
	}

	u, err := c.UserBySecUID(ctx, "MS4wLjABAAAAprofile")
	if err != nil {
		t.Fatal(err)
	}
	if u.Nickname != "Pro File" || !u.Verified || u.FollowerCount != 1000 {
		t.Errorf("user = %+v", u)
	}

	posts, err := c.Posts(ctx, "MS4wLjABAAAAauthor", 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 || posts[0].ID != "111" {
		t.Errorf("posts = %+v", posts)
	}

	comments, err := c.Comments(ctx, "7212345678901234567", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(comments) != 2 || comments[0].Text != "nice" || comments[0].LikeCount != 3 {
		t.Errorf("comments = %+v", comments)
	}

	hits, err := c.Search(ctx, "a query", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 || hits[0].Type != "video" || hits[1].Type != "user" {
		t.Errorf("search = %+v", hits)
	}
}

// TestWalled asserts that an empty body and an __ac challenge body both degrade
// to ErrWalled rather than empty records or a crash.
func TestWalled(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "detail") {
			// The signed surface returns an HTML __ac challenge shell.
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><script>var __ac_nonce="x";</script></head><body></body></html>`))
			return
		}
		// The open surface returns a 200 with an empty body.
		_, _ = w.Write([]byte(""))
	}))
	t.Cleanup(ts.Close)

	cfg := DefaultConfig()
	cfg.Rate = 0
	c := NewClient(cfg)
	c.hotBase = ts.URL
	c.apiBase = ts.URL

	if _, err := c.Hot(context.Background(), 0); err != ErrWalled {
		t.Errorf("empty body: got %v, want ErrWalled", err)
	}
	if _, err := c.VideoByID(context.Background(), "1"); err != ErrWalled {
		t.Errorf("__ac challenge: got %v, want ErrWalled", err)
	}
}
