package douyin

import (
	"context"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// ops.go declares the record-stream commands as kit operations. Each one is
// declared once and exposed as a CLI subcommand, an HTTP route, and an MCP tool;
// kit renders the records in every format, applies --limit, tees them into --db,
// and (for the URI-tagged ops) lets a host dereference them by douyin:// URI.
//
// The single-record reads (video, user) carry URI metadata so a host can
// dereference douyin://video/<id> and douyin://user/<sec_uid>. The list reads
// (posts, comments) are members of a parent resource, so they answer `ant ls`.
// The raw byte dump and the version banner do not fit the emit-records shape and
// stay as escape-hatch commands in the cli package.
func registerOps(app *kit.App) {
	registerHot(app)
	registerVideo(app)
	registerUser(app)
	registerPosts(app)
	registerComments(app)
	registerSearch(app)
}

// effectiveLimit picks the per-command default when -n is unset.
func effectiveLimit(n, def int) int {
	if n > 0 {
		return n
	}
	return def
}

// --- hot ---

type hotIn struct {
	Tab   string   `kit:"flag" help:"billboard tab: realtime|video|music|star"`
	Limit int      `kit:"flag,inherit" help:"max records"`
	Sess  *Session `kit:"inject"`
}

func registerHot(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name: "hot", Group: "read",
		Summary: "Hot-search billboard (抖音热搜)",
	}, func(ctx context.Context, in hotIn, emit func(Topic) error) error {
		tab := in.Tab
		if tab == "" {
			tab = "realtime"
		}
		limit := effectiveLimit(in.Limit, 50)
		in.Sess.Progressf("fetching %s billboard", tab)
		var (
			topics []Topic
			err    error
		)
		switch tab {
		case "realtime":
			topics, err = in.Sess.Client.Hot(ctx, limit)
		case "video":
			topics, err = in.Sess.Client.HotVideo(ctx, limit)
		case "music":
			topics, err = in.Sess.Client.HotMusic(ctx, limit)
		case "star":
			topics, err = in.Sess.Client.HotStar(ctx, limit)
		default:
			return errs.Usage("unknown tab %q (want realtime|video|music|star)", tab)
		}
		if err != nil {
			return MapErr(err)
		}
		return emitAll(topics, emit)
	})
}

// --- video ---

type videoIn struct {
	Ref  string   `kit:"arg" help:"video url or aweme id"`
	Sess *Session `kit:"inject"`
}

func registerVideo(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name: "video", Group: "read", Single: true,
		Summary:  "One video record",
		URIType:  "video",
		Resolver: true,
		Args:     []kit.Arg{{Name: "url-or-id", Help: "video url or numeric aweme id"}},
	}, func(ctx context.Context, in videoIn, emit func(Video) error) error {
		id, err := ParseVideoID(in.Ref)
		if err != nil {
			return errs.Usage("%s", err.Error())
		}
		in.Sess.Progressf("fetching video %s", id)
		v, err := in.Sess.Client.VideoByID(ctx, id)
		if err != nil {
			return MapErr(err)
		}
		return emit(v)
	})
}

// --- user ---

type userIn struct {
	Ref  string   `kit:"arg" help:"sec_uid or profile url"`
	Sess *Session `kit:"inject"`
}

func registerUser(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name: "user", Group: "read", Single: true,
		Summary:  "Profile record for a sec_uid",
		URIType:  "user",
		Resolver: true,
		Args:     []kit.Arg{{Name: "secuid-or-url", Help: "sec_uid or profile url"}},
	}, func(ctx context.Context, in userIn, emit func(User) error) error {
		secUID, err := ParseSecUID(in.Ref)
		if err != nil {
			return errs.Usage("%s", err.Error())
		}
		in.Sess.Progressf("fetching profile %s", secUID)
		u, err := in.Sess.Client.UserBySecUID(ctx, secUID)
		if err != nil {
			return MapErr(err)
		}
		return emit(u)
	})
}

// --- posts (members of a user) ---

type postsIn struct {
	Ref    string   `kit:"arg" help:"sec_uid or profile url"`
	Cursor string   `kit:"flag" help:"resume from a paging cursor"`
	Limit  int      `kit:"flag,inherit" help:"max records"`
	Sess   *Session `kit:"inject"`
}

func registerPosts(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name: "posts", Group: "read", List: true,
		Summary: "A user's public videos",
		URIType: "user",
		Args:    []kit.Arg{{Name: "secuid-or-url", Help: "sec_uid or profile url"}},
	}, func(ctx context.Context, in postsIn, emit func(Video) error) error {
		secUID, err := ParseSecUID(in.Ref)
		if err != nil {
			return errs.Usage("%s", err.Error())
		}
		in.Sess.Progressf("fetching posts for %s", secUID)
		vids, err := in.Sess.Client.Posts(ctx, secUID, effectiveLimit(in.Limit, 35), in.Cursor)
		if err != nil {
			return MapErr(err)
		}
		return emitAll(vids, emit)
	})
}

// --- comments (members of a video) ---

type commentsIn struct {
	Ref   string   `kit:"arg" help:"video url or aweme id"`
	Limit int      `kit:"flag,inherit" help:"max records"`
	Sess  *Session `kit:"inject"`
}

func registerComments(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name: "comments", Group: "read", List: true,
		Summary: "Comments under a video",
		URIType: "video",
		Args:    []kit.Arg{{Name: "url-or-id", Help: "video url or numeric aweme id"}},
	}, func(ctx context.Context, in commentsIn, emit func(Comment) error) error {
		id, err := ParseVideoID(in.Ref)
		if err != nil {
			return errs.Usage("%s", err.Error())
		}
		in.Sess.Progressf("fetching comments for video %s", id)
		comments, err := in.Sess.Client.Comments(ctx, id, effectiveLimit(in.Limit, 50))
		if err != nil {
			return MapErr(err)
		}
		return emitAll(comments, emit)
	})
}

// --- search ---

type searchIn struct {
	Query []string `kit:"arg,variadic" help:"search terms"`
	Limit int      `kit:"flag,inherit" help:"max records"`
	Sess  *Session `kit:"inject"`
}

func registerSearch(app *kit.App) {
	kit.Handle(app, kit.OpMeta{
		Name: "search", Group: "read",
		Summary: "Mixed search hits (videos and users)",
		Args:    []kit.Arg{{Name: "query", Help: "search terms", Variadic: true}},
	}, func(ctx context.Context, in searchIn, emit func(SearchHit) error) error {
		q := strings.Join(in.Query, " ")
		in.Sess.Progressf("searching for %q", q)
		hits, err := in.Sess.Client.Search(ctx, q, effectiveLimit(in.Limit, 20))
		if err != nil {
			return MapErr(err)
		}
		return emitAll(hits, emit)
	})
}

// emitAll streams a slice through emit, stopping on the first error (kit's stop
// sentinel once --limit is reached, or a real one).
func emitAll[T any](items []T, emit func(T) error) error {
	for _, it := range items {
		if err := emit(it); err != nil {
			return err
		}
	}
	return nil
}
