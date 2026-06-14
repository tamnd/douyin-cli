package cli

import (
	"github.com/spf13/cobra"
)

// hotCmd returns the hot command which lists Douyin trending topics.
func (a *App) hotCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "hot",
		Short: "List Douyin hot search trending topics (抖音热搜榜)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(50)
			a.progressf("fetching %d Douyin hot search topics...", n)
			topics, err := a.client.Hot(cmd.Context(), n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(topics, len(topics))
		},
	}
}
