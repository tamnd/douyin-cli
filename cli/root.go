// Package cli assembles the douyin command tree on top of the douyin library and
// the any-cli/kit framework. The record-stream commands are kit operations the
// douyin package declares once and exposes as CLI, HTTP, and MCP. The two
// commands that do not fit that shape, the raw byte dump and the version banner,
// are escape-hatch kit.Command commands that share the run state through the
// context.
package cli

import (
	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/douyin-cli/douyin"
)

// Build metadata, set via -ldflags at release time.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// NewApp builds the kit application: the shared identity, the douyin defaults,
// every record operation and the douyin:// driver (both installed by
// douyin.Register), and the escape-hatch commands.
func NewApp() *kit.App {
	id := douyin.BaseIdentity()
	id.Version = Version

	app := kit.New(id, kit.WithDefaults(douyin.Defaults))
	douyin.Register(app)

	// kit gives every binary an honest default User-Agent. Restore a
	// --user-agent override here: bind it to a local and fold it onto the
	// resolved config the client factory reads.
	var userAgent string
	app.GlobalFlags(func(f *kit.FlagSet) {
		f.StringVar(&userAgent, "user-agent", "", "override the User-Agent sent with each request")
	})
	app.Finalize(func(c *kit.Config) {
		if userAgent != "" {
			c.UserAgent = userAgent
		}
	})

	app.AddCommand(newRawCmd())
	app.AddCommand(newVersionCmd())
	return app
}
